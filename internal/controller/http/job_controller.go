package http

import (
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"

	"github.com/jrjohn/arcana-cloud-go/internal/dto/request"
	"github.com/jrjohn/arcana-cloud-go/internal/dto/response"
	"github.com/jrjohn/arcana-cloud-go/internal/jobs"
	"github.com/jrjohn/arcana-cloud-go/internal/jobs/scheduler"
	"github.com/jrjohn/arcana-cloud-go/internal/mapper"
	"github.com/jrjohn/arcana-cloud-go/internal/middleware"
)

const msgJobIDRequired = "job ID required"

// JobController handles job management endpoints
type JobController struct {
	jobService     jobs.Service
	scheduler      *scheduler.Scheduler
	authMiddleware *middleware.AuthMiddleware
}

// NewJobController creates a new JobController instance
func NewJobController(
	jobService jobs.Service,
	scheduler *scheduler.Scheduler,
	authMiddleware *middleware.AuthMiddleware,
) *JobController {
	return &JobController{
		jobService:     jobService,
		scheduler:      scheduler,
		authMiddleware: authMiddleware,
	}
}

// RegisterRoutes registers the job routes
func (c *JobController) RegisterRoutes(router *gin.RouterGroup) {
	// Jobs belong to the system, not to a user: administrators only.
	jobRoutes := router.Group("/jobs", c.authMiddleware.Authenticate(), c.authMiddleware.RequireAdmin())
	{
		// Statistics
		jobRoutes.GET("/queues", c.GetQueueStats)
		jobRoutes.GET("/dashboard", c.GetDashboard)

		// Job management
		jobRoutes.POST("", c.EnqueueJob)
		jobRoutes.GET("/:id", c.GetJob)
		jobRoutes.DELETE("/:id", c.CancelJob)
		jobRoutes.POST("/:id/retry", c.RetryJob)

		// DLQ management
		jobRoutes.GET("/dlq", c.GetDLQJobs)
		jobRoutes.POST("/dlq/:id/retry", c.RetryDLQJob)
		jobRoutes.DELETE("/dlq", c.PurgeDLQ)

		// Scheduled jobs
		jobRoutes.GET("/scheduled", c.GetScheduledJobs)
	}
}

// EnqueueJob adds a new job to the queue
// @Summary Enqueue a new job
// @Tags Jobs
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param request body request.EnqueueJobRequest true "Job request"
// @Success 201 {object} response.ApiResponse[response.JobEnqueueResponse]
// @Router /api/v1/jobs [post]
func (c *JobController) EnqueueJob(ctx *gin.Context) {
	var req request.EnqueueJobRequest
	if !bindJSON(ctx, &req) {
		return
	}

	jobID, err := c.enqueue(ctx, &req)
	if err != nil {
		respondError(ctx, err, "failed to enqueue job",
			errorReply{mapper.ErrInvalidScheduledAt, http.StatusBadRequest, mapper.ErrInvalidScheduledAt.Error()},
			errorReply{mapper.ErrInvalidPayload, http.StatusBadRequest, mapper.ErrInvalidPayload.Error()})
		return
	}

	ctx.JSON(http.StatusCreated, response.NewSuccess(response.JobEnqueueResponse{
		JobID:   jobID,
		Message: "Job enqueued successfully",
	}, "Job enqueued"))
}

// enqueue maps the request and hands it to the job service.
func (c *JobController) enqueue(ctx *gin.Context, req *request.EnqueueJobRequest) (string, error) {
	opts, err := mapper.ToJobOptions(req)
	if err != nil {
		return "", err
	}
	payload, err := mapper.ToJobPayload(req.Payload)
	if err != nil {
		return "", err
	}
	return c.jobService.Enqueue(ctx.Request.Context(), req.Type, payload, opts...)
}

// GetJob retrieves a job by ID
// @Summary Get job by ID
// @Tags Jobs
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param id path string true "Job ID"
// @Success 200 {object} response.ApiResponse[response.JobResponse]
// @Router /api/v1/jobs/{id} [get]
func (c *JobController) GetJob(ctx *gin.Context) {
	jobID, ok := requireParam(ctx, "id", msgJobIDRequired)
	if !ok {
		return
	}

	job, err := c.jobService.GetJob(ctx.Request.Context(), jobID)
	if err != nil {
		ctx.JSON(http.StatusNotFound, response.NewError[any]("job not found"))
		return
	}

	ctx.JSON(http.StatusOK, response.NewSuccessWithData(mapper.ToJobResponse(job)))
}

// CancelJob cancels a pending job
// @Summary Cancel a job
// @Tags Jobs
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param id path string true "Job ID"
// @Success 200 {object} response.ApiResponse[any]
// @Router /api/v1/jobs/{id} [delete]
func (c *JobController) CancelJob(ctx *gin.Context) {
	jobID, ok := requireParam(ctx, "id", msgJobIDRequired)
	if !ok {
		return
	}

	if err := c.jobService.CancelJob(ctx.Request.Context(), jobID); err != nil {
		ctx.JSON(http.StatusInternalServerError, response.NewError[any]("failed to cancel job"))
		return
	}

	ctx.JSON(http.StatusOK, response.NewSuccess[any](nil, "Job cancelled"))
}

