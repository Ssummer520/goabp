package background

import (
	"context"
	"fmt"
	"sync"
	"time"

	"go.uber.org/zap"
)

type Job interface {
	GetName() string
	Execute(ctx context.Context) error
}

type JobDefinition struct {
	Name        string
	Description string
	Type        any
	Timeout     time.Duration
	RetryCount  int
}

type JobExecution struct {
	Id         string
	JobName    string
	Status     JobStatus
	StartTime  time.Time
	EndTime    *time.Time
	Result     string
	Error      string
	RetryCount int
}

type JobStatus string

const (
	JobStatusPending   JobStatus = "pending"
	JobStatusRunning   JobStatus = "running"
	JobStatusCompleted JobStatus = "completed"
	JobStatusFailed    JobStatus = "failed"
	JobStatusCancelled JobStatus = "cancelled"
)

type BackgroundJobInfo struct {
	JobId       string
	JobType     string
	JobArgs     []byte
	Priority    int
	CreatedAt   time.Time
	TryCount    int
	LastTryTime *time.Time
	NextTryTime *time.Time
}

type JobExecutor struct {
	logger *zap.Logger
}

func NewJobExecutor(logger *zap.Logger) *JobExecutor {
	return &JobExecutor{logger: logger}
}

func (e *JobExecutor) Execute(ctx context.Context, job Job) error {
	e.logger.Info("executing job", zap.String("job", job.GetName()))
	start := time.Now()

	if err := job.Execute(ctx); err != nil {
		e.logger.Error("job failed",
			zap.String("job", job.GetName()),
			zap.Duration("duration", time.Since(start)),
			zap.Error(err),
		)
		return err
	}

	e.logger.Info("job completed",
		zap.String("job", job.GetName()),
		zap.Duration("duration", time.Since(start)),
	)
	return nil
}

type AsyncExecutor struct {
	logger      *zap.Logger
	queue       chan Job
	workerCount int
	wg          sync.WaitGroup
	ctx         context.Context
	cancel      context.CancelFunc
}

func NewAsyncExecutor(logger *zap.Logger, workerCount int, queueSize int) *AsyncExecutor {
	if workerCount <= 0 {
		workerCount = 4
	}
	if queueSize <= 0 {
		queueSize = 1000
	}

	ctx, cancel := context.WithCancel(context.Background())
	exec := &AsyncExecutor{
		logger:      logger,
		queue:       make(chan Job, queueSize),
		workerCount: workerCount,
		ctx:         ctx,
		cancel:      cancel,
	}

	for i := 0; i < workerCount; i++ {
		exec.wg.Add(1)
		go exec.worker(i)
	}

	return exec
}

func (e *AsyncExecutor) Enqueue(job Job) error {
	select {
	case e.queue <- job:
		e.logger.Debug("job enqueued", zap.String("job", job.GetName()))
		return nil
	default:
		return fmt.Errorf("job queue is full")
	}
}

func (e *AsyncExecutor) EnqueueWithDelay(job Job, delay time.Duration) {
	time.AfterFunc(delay, func() {
		e.Enqueue(job)
	})
}

func (e *AsyncExecutor) worker(id int) {
	defer e.wg.Done()
	e.logger.Debug("worker started", zap.Int("workerId", id))

	for {
		select {
		case <-e.ctx.Done():
			e.logger.Debug("worker shutting down", zap.Int("workerId", id))
			return
		case job, ok := <-e.queue:
			if !ok {
				return
			}
			exec := NewJobExecutor(e.logger)
			_ = exec.Execute(e.ctx, job)
		}
	}
}

func (e *AsyncExecutor) Stop() error {
	e.cancel()
	close(e.queue)
	e.wg.Wait()
	e.logger.Info("async executor stopped")
	return nil
}

func (e *AsyncExecutor) QueueLength() int {
	return len(e.queue)
}

type SimpleJob struct {
	Name_   string
	Handler func(ctx context.Context) error
}

func (s *SimpleJob) GetName() string { return s.Name_ }

func (s *SimpleJob) Execute(ctx context.Context) error {
	return s.Handler(ctx)
}
