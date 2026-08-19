package repository

type BatchItemResult struct {
	Key string
	Err error
}

type BatchResult struct {
	Succeeded int
	Failed    int
	Items     []BatchItemResult
}

func NewBatchResult() *BatchResult {
	return &BatchResult{}
}

func (r *BatchResult) AddSucceeded(key string) {
	r.Succeeded++
	r.Items = append(r.Items, BatchItemResult{Key: key})
}

func (r *BatchResult) AddFailed(key string, err error) {
	r.Failed++
	r.Items = append(r.Items, BatchItemResult{Key: key, Err: err})
}

func (r *BatchResult) HasFailures() bool {
	return r.Failed > 0
}
