package run

type Status string

const (
	StatusQueued    Status = "queued"
	StatusRunning   Status = "running"
	StatusCompleted Status = "completed"
	StatusFailed    Status = "failed"
)

type Run struct {
	ID             string   `json:"id"`
	Scenario       string   `json:"scenario"`
	Seed           int64    `json:"seed"`
	Count          int      `json:"count"`
	MaxConcurrency int      `json:"max_concurrency"`
	Status         Status   `json:"status"`
	TaskIDs        []string `json:"task_ids"`
}

func New(id, scenario string, seed int64, count, maxConcurrency int) *Run {
	return &Run{
		ID:             id,
		Scenario:       scenario,
		Seed:           seed,
		Count:          count,
		MaxConcurrency: maxConcurrency,
		Status:         StatusQueued,
	}
}
