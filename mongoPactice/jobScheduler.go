package mongopactice

import (
	"errors"
	"fmt"
	"sync"
)

type Job func()

func runJob(j Job) {
	fmt.Println("job executed: ", j)
}

func execute() {
	fmt.Println("job executed")
}

type Scheduler interface {
	Submit(job Job) error
	Shutdown()
}

type JobScheduler struct {
	workers  int
	shutdown bool
	mu       sync.Mutex
	wg       *sync.WaitGroup
	queue    chan Job
}

func NewScheduler(workers int) (*JobScheduler, error) {
	if workers < 1 {
		return nil, errors.New("workers should be greater than 0")
	}

	return &JobScheduler{
		workers:  workers,
		shutdown: false,
		queue:    make(chan Job, 1024),
	}, nil
}

func (js *JobScheduler) Submit(job Job) error {
	js.mu.Lock()
	defer js.mu.Unlock()

	if js.shutdown {
		return errors.New("scheduler is in shutdown state")
	}

	js.wg.Add(1)
	js.queue <- job

	var workerWg sync.WaitGroup
	workerWg.Add(js.workers)

	for i := 0; i < js.workers; i++ {
		go func() {
			defer workerWg.Done()
			for job := range js.queue {
				runJob(job)
				js.wg.Done()
			}
		}()
	}
	return nil
}

func (js *JobScheduler) Shutdown() {
	js.mu.Lock()
	defer js.mu.Unlock()

	js.wg.Wait()
	js.shutdown = true
}
