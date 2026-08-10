package scene

import (
	"fmt"
	"html/template"

	radish "go.rtnl.ai/radish/models"
	"go.rtnl.ai/radish/status"
)

func (s Scene) QueueStatus() *QueueStatus {
	if data, ok := s[APIData]; ok {
		if out, ok := data.(*radish.QueueStatus); ok {
			return &QueueStatus{QueueStatus: *out}
		}
	}
	return nil
}

// Wraps a radish.QueueStatus with additional methods and helpers for the UI.
type QueueStatus struct {
	radish.QueueStatus
}

type QueueCountItem struct {
	Label   string
	Count   int64
	Percent int64
}

func (q *QueueStatus) FailedPercent() string {
	if q.Completed == 0 {
		return "0.00"
	}

	failed := q.Statuses[status.Failed]
	return fmt.Sprintf("%.2f", float64(failed)/float64(q.Completed)*100)
}

func (q *QueueStatus) StatusCounts() []QueueCountItem {
	out := make([]QueueCountItem, 0, len(q.Statuses))
	for status, count := range q.Statuses {
		out = append(out, QueueCountItem{
			Label:   status.String(),
			Count:   count,
			Percent: q.StatusPercent(status),
		})
	}
	return out
}

func (q *QueueStatus) StatusPercent(status status.Status) int64 {
	if q.Completed == 0 || q.Awaiting == 0 {
		return 0
	}

	count := q.Statuses[status]
	return int64(float64(count) / float64(q.Completed+q.Awaiting) * 100.0)
}

func (q *QueueStatus) KindCounts() []QueueCountItem {
	out := make([]QueueCountItem, 0, len(q.Kinds))
	for kind, count := range q.Kinds {
		out = append(out, QueueCountItem{
			Label:   kind,
			Count:   count,
			Percent: q.KindPercent(kind),
		})
	}
	return out
}

func (q *QueueStatus) KindPercent(kind string) int64 {
	if q.Completed == 0 || q.Awaiting == 0 {
		return 0
	}

	count := q.Kinds[kind]
	return int64(float64(count) / float64(q.Completed+q.Awaiting) * 100.0)
}

func (q QueueCountItem) Style() template.HTMLAttr {
	return template.HTMLAttr(fmt.Sprintf(`style="width: %d%%"`, q.Percent))
}
