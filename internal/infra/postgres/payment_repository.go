package postgres

import (
	"context"
	"errors"
	"fmt"

	"paymentgrpc/internal/domain"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

type PaymentRepository struct {
	db *pgxpool.Pool
}

func NewPaymentRepository(
	db *pgxpool.Pool,
) (*PaymentRepository, error) {
	if db == nil {
		return nil, errors.New("postgres connection is nil")
	}

	return &PaymentRepository{
		db: db,
	}, nil
}

func (r *PaymentRepository) Create(
	ctx context.Context,
	payment *domain.Payment,
) error {
	query := `
		INSERT INTO payments (
			payment_id,
			order_id,
			amount,
			payment_method,
			status,
			created_at,
			updated_at
		)
		VALUES ($1, $2, $3, $4, $5, $6, $7)
	`

	_, err := r.db.Exec(
		ctx,
		query,
		payment.ID,
		payment.OrderID,
		payment.Amount,
		payment.PaymentMethod,
		payment.Status,
		payment.CreatedAt,
		payment.UpdatedAt,
	)

	if err != nil {
		return fmt.Errorf("create payment: %w", err)
	}

	return nil
}

func (r *PaymentRepository) FindByID(
	ctx context.Context,
	id string,
) (*domain.Payment, error) {
	query := `
		SELECT
			payment_id,
			order_id,
			amount,
			payment_method,
			status,
			created_at,
			updated_at
		FROM payments
		WHERE payment_id = $1
	`

	var payment domain.Payment

	err := r.db.QueryRow(
		ctx,
		query,
		id,
	).Scan(
		&payment.ID,
		&payment.OrderID,
		&payment.Amount,
		&payment.PaymentMethod,
		&payment.Status,
		&payment.CreatedAt,
		&payment.UpdatedAt,
	)

	if errors.Is(err, pgx.ErrNoRows) {
		return nil, domain.ErrPaymentNotFound
	}

	if err != nil {
		return nil, fmt.Errorf("find payment by ID: %w", err)
	}

	return &payment, nil
}

func (r *PaymentRepository) FindAll(
	ctx context.Context,
) ([]*domain.Payment, error) {
	query := `
		SELECT
			payment_id,
			order_id,
			amount,
			payment_method,
			status,
			created_at,
			updated_at
		FROM payments
		ORDER BY created_at DESC
	`

	rows, err := r.db.Query(ctx, query)
	if err != nil {
		return nil, fmt.Errorf("list payments: %w", err)
	}

	defer rows.Close()

	payments := make([]*domain.Payment, 0)

	for rows.Next() {
		var payment domain.Payment

		if err := rows.Scan(
			&payment.ID,
			&payment.OrderID,
			&payment.Amount,
			&payment.PaymentMethod,
			&payment.Status,
			&payment.CreatedAt,
			&payment.UpdatedAt,
		); err != nil {
			return nil, fmt.Errorf("scan payment: %w", err)
		}

		payments = append(payments, &payment)
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate payments: %w", err)
	}

	return payments, nil
}
