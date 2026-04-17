package extractor

import (
	"sync"

	"github.com/hayat711/ade/pkg/models"
)

// WorkerPool manages concurrent extraction workers
type WorkerPool struct {
	maxWorkers int
}

// JobProcessor processes a single extraction job
type JobProcessor func(*models.ExtractionJob) error

// NewWorkerPool creates a new worker pool
func NewWorkerPool(maxWorkers int) *WorkerPool {
	if maxWorkers < 1 {
		maxWorkers = 1
	}
	return &WorkerPool{
		maxWorkers: maxWorkers,
	}
}

// Process processes all jobs using the worker pool
func (wp *WorkerPool) Process(jobs []*models.ExtractionJob, processor JobProcessor) error {
	if len(jobs) == 0 {
		return nil
	}

	jobChan := make(chan *models.ExtractionJob, len(jobs))
	var wg sync.WaitGroup

	// Start workers
	for i := 0; i < wp.maxWorkers; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			wp.worker(jobChan, processor)
		}()
	}

	// Queue jobs
	for _, job := range jobs {
		jobChan <- job
	}
	close(jobChan)

	// Wait for completion
	wg.Wait()

	return nil
}

// worker processes jobs from the channel
func (wp *WorkerPool) worker(jobs <-chan *models.ExtractionJob, processor JobProcessor) {
	for job := range jobs {
		_ = processor(job) // Errors are logged by processor
	}
}

// ProcessWithProgress processes jobs with a progress callback
func (wp *WorkerPool) ProcessWithProgress(
	jobs []*models.ExtractionJob,
	processor JobProcessor,
	progressCallback func(completed, total int),
) error {
	if len(jobs) == 0 {
		return nil
	}

	jobChan := make(chan *models.ExtractionJob, len(jobs))
	var wg sync.WaitGroup
	var completed int
	var mu sync.Mutex

	// Start workers
	for i := 0; i < wp.maxWorkers; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for job := range jobChan {
				_ = processor(job)
				
				mu.Lock()
				completed++
				current := completed
				mu.Unlock()
				
				if progressCallback != nil {
					progressCallback(current, len(jobs))
				}
			}
		}()
	}

	// Queue jobs
	for _, job := range jobs {
		jobChan <- job
	}
	close(jobChan)

	// Wait for completion
	wg.Wait()

	return nil
}

// SetMaxWorkers updates the maximum number of workers
func (wp *WorkerPool) SetMaxWorkers(max int) {
	if max < 1 {
		max = 1
	}
	wp.maxWorkers = max
}

// GetMaxWorkers returns the maximum number of workers
func (wp *WorkerPool) GetMaxWorkers() int {
	return wp.maxWorkers
}