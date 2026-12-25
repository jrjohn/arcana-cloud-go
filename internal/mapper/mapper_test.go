package mapper

import (
	"encoding/json"
	"errors"
	"reflect"
	"testing"
	"time"

	"github.com/jrjohn/arcana-cloud-go/internal/domain/service"
	"github.com/jrjohn/arcana-cloud-go/internal/dto/request"
	"github.com/jrjohn/arcana-cloud-go/internal/jobs"
)

func applied(t *testing.T, req request.EnqueueJobRequest) *jobs.JobPayload {
	t.Helper()
	opts, err := ToJobOptions(&req)
	if err != nil {
		t.Fatalf("ToJobOptions: %v", err)
	}
	job := &jobs.JobPayload{}
	for _, opt := range opts {
		opt(job)
	}
	return job
}

func TestToJobPriority(t *testing.T) {
	for name, want := range map[string]jobs.Priority{
		"low": jobs.PriorityLow, "HIGH": jobs.PriorityHigh, "Critical": jobs.PriorityCritical,
		"normal": jobs.PriorityNormal, "": jobs.PriorityNormal, "urgent": jobs.PriorityNormal,
	} {
		if got := ToJobPriority(name); got != want {
			t.Errorf("ToJobPriority(%q) = %v, want %v", name, got, want)
		}
	}
}

func TestToJobOptionsSetsEveryField(t *testing.T) {
	job := applied(t, request.EnqueueJobRequest{
		Priority: "high", ScheduledAt: "2030-01-02T03:04:05Z", DelaySeconds: 60,
		UniqueKey: "k1", Tags: []string{"a", "b"},
	})
	want := time.Date(2030, 1, 2, 3, 4, 5, 0, time.UTC)
	if job.ScheduledAt == nil || !job.ScheduledAt.Equal(want) {
		t.Errorf("ScheduledAt = %v, want %v (scheduled_at wins over delay_seconds)", job.ScheduledAt, want)
	}
	if job.Priority != jobs.PriorityHigh || job.UniqueKey != "k1" || !reflect.DeepEqual(job.Tags, []string{"a", "b"}) {
		t.Errorf("unexpected job: %+v", job)
	}
}

func TestToJobOptionsDelay(t *testing.T) {
	before := time.Now()
	job := applied(t, request.EnqueueJobRequest{DelaySeconds: 60})
	if job.ScheduledAt == nil || job.ScheduledAt.Before(before.Add(59*time.Second)) {
		t.Errorf("ScheduledAt = %v, want about a minute from now", job.ScheduledAt)
	}
}

func TestToJobOptionsRejectsABadTime(t *testing.T) {
	if _, err := ToJobOptions(&request.EnqueueJobRequest{ScheduledAt: "tomorrow"}); !errors.Is(err, ErrInvalidScheduledAt) {
		t.Errorf("err = %v, want ErrInvalidScheduledAt", err)
	}
}

func TestToJobPayload(t *testing.T) {
	got, err := ToJobPayload(json.RawMessage(`{"a":1}`))
	if err != nil || !reflect.DeepEqual(got, map[string]any{"a": 1.0}) {
		t.Errorf("got %v, %v", got, err)
	}
	if _, err := ToJobPayload(json.RawMessage(`{`)); !errors.Is(err, ErrInvalidPayload) {
		t.Errorf("err = %v, want ErrInvalidPayload", err)
	}
}

func TestToQueueStatsResponse(t *testing.T) {
	got := ToQueueStatsResponse(&jobs.QueueStats{
		Pending: 1, Scheduled: 2, Completed: 3, Failed: 4, Dead: 5, QueueSizes: map[string]int64{"high": 6},
		WorkerStats:    jobs.WorkerStats{Running: true, ActiveWorkers: 7, Concurrency: 8, ProcessedJobs: 9, FailedJobs: 10},
		SchedulerStats: jobs.SchedulerStats{IsLeader: true, RegisteredJobs: 11, ScheduledJobNames: []string{"nightly"}},
	})
	if got.Pending != 1 || got.Scheduled != 2 || got.Completed != 3 || got.Failed != 4 || got.Dead != 5 || got.QueueSizes["high"] != 6 {
		t.Errorf("queue numbers: %+v", got)
	}
	if w := got.WorkerStats; !w.Running || w.ActiveWorkers != 7 || w.Concurrency != 8 || w.ProcessedJobs != 9 || w.FailedJobs != 10 {
		t.Errorf("worker numbers: %+v", w)
	}
	if s := got.SchedulerStats; !s.IsLeader || s.RegisteredJobs != 11 || len(s.ScheduledJobNames) != 1 {
		t.Errorf("scheduler numbers: %+v", s)
	}
}

func TestToRenderResponse(t *testing.T) {
	got := ToRenderResponse(&service.SSRRenderResult{
		HTML: "<p>", CSS: "p{}", Scripts: []string{"a.js"}, State: map[string]any{"k": 1},
		RenderTime: 1500 * time.Millisecond, Cached: true,
	})
	if got.HTML != "<p>" || got.CSS != "p{}" || got.Scripts[0] != "a.js" || got.State["k"] != 1 || got.RenderTime != 1500 || !got.Cached {
		t.Errorf("unexpected: %+v", got)
	}
}
