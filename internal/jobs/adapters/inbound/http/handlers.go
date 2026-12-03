package api

import (
	"context"

	"github.com/alvarolucio2007/mini-temporal/internal/jobs/service"
)

var _ StrictServerInterface = (*ServerHandler)(nil)

type ServerHandler struct {
	jobService *service.JobService
}

func NewServerHandler(job *service.JobService) *ServerHandler {
	return &ServerHandler{job}
}

// CreateAJob implements [StrictServerInterface].
func (s *ServerHandler) CreateAJob(ctx context.Context, request CreateAJobRequestObject) (CreateAJobResponseObject, error) {
	payload := service.CreateJobPayload{
		Type:    request.Body.Type,
		Payload: request.Body.Payload,
	}
	id, err := s.jobService.Create(ctx, payload)
	if err != nil {
		return CreateAJob500JSONResponse{
			Error: err.Error(),
		}, nil
	}
	return CreateAJob202JSONResponse{Id: id}, nil
}

// HealthCheck implements [StrictServerInterface].
func (s *ServerHandler) HealthCheck(ctx context.Context, request HealthCheckRequestObject) (HealthCheckResponseObject, error) {
	if err := s.jobService.Health(ctx); err != nil {
		return nil, err
	}
	return HealthCheck200JSONResponse{NatsHealth: true, PostgresHealth: true}, nil
}
