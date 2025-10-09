package postgres

import (
	"context"
	"fmt"

	"github.com/hinha/go-scheduler/internal/domain"
	"github.com/jackc/pgx/v5/pgxpool"
)

// PostgresExecutionRepository implements the ExecutionRepository interface using PostgreSQL
type PostgresExecutionRepository struct {
	db *pgxpool.Pool
}

// NewPostgresExecutionRepository creates a new PostgreSQL-based execution repository
func NewPostgresExecutionRepository(db *pgxpool.Pool) *PostgresExecutionRepository {
	return &PostgresExecutionRepository{
		db: db,
	}
}

func (r *PostgresExecutionRepository) Create(ctx context.Context, execution *domain.Execution) error {
	query := `
		INSERT INTO executions (schedule_id, enqueued_at, started_at, finished_at, 
			status, attempt, http_code, http_duration_ms, response_body, 
			error_msg, worker_id, trace_id, source_type)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12, $13)
		RETURNING id`

	var id int64
	err := r.db.QueryRow(ctx, query,
		execution.ScheduleID, execution.EnqueuedAt, execution.StartedAt,
		execution.FinishedAt, execution.Status, execution.Attempt,
		execution.HTTPCode, execution.HTTPDurationMs, execution.ResponseBody,
		execution.ErrorMsg, execution.WorkerID, execution.TraceID,
		execution.SourceType).Scan(&id)

	if err != nil {
		return fmt.Errorf("failed to create execution: %w", err)
	}

	execution.ID = id
	return nil
}

func (r *PostgresExecutionRepository) Update(ctx context.Context, execution *domain.Execution) error {
	query := `
		UPDATE executions 
		SET started_at = $1, finished_at = $2, status = $3, attempt = $4, 
			http_code = $5, http_duration_ms = $6, response_body = $7, 
			error_msg = $8, worker_id = $9, trace_id = $10
		WHERE id = $11`

	_, err := r.db.Exec(ctx, query,
		execution.StartedAt, execution.FinishedAt, execution.Status,
		execution.Attempt, execution.HTTPCode, execution.HTTPDurationMs,
		execution.ResponseBody, execution.ErrorMsg, execution.WorkerID,
		execution.TraceID, execution.ID)

	if err != nil {
		return fmt.Errorf("failed to update execution: %w", err)
	}

	return nil
}

func (r *PostgresExecutionRepository) ListByScheduleID(ctx context.Context, scheduleID int64, limit, offset int) ([]*domain.Execution, error) {
	query := `
		SELECT id, schedule_id, enqueued_at, started_at, finished_at, 
			status, attempt, http_code, http_duration_ms, response_body, 
			error_msg, worker_id, trace_id, source_type
		FROM executions 
		WHERE schedule_id = $1 
		ORDER BY enqueued_at DESC 
		LIMIT $2 OFFSET $3`

	rows, err := r.db.Query(ctx, query, scheduleID, limit, offset)
	if err != nil {
		return nil, fmt.Errorf("failed to list executions by schedule ID: %w", err)
	}
	defer rows.Close()

	var executions []*domain.Execution
	for rows.Next() {
		var execution domain.Execution
		err := rows.Scan(
			&execution.ID, &execution.ScheduleID, &execution.EnqueuedAt,
			&execution.StartedAt, &execution.FinishedAt, &execution.Status,
			&execution.Attempt, &execution.HTTPCode, &execution.HTTPDurationMs,
			&execution.ResponseBody, &execution.ErrorMsg, &execution.WorkerID,
			&execution.TraceID, &execution.SourceType)

		if err != nil {
			return nil, fmt.Errorf("failed to scan execution: %w", err)
		}

		executions = append(executions, &execution)
	}

	return executions, nil
}

func (r *PostgresExecutionRepository) FindByID(ctx context.Context, id int64) (*domain.Execution, error) {
	query := `
		SELECT id, schedule_id, enqueued_at, started_at, finished_at, 
			status, attempt, http_code, http_duration_ms, response_body, 
			error_msg, worker_id, trace_id, source_type
		FROM executions 
		WHERE id = $1`

	var execution domain.Execution
	err := r.db.QueryRow(ctx, query, id).Scan(
		&execution.ID, &execution.ScheduleID, &execution.EnqueuedAt,
		&execution.StartedAt, &execution.FinishedAt, &execution.Status,
		&execution.Attempt, &execution.HTTPCode, &execution.HTTPDurationMs,
		&execution.ResponseBody, &execution.ErrorMsg, &execution.WorkerID,
		&execution.TraceID, &execution.SourceType)

	if err != nil {
		return nil, fmt.Errorf("failed to find execution by ID: %w", err)
	}

	return &execution, nil
}

func (r *PostgresExecutionRepository) CountByScheduleID(ctx context.Context, scheduleID int64) (int64, error) {
	query := `SELECT COUNT(*) FROM executions WHERE schedule_id = $1`

	var count int64
	err := r.db.QueryRow(ctx, query, scheduleID).Scan(&count)
	if err != nil {
		return 0, fmt.Errorf("failed to count executions by schedule ID: %w", err)
	}

	return count, nil
}
