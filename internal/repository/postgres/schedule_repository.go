package postgres

import (
	"context"
	"fmt"

	"github.com/hinha/go-scheduler/internal/domain"
	"github.com/jackc/pgx/v5/pgxpool"
)

// PostgresScheduleRepository implements the ScheduleRepository interface using PostgreSQL
type PostgresScheduleRepository struct {
	db *pgxpool.Pool
}

// NewPostgresScheduleRepository creates a new PostgreSQL-based schedule repository
func NewPostgresScheduleRepository(db *pgxpool.Pool) *PostgresScheduleRepository {
	return &PostgresScheduleRepository{
		db: db,
	}
}

func (r *PostgresScheduleRepository) Create(ctx context.Context, schedule *domain.Schedule) error {
	query := `
		INSERT INTO schedules (tenant, name, cron, tz, target_type, http_method, http_url, 
			http_headers, http_body, queue, max_retry, attempt_timeout, backoff, 
			unique_window, status, tags, created_at, updated_at)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12, $13, $14, $15, $16, $17, $18)
		RETURNING id`

	var id int64
	err := r.db.QueryRow(ctx, query,
		schedule.Tenant, schedule.Name, schedule.Cron, schedule.Timezone,
		schedule.TargetType, schedule.HTTPMethod, schedule.HTTPURL,
		schedule.HTTPHeaders, schedule.HTTPBody, schedule.Queue,
		schedule.MaxRetry, schedule.AttemptTimeout, schedule.BackoffStrategy,
		schedule.UniqueWindow, schedule.Status, schedule.Tags,
		schedule.CreatedAt, schedule.UpdatedAt).Scan(&id)

	if err != nil {
		return fmt.Errorf("failed to create schedule: %w", err)
	}

	schedule.ID = id
	return nil
}

func (r *PostgresScheduleRepository) Update(ctx context.Context, schedule *domain.Schedule) error {
	query := `
		UPDATE schedules 
		SET name = $1, cron = $2, tz = $3, target_type = $4, http_method = $5, 
			http_url = $6, http_headers = $7, http_body = $8, queue = $9, 
			max_retry = $10, attempt_timeout = $11, backoff = $12, 
			unique_window = $13, status = $14, tags = $15, updated_at = $16
		WHERE id = $17`

	_, err := r.db.Exec(ctx, query,
		schedule.Name, schedule.Cron, schedule.Timezone, schedule.TargetType,
		schedule.HTTPMethod, schedule.HTTPURL, schedule.HTTPHeaders,
		schedule.HTTPBody, schedule.Queue, schedule.MaxRetry,
		schedule.AttemptTimeout, schedule.BackoffStrategy, schedule.UniqueWindow,
		schedule.Status, schedule.Tags, schedule.UpdatedAt, schedule.ID)

	if err != nil {
		return fmt.Errorf("failed to update schedule: %w", err)
	}

	return nil
}

func (r *PostgresScheduleRepository) FindByID(ctx context.Context, id int64) (*domain.Schedule, error) {
	query := `
		SELECT id, tenant, name, cron, tz, target_type, http_method, http_url, 
			http_headers, http_body, queue, max_retry, attempt_timeout, backoff, 
			unique_window, status, tags, created_at, updated_at
		FROM schedules WHERE id = $1`

	var schedule domain.Schedule
	err := r.db.QueryRow(ctx, query, id).Scan(
		&schedule.ID, &schedule.Tenant, &schedule.Name, &schedule.Cron,
		&schedule.Timezone, &schedule.TargetType, &schedule.HTTPMethod,
		&schedule.HTTPURL, &schedule.HTTPHeaders, &schedule.HTTPBody,
		&schedule.Queue, &schedule.MaxRetry, &schedule.AttemptTimeout,
		&schedule.BackoffStrategy, &schedule.UniqueWindow, &schedule.Status,
		&schedule.Tags, &schedule.CreatedAt, &schedule.UpdatedAt)

	if err != nil {
		return nil, fmt.Errorf("failed to find schedule by ID: %w", err)
	}

	return &schedule, nil
}

