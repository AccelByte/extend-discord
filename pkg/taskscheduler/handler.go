// Copyright (c) 2025 AccelByte Inc. All Rights Reserved.
// This is licensed software from AccelByte Inc, for limitations
// and restrictions contact your company contract manager.

package taskscheduler

import (
	"context"
	"fmt"
	"log/slog"

	"extend-discord/pkg/leaderboard"
	ts "extend-discord/pkg/pb/task_scheduler"
)

// Task name constants matching the names configured in AGS Task Scheduler.
const (
	TaskLeaderboardPost = "leaderboardPost"
)

// Handler implements the ScheduledTaskHandler gRPC service.
type Handler struct {
	ts.UnimplementedScheduledTaskHandlerServer
	leaderboardService *leaderboard.Service
	logger             *slog.Logger
}

// NewHandler creates a new task scheduler handler.
func NewHandler(
	leaderboardService *leaderboard.Service,
	logger *slog.Logger,
) *Handler {
	return &Handler{
		leaderboardService: leaderboardService,
		logger:             logger,
	}
}

// RunScheduledTask handles a scheduled task from the Task Scheduler.
func (h *Handler) RunScheduledTask(ctx context.Context, req *ts.ScheduledTaskRequest) (*ts.ScheduledTaskResponse, error) {
	h.logger.Info("scheduled task started",
		"run_id", req.RunId,
		"task_id", req.TaskId,
		"task_name", req.TaskName,
		"namespace", req.Namespace,
		"attempt", req.AttemptNumber)

	var err error
	switch req.TaskName {
	case TaskLeaderboardPost:
		err = h.leaderboardService.PostLeaderboardUpdate(ctx)
	default:
		h.logger.Error("unknown task name",
			"run_id", req.RunId,
			"task_name", req.TaskName)
		return &ts.ScheduledTaskResponse{
			Success:        false,
			Message:        fmt.Sprintf("unknown task name: %s", req.TaskName),
			HttpStatusCode: 400,
		}, nil
	}

	if err != nil {
		h.logger.Error("scheduled task failed",
			"run_id", req.RunId,
			"task_name", req.TaskName,
			"error", err)
		return &ts.ScheduledTaskResponse{
			Success:        false,
			Message:        err.Error(),
			HttpStatusCode: 500,
		}, nil
	}

	h.logger.Info("scheduled task completed successfully",
		"run_id", req.RunId,
		"task_name", req.TaskName)

	return &ts.ScheduledTaskResponse{
		Success:        true,
		Message:        fmt.Sprintf("task %s completed successfully", req.TaskName),
		HttpStatusCode: 200,
	}, nil
}
