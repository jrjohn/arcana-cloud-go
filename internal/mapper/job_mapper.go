// Package mapper converts between DTOs and domain values.
package mapper

import (
	"encoding/json"
	"errors"
	"strings"
	"time"

	"github.com/jrjohn/arcana-cloud-go/internal/dto/request"
	"github.com/jrjohn/arcana-cloud-go/internal/dto/response"
	"github.com/jrjohn/arcana-cloud-go/internal/jobs"
)

// Errors for an enqueue request that is well-formed JSON but holds unusable values.
var (
	ErrInvalidScheduledAt = errors.New("invalid scheduled_at format, use RFC3339")
	ErrInvalidPayload     = errors.New("invalid payload JSON")
)

// ToJobPriority maps the priority name; an unknown or empty name means normal.
func ToJobPriority(name string) jobs.Priority {
	switch strings.ToLower(name) {
	case "low":
		return jobs.PriorityLow
	case "high":
		return jobs.PriorityHigh
	case "critical":
		return jobs.PriorityCritical
	default:
		return jobs.PriorityNormal
	}
}

// ToJobOptions maps an enqueue request to job options. scheduled_at wins over delay_seconds.
func ToJobOptions(req *request.EnqueueJobRequest) ([]jobs.JobOption, error) {
	opts := []jobs.JobOption{jobs.WithPriority(ToJobPriority(req.Priority))}

	if req.ScheduledAt != "" {
		scheduledAt, err := time.Parse(time.RFC3339, req.ScheduledAt)
		if err != nil {
			return nil, ErrInvalidScheduledAt
		}
		opts = append(opts, jobs.WithScheduledAt(scheduledAt))
	} else if req.DelaySeconds > 0 {
		opts = append(opts, jobs.WithDelay(time.Duration(req.DelaySeconds)*time.Second))
	}

	if req.UniqueKey != "" {
		opts = append(opts, jobs.WithUniqueKey(req.UniqueKey))
	}
	if len(req.Tags) > 0 {
		opts = append(opts, jobs.WithTags(req.Tags...))
	}
	return opts, nil
}

// ToJobPayload decodes the raw payload of an enqueue request.
func ToJobPayload(raw json.RawMessage) (any, error) {
	var payload any
	if err := json.Unmarshal(raw, &payload); err != nil {
		return nil, ErrInvalidPayload
	}
	return payload, nil
}

// ToJobResponse maps a job to its response.
func ToJobResponse(job *jobs.JobPayload) *response.JobResponse {
	return &response.JobResponse{
		ID:            job.ID,
		Type:          job.Type,
		Priority:      job.Priority.String(),
		Status:        string(job.Status),
		Attempts:      job.Attempts,
		MaxRetries:    job.MaxRetries,
		ScheduledAt:   job.ScheduledAt,
		CreatedAt:     job.CreatedAt,
		StartedAt:     job.StartedAt,
		CompletedAt:   job.CompletedAt,
		LastError:     job.LastError,
		CorrelationID: job.CorrelationID,
		Tags:          job.Tags,
	}
}

// ToQueueStatsResponse maps queue, worker and scheduler statistics to their response.
func ToQueueStatsResponse(stats *jobs.QueueStats) response.QueueStatsResponse {
	return response.QueueStatsResponse{
		Pending:    stats.Pending,
		Scheduled:  stats.Scheduled,
		Completed:  stats.Completed,
		Failed:     stats.Failed,
		Dead:       stats.Dead,
		QueueSizes: stats.QueueSizes,
		WorkerStats: response.WorkerStatsResponse{
			Running:       stats.WorkerStats.Running,
			ActiveWorkers: stats.WorkerStats.ActiveWorkers,
			Concurrency:   stats.WorkerStats.Concurrency,
			ProcessedJobs: stats.WorkerStats.ProcessedJobs,
			FailedJobs:    stats.WorkerStats.FailedJobs,
		},
		SchedulerStats: response.SchedulerStatsResponse{
			IsLeader:          stats.SchedulerStats.IsLeader,
			RegisteredJobs:    stats.SchedulerStats.RegisteredJobs,
			ScheduledJobNames: stats.SchedulerStats.ScheduledJobNames,
		},
	}
}