func (r *PostgresScheduleRepository) FindByTenantAndName(ctx context.Context, tenant, name string) (*domain.Schedule, error) {
	query := `
		SELECT id, tenant, name, cron, tz, target_type, http_method, http_url, 
			http_headers, http_body, queue, max_retry, attempt_timeout, backoff, 
			unique_window, status, tags, created_at, updated_at
		FROM schedules WHERE tenant = $1 AND name = $2`

	var schedule domain.Schedule
	err := r.db.QueryRow(ctx, query, tenant, name).Scan(
		&schedule.ID, &schedule.Tenant, &schedule.Name, &schedule.Cron,
		&schedule.Timezone, &schedule.TargetType, &schedule.HTTPMethod,
		&schedule.HTTPURL, &schedule.HTTPHeaders, &schedule.HTTPBody,
		&schedule.Queue, &schedule.MaxRetry, &schedule.AttemptTimeout,
		&schedule.BackoffStrategy, &schedule.UniqueWindow, &schedule.Status,
		&schedule.Tags, &schedule.CreatedAt, &schedule.UpdatedAt)

	if err != nil {
		return nil, fmt.Errorf("failed to find schedule by tenant and name: %w", err)
	}

	return &schedule, nil
}

func (r *PostgresScheduleRepository) List(ctx context.Context, tenant string, status string, tags []string, limit, offset int) ([]*domain.Schedule, error) {
	query := `SELECT id, tenant, name, cron, tz, target_type, http_method, http_url, 
			http_headers, http_body, queue, max_retry, attempt_timeout, backoff, 
			unique_window, status, tags, created_at, updated_at
		FROM schedules WHERE 1=1`

	args := []interface{}{}
	argCount := 1

	if tenant != "" {
		query += fmt.Sprintf(" AND tenant = $%d", argCount)
		args = append(args, tenant)
		argCount++
	}

	if status != "" {
		query += fmt.Sprintf(" AND status = $%d", argCount)
		args = append(args, status)
		argCount++
	}

	query += fmt.Sprintf(" ORDER BY updated_at DESC LIMIT $%d OFFSET $%d", argCount, argCount+1)
	args = append(args, limit, offset)
	fmt.Println(args, query)

	rows, err := r.db.Query(ctx, query, args...)
	if err != nil {
		return nil, fmt.Errorf("failed to list schedules: %w", err)
	}
	defer rows.Close()

	var schedules []*domain.Schedule
	for rows.Next() {
		var schedule domain.Schedule
		err := rows.Scan(
			&schedule.ID, &schedule.Tenant, &schedule.Name, &schedule.Cron,
			&schedule.Timezone, &schedule.TargetType, &schedule.HTTPMethod,
			&schedule.HTTPURL, &schedule.HTTPHeaders, &schedule.HTTPBody,
			&schedule.Queue, &schedule.MaxRetry, &schedule.AttemptTimeout,
			&schedule.BackoffStrategy, &schedule.UniqueWindow, &schedule.Status,
			&schedule.Tags, &schedule.CreatedAt, &schedule.UpdatedAt)

		if err != nil {
			return nil, fmt.Errorf("failed to scan schedule: %w", err)
		}

		schedules = append(schedules, &schedule)
	}

	return schedules, nil
}

func (r *PostgresScheduleRepository) Delete(ctx context.Context, id int64) error {
	query := `DELETE FROM schedules WHERE id = $1`
	_, err := r.db.Exec(ctx, query, id)
	if err != nil {
		return fmt.Errorf("failed to delete schedule: %w", err)
	}
	return nil
}

func (r *PostgresScheduleRepository) ListActiveByTenant(ctx context.Context, tenant string) ([]*domain.Schedule, error) {
	query := `SELECT id, tenant, name, cron, tz, target_type, http_method, http_url, 
			http_headers, http_body, queue, max_retry, attempt_timeout, backoff, 
			unique_window, status, tags, created_at, updated_at
		FROM schedules WHERE tenant = $1 AND status = $2`

	rows, err := r.db.Query(ctx, query, tenant, domain.ScheduleStatusActive)
	if err != nil {
		return nil, fmt.Errorf("failed to list active schedules by tenant: %w", err)
	}
	defer rows.Close()

	var schedules []*domain.Schedule
	for rows.Next() {
		var schedule domain.Schedule
		err := rows.Scan(
			&schedule.ID, &schedule.Tenant, &schedule.Name, &schedule.Cron,
			&schedule.Timezone, &schedule.TargetType, &schedule.HTTPMethod,
			&schedule.HTTPURL, &schedule.HTTPHeaders, &schedule.HTTPBody,
			&schedule.Queue, &schedule.MaxRetry, &schedule.AttemptTimeout,
			&schedule.BackoffStrategy, &schedule.UniqueWindow, &schedule.Status,
			&schedule.Tags, &schedule.CreatedAt, &schedule.UpdatedAt)

		if err != nil {
			return nil, fmt.Errorf("failed to scan schedule: %w", err)
		}

		schedules = append(schedules, &schedule)
	}

	return schedules, nil
}
