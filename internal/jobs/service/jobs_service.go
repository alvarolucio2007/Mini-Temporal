package service

import (
	"context"
	"time"
	"uuid"

	"github.com/alvarolucio2007/mini-temporal/internal/jobs/domain"
	ports "github.com/alvarolucio2007/mini-temporal/internal/jobs/ports/outbound"
)

type JobService struct {
	repo ports.JobsRepository
}

func NewJobService(repo ports.JobsRepository) *JobService {
	return &JobService{repo: repo}
}

type CreateJobPayload struct {
	Type    string
	Payload map[string]any
	Status  string
}

func (s *JobService) Create(ctx context.Context, payload CreateJobPayload) (string, error) {
	job := domain.Jobs{
		ID:           uuid.NewV7(),
		Type:         payload.Type,
		Payload:      payload.Payload,
		Status:       "RUNNING",
		RetryCount:   3, // 3 for now
		CreatedAt:    time.Now(),
		UpdatedAt:    nil,
		ErrorMessage: nil,
	}
	if err := s.repo.Create(ctx, job); err != nil {
		return "", err
	}
	return job.ID.String(), nil
}
func (s *JobService) Health(ctx context.Context) error {
	return s.repo.Ping(ctx)
}
