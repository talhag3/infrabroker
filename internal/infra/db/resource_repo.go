package db

import (
	"context"
	"fmt"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/talhag3/infrabroker/internal/domain"
)

type PostgresRepo struct {
	pool *pgxpool.Pool
}

func NewPostgresRepo(pool *pgxpool.Pool) *PostgresRepo {
	return &PostgresRepo{pool: pool}
}

func (r *PostgresRepo) Create(ctx context.Context, res *domain.Resource) error {
	query := `
        INSERT INTO resources (instance_id, service_id, plan_id, spec, status, last_operation)
        VALUES ($1, $2, $3, $4, $5, $6)
    `
	_, err := r.pool.Exec(ctx, query, res.InstanceID, res.ServiceID, res.PlanID, res.Spec, res.Status, res.LastOperation)
	if err != nil {
		return fmt.Errorf("failed to insert resource: %w", err)
	}
	return nil
}

func (r *PostgresRepo) GetByInstanceID(ctx context.Context, instanceID string) (*domain.Resource, error) {
	query := `SELECT id, instance_id, service_id, plan_id, spec, status, last_operation FROM resources WHERE instance_id = $1`
	row := r.pool.QueryRow(ctx, query, instanceID)

	var res domain.Resource
	err := row.Scan(&res.ID, &res.InstanceID, &res.ServiceID, &res.PlanID, &res.Spec, &res.Status, &res.LastOperation)
	if err != nil {
		return nil, fmt.Errorf("failed to get resource: %w", err)
	}
	return &res, nil
}

func (r *PostgresRepo) UpdateStatus(ctx context.Context, instanceID, status, opDesc string) error {
	query := `UPDATE resources SET status = $2, last_operation = $3, updated_at = NOW() WHERE instance_id = $1`
	_, err := r.pool.Exec(ctx, query, instanceID, status, opDesc)
	return err
}
