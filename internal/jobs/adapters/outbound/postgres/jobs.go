package postgres

import (
	"context"
	"database/sql"
	"time"

	"github.com/alvarolucio2007/mini-temporal/internal/jobs/domain"
	ports "github.com/alvarolucio2007/mini-temporal/internal/jobs/ports/outbound"
)

type JobsRepo struct {
	db *sql.DB
}

var _ ports.JobsRepository = (*JobsRepo)(nil)

func NewJobsRepo(db *sql.DB) *JobsRepo {
	return &JobsRepo{db: db}
}

// Create implements [ports.JobsRepository].
func (j *JobsRepo) Create(ctx context.Context, job domain.Jobs) error {
	query := `INSERT INTO jobs (id,type,payload,status,retry_count,created_at) VALUES ($1,$2,$3,$4,$5,$6)`
	ctx, cancel := context.WithTimeout(ctx, PostgresQueryTimeout)
	defer cancel()
	if _, err := j.db.ExecContext(ctx, query, job.ID, job.Type, job.Payload, job.Status, job.RetryCount, job.CreatedAt); err != nil {
		return err
	} // Really simple for now.
	return nil
}

// Ping implements [ports.JobsRepository].
func (j *JobsRepo) Ping(ctx context.Context) error {
	ctx, cancel := context.WithTimeout(ctx, 2*time.Second)
	defer cancel()
	return j.db.PingContext(ctx)
}
