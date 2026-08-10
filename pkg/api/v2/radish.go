package api

import "time"

type RadishSeriesQuery struct {
	After    time.Time     `json:"after,omitempty" form:"after" time_format:"2006-01-02T15:04:05Z" time_utc:"1"`
	Before   time.Time     `json:"before,omitempty" form:"before" time_format:"2006-01-02T15:04:05Z" time_utc:"1"`
	Interval time.Duration `json:"interval,omitempty" form:"interval,default=5m,parser=time.ParseDuration"`
}
