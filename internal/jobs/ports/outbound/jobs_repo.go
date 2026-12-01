package ports

import (
	"context"

	"github.com/alvarolucio2007/mini-temporal/internal/jobs/domain"
)

type JobsRepository interface {
	Ping(ctx context.Context) error
	Create(ctx context.Context, job domain.Jobs) error
}