// RetryJob retries a failed job
// @Summary Retry a job
// @Tags Jobs
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param id path string true "Job ID"
// @Success 200 {object} response.ApiResponse[any]
// @Router /api/v1/jobs/{id}/retry [post]
func (c *JobController) RetryJob(ctx *gin.Context) {
	jobID, ok := requireParam(ctx, "id", msgJobIDRequired)
	if !ok {
		return
	}

	if err := c.jobService.RetryJob(ctx.Request.Context(), jobID); err != nil {
		ctx.JSON(http.StatusInternalServerError, response.NewError[any]("failed to retry job"))
		return
	}

	ctx.JSON(http.StatusOK, response.NewSuccess[any](nil, "Job retry initiated"))
}

// GetQueueStats returns queue statistics
// @Summary Get queue statistics
// @Tags Jobs
// @Accept json
// @Produce json
// @Security BearerAuth
// @Success 200 {object} response.ApiResponse[response.QueueStatsResponse]
// @Router /api/v1/jobs/queues [get]
func (c *JobController) GetQueueStats(ctx *gin.Context) {
	stats, err := c.jobService.GetQueueStats(ctx.Request.Context())
	if err != nil {
		respondError(ctx, err, "failed to get queue stats")
		return
	}

	ctx.JSON(http.StatusOK, response.NewSuccessWithData(mapper.ToQueueStatsResponse(stats)))
}

// GetDashboard returns a comprehensive dashboard view
// @Summary Get jobs dashboard
// @Tags Jobs
// @Accept json
// @Produce json
// @Security BearerAuth
// @Success 200 {object} response.ApiResponse[response.QueueStatsResponse]
// @Router /api/v1/jobs/dashboard [get]
func (c *JobController) GetDashboard(ctx *gin.Context) {
	c.GetQueueStats(ctx)
}

// GetDLQJobs returns jobs in the dead letter queue
// @Summary Get DLQ jobs
// @Tags Jobs
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param limit query int false "Limit" default(100)
// @Success 200 {object} response.ApiResponse[[]response.JobResponse]
// @Router /api/v1/jobs/dlq [get]
func (c *JobController) GetDLQJobs(ctx *gin.Context) {
	limit, _ := strconv.Atoi(ctx.DefaultQuery("limit", "100"))
	if limit <= 0 || limit > 1000 {
		limit = 100
	}

	dlqJobs, err := c.jobService.GetDLQJobs(ctx.Request.Context(), limit)
	if err != nil {
		ctx.JSON(http.StatusInternalServerError, response.NewError[any]("failed to get DLQ jobs"))
		return
	}

	resp := make([]response.JobResponse, len(dlqJobs))
	for i, job := range dlqJobs {
		resp[i] = *mapper.ToJobResponse(job)
	}

	ctx.JSON(http.StatusOK, response.NewSuccessWithData(resp))
}

// RetryDLQJob retries a job from the DLQ
// @Summary Retry DLQ job
// @Tags Jobs
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param id path string true "Job ID"
// @Success 200 {object} response.ApiResponse[any]
// @Router /api/v1/jobs/dlq/{id}/retry [post]
func (c *JobController) RetryDLQJob(ctx *gin.Context) {
	jobID, ok := requireParam(ctx, "id", msgJobIDRequired)
	if !ok {
		return
	}

	if err := c.jobService.RetryDLQJob(ctx.Request.Context(), jobID); err != nil {
		ctx.JSON(http.StatusInternalServerError, response.NewError[any]("failed to retry DLQ job"))
		return
	}

	ctx.JSON(http.StatusOK, response.NewSuccess[any](nil, "DLQ job retry initiated"))
}

// PurgeDLQ removes all jobs from the DLQ
// @Summary Purge DLQ
// @Tags Jobs
// @Accept json
// @Produce json
// @Security BearerAuth
// @Success 200 {object} response.ApiResponse[any]
// @Router /api/v1/jobs/dlq [delete]
func (c *JobController) PurgeDLQ(ctx *gin.Context) {
	if err := c.jobService.PurgeDLQ(ctx.Request.Context()); err != nil {
		ctx.JSON(http.StatusInternalServerError, response.NewError[any]("failed to purge DLQ"))
		return
	}

	ctx.JSON(http.StatusOK, response.NewSuccess[any](nil, "DLQ purged"))
}

// GetScheduledJobs returns all scheduled cron jobs
// @Summary Get scheduled jobs
// @Tags Jobs
// @Accept json
// @Produce json
// @Security BearerAuth
// @Success 200 {object} response.ApiResponse[[]response.ScheduledJobResponse]
// @Router /api/v1/jobs/scheduled [get]
func (c *JobController) GetScheduledJobs(ctx *gin.Context) {
	if c.scheduler == nil {
		ctx.JSON(http.StatusOK, response.NewSuccessWithData([]response.ScheduledJobResponse{}))
		return
	}
	ctx.JSON(http.StatusOK, response.NewSuccessWithData(c.scheduledJobs()))
}

func (c *JobController) scheduledJobs() []response.ScheduledJobResponse {
	jobList := c.scheduler.ListJobs()
	resp := make([]response.ScheduledJobResponse, len(jobList))
	for i, job := range jobList {
		nextRun, _ := c.scheduler.GetNextRun(job.Name)
		resp[i] = response.ScheduledJobResponse{
			Name:     job.Name,
			Schedule: job.Schedule,
			JobType:  job.JobType,
			NextRun:  nextRun,
			Priority: job.Priority,
		}
	}
	return resp
}
