package syncmongo

import (
	"errors"
	"sync"
)

var (
	ErrInvalidWorkers = errors.New("workers should be greater than 0")
	ErrNilJob         = errors.New("job cannot be nil")
	ErrShutdown       = errors.New("scheduler is shut down")
)

type Job func()

type Scheduler interface {
	Submit(job Job) error
	Shutdown()
}

type JobScheduler struct {
	mu       sync.Mutex
	shutdown bool

	queue    chan Job
	workerWg sync.WaitGroup
	jobWg    sync.WaitGroup
}

func NewScheduler(workers int) (*JobScheduler, error) {
	if workers <= 0 {
		return nil, ErrInvalidWorkers
	}
	js := &JobScheduler{
		queue: make(chan Job, 1024),
	}
	js.workerWg.Add(workers)

	for i := 0; i < workers; i++ {
		go js.worker()
	}

	return js, nil
}

func (js *JobScheduler) worker() {
	defer js.workerWg.Done()
	for job := range js.queue {
		func() {
			defer func() {
				_ = recover()
			}()

			job()
		}()
		js.jobWg.Done()
	}
}

func (js *JobScheduler) Submit(job Job) error {
	if job == nil {
		return ErrNilJob
	}

	js.mu.Lock()
	defer js.mu.Unlock()
	if js.shutdown {
		return ErrShutdown
	}
	js.jobWg.Add(1)
	js.queue <- job

	return nil
}

func (js *JobScheduler) Shutdown() {
	js.mu.Lock()

	if js.shutdown {
		js.mu.Unlock()
		js.workerWg.Wait()
		return
	}
	js.shutdown = true
	js.mu.Unlock()
	js.jobWg.Wait()
	close(js.queue)
	js.workerWg.Wait()
}
