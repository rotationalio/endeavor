-- ListMetrics task_id filter fixtures (requires base_refs.sql).

INSERT INTO tasks (id, agent_id, name, slug, status)
VALUES
    (x'00000000000040008000000000000041', x'00000000000040008000000000000012', 'List Filter Other Task', 'list-filter-other-task', 'draft');

INSERT INTO metrics (id, task_id, name, slug, description, scoring, widget, max_score, min_score, step)
VALUES
    (x'00000000000040008000000000000040', x'00000000000040008000000000000013', 'List Filter Metric', 'list-filter-metric', 'List filter metric', 'boolean', 'unknown', 1, 0, 1),
    (x'00000000000040008000000000000042', x'00000000000040008000000000000041', 'List Filter Other Metric', 'list-filter-other-metric', 'List filter other metric', 'boolean', 'unknown', 1, 0, 1);
