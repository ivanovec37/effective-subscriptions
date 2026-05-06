package repository

import (
    "context"
    "fmt"
    "time"

    "github.com/google/uuid"
    "github.com/jmoiron/sqlx"
    "subscriptions/internal/model"
)

type SubscriptionRepo interface {
    Create(ctx context.Context, sub *model.Subscription) error
    GetByID(ctx context.Context, id uuid.UUID) (*model.Subscription, error)
    Update(ctx context.Context, sub *model.Subscription) error
    Delete(ctx context.Context, id uuid.UUID) error
    List(ctx context.Context, filter ListFilter) ([]model.Subscription, error)
    TotalCost(ctx context.Context, q CostQuery) (int, error)
}

type PostgresRepo struct {
    db *sqlx.DB
}

func NewPostgresRepo(db *sqlx.DB) *PostgresRepo {
    return &PostgresRepo{db: db}
}

func (r *PostgresRepo) Create(ctx context.Context, sub *model.Subscription) error {
    query := `
        INSERT INTO subscriptions (id, service_name, price, user_id, start_date, end_date)
        VALUES (:id, :service_name, :price, :user_id, :start_date, :end_date)
        RETURNING created_at, updated_at
    `
    rows, err := r.db.NamedQueryContext(ctx, query, sub)
    if err != nil {
        return err
    }
    defer rows.Close()
    if rows.Next() {
        err = rows.Scan(&sub.CreatedAt, &sub.UpdatedAt)
        if err != nil {
            return err
        }
    }
    return nil
}

func (r *PostgresRepo) GetByID(ctx context.Context, id uuid.UUID) (*model.Subscription, error) {
    sub := &model.Subscription{}
    query := `SELECT * FROM subscriptions WHERE id = $1`
    err := r.db.GetContext(ctx, sub, query, id)
    if err != nil {
        return nil, err
    }
    return sub, nil
}

func (r *PostgresRepo) Update(ctx context.Context, sub *model.Subscription) error {
    query := `
        UPDATE subscriptions
        SET service_name = :service_name,
            price = :price,
            start_date = :start_date,
            end_date = :end_date,
            updated_at = now()
        WHERE id = :id
    `
    _, err := r.db.NamedExecContext(ctx, query, sub)
    return err
}

func (r *PostgresRepo) Delete(ctx context.Context, id uuid.UUID) error {
    query := `DELETE FROM subscriptions WHERE id = $1`
    _, err := r.db.ExecContext(ctx, query, id)
    return err
}

type ListFilter struct {
    UserID      *uuid.UUID
    ServiceName *string
    Limit       int
    Offset      int
}

func (r *PostgresRepo) List(ctx context.Context, filter ListFilter) ([]model.Subscription, error) {
    query := "SELECT * FROM subscriptions WHERE 1=1"
    args := []interface{}{}
    argIdx := 1

    if filter.UserID != nil {
        query += fmt.Sprintf(" AND user_id = $%d", argIdx)
        args = append(args, *filter.UserID)
        argIdx++
    }
    if filter.ServiceName != nil {
        query += fmt.Sprintf(" AND service_name = $%d", argIdx)
        args = append(args, *filter.ServiceName)
        argIdx++
    }
    query += " ORDER BY created_at DESC"
    if filter.Limit > 0 {
        query += fmt.Sprintf(" LIMIT $%d", argIdx)
        args = append(args, filter.Limit)
        argIdx++
    }
    if filter.Offset > 0 {
        query += fmt.Sprintf(" OFFSET $%d", argIdx)
        args = append(args, filter.Offset)
        argIdx++
    }

    var subs []model.Subscription
    err := r.db.SelectContext(ctx, &subs, query, args...)
    return subs, err
}

type CostQuery struct {
    UserID      *uuid.UUID
    ServiceName *string
    FromMonth   time.Time // первый день месяца начала периода
    ToMonth     time.Time // последний день месяца окончания периода
}

func (r *PostgresRepo) TotalCost(ctx context.Context, q CostQuery) (int, error) {
    // Активна: start_date <= ToMonth (конец периода) И (end_date IS NULL OR end_date >= FromMonth)
    query := `
        SELECT COALESCE(SUM(price), 0)
        FROM subscriptions
        WHERE start_date <= $1
          AND (end_date IS NULL OR end_date >= $2)
    `
    args := []interface{}{q.ToMonth, q.FromMonth}
    argIdx := 3

    if q.UserID != nil {
        query += fmt.Sprintf(" AND user_id = $%d", argIdx)
        args = append(args, *q.UserID)
        argIdx++
    }
    if q.ServiceName != nil {
        query += fmt.Sprintf(" AND service_name = $%d", argIdx)
        args = append(args, *q.ServiceName)
        argIdx++
    }

    var total int
    err := r.db.GetContext(ctx, &total, query, args...)
    return total, err
}