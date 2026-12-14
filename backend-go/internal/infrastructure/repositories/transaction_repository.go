package repositories

import (
	"context"
	"fmt"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/rs/zerolog/log"

	"delala-backend/internal/application/ports"
	"delala-backend/internal/domain/entities"
	"delala-backend/internal/domain/enums"
	"delala-backend/internal/domain/valueobjects"
)

type TransactionRepository struct {
	pool *pgxpool.Pool
}

func NewTransactionRepository(pool *pgxpool.Pool) *TransactionRepository {
	return &TransactionRepository{pool: pool}
}

func (r *TransactionRepository) FindByID(ctx context.Context, id uuid.UUID) (*entities.Transaction, error) {
	query := `
		SELECT id, property_id, buyer_id, seller_name, final_sale_price_etb,
			buyer_commission_rate, seller_commission_rate, buyer_commission_amount_etb,
			seller_commission_amount_etb, transaction_date, payment_status, created_at
		FROM transactions WHERE id = $1
	`
	row := r.pool.QueryRow(ctx, query, id)
	return r.scanTransaction(row)
}

func (r *TransactionRepository) FindByPropertyID(ctx context.Context, propertyID uuid.UUID) ([]*entities.Transaction, error) {
	query := `
		SELECT id, property_id, buyer_id, seller_name, final_sale_price_etb,
			buyer_commission_rate, seller_commission_rate, buyer_commission_amount_etb,
			seller_commission_amount_etb, transaction_date, payment_status, created_at
		FROM transactions WHERE property_id = $1 ORDER BY created_at DESC
	`
	rows, err := r.pool.Query(ctx, query, propertyID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	return r.scanTransactions(rows)
}

func (r *TransactionRepository) FindByBrokerID(ctx context.Context, brokerID uuid.UUID) ([]*entities.Transaction, error) {
	query := `
		SELECT t.id, t.property_id, t.buyer_id, t.seller_name, t.final_sale_price_etb,
			t.buyer_commission_rate, t.seller_commission_rate, t.buyer_commission_amount_etb,
			t.seller_commission_amount_etb, t.transaction_date, t.payment_status, t.created_at
		FROM transactions t
		JOIN properties p ON t.property_id = p.id
		WHERE p.broker_id = $1
		ORDER BY t.created_at DESC
	`
	rows, err := r.pool.Query(ctx, query, brokerID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	return r.scanTransactions(rows)
}

func (r *TransactionRepository) FindAll(ctx context.Context, limit, offset int) ([]*entities.Transaction, error) {
	query := `
		SELECT id, property_id, buyer_id, seller_name, final_sale_price_etb,
			buyer_commission_rate, seller_commission_rate, buyer_commission_amount_etb,
			seller_commission_amount_etb, transaction_date, payment_status, created_at
		FROM transactions ORDER BY created_at DESC LIMIT $1 OFFSET $2
	`
	rows, err := r.pool.Query(ctx, query, limit, offset)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	return r.scanTransactions(rows)
}

func (r *TransactionRepository) Save(ctx context.Context, transaction *entities.Transaction) error {
	query := `
		INSERT INTO transactions (id, property_id, buyer_id, seller_name, final_sale_price_etb,
			buyer_commission_rate, seller_commission_rate, buyer_commission_amount_etb,
			seller_commission_amount_etb, transaction_date, payment_status, created_at)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12)
	`
	_, err := r.pool.Exec(ctx, query,
		transaction.ID, transaction.PropertyID, transaction.BuyerID,
		transaction.SellerName, transaction.FinalSalePriceEtb.Cents(),
		transaction.BuyerCommissionRate, transaction.SellerCommissionRate,
		transaction.BuyerCommissionAmountEtb.Cents(),
		transaction.SellerCommissionAmountEtb.Cents(),
		transaction.TransactionDate, transaction.PaymentStatus.String(), transaction.CreatedAt,
	)
	if err != nil {
		log.Error().Err(err).Msg("Failed to save transaction")
		return fmt.Errorf("failed to save transaction: %w", err)
	}
	return nil
}

func (r *TransactionRepository) Update(ctx context.Context, transaction *entities.Transaction) error {
	query := `
		UPDATE transactions SET property_id = $2, buyer_id = $3, seller_name = $4,
			final_sale_price_etb = $5, buyer_commission_rate = $6, seller_commission_rate = $7,
			buyer_commission_amount_etb = $8, seller_commission_amount_etb = $9,
			transaction_date = $10, payment_status = $11
		WHERE id = $1
	`
	_, err := r.pool.Exec(ctx, query,
		transaction.ID, transaction.PropertyID, transaction.BuyerID,
		transaction.SellerName, transaction.FinalSalePriceEtb.Cents(),
		transaction.BuyerCommissionRate, transaction.SellerCommissionRate,
		transaction.BuyerCommissionAmountEtb.Cents(),
		transaction.SellerCommissionAmountEtb.Cents(),
		transaction.TransactionDate, transaction.PaymentStatus.String(),
	)
	if err != nil {
		log.Error().Err(err).Msg("Failed to update transaction")
		return fmt.Errorf("failed to update transaction: %w", err)
	}
	return nil
}

func (r *TransactionRepository) scanTransaction(row pgx.Row) (*entities.Transaction, error) {
	var transaction entities.Transaction
	var buyerID *uuid.UUID
	var paymentStatusStr string
	var finalSalePriceCents, buyerCommissionCents, sellerCommissionCents int64

	err := row.Scan(
		&transaction.ID, &transaction.PropertyID, &buyerID,
		&transaction.SellerName, &finalSalePriceCents,
		&transaction.BuyerCommissionRate, &transaction.SellerCommissionRate,
		&buyerCommissionCents, &sellerCommissionCents,
		&transaction.TransactionDate, &paymentStatusStr, &transaction.CreatedAt,
	)
	if err != nil {
		if err == pgx.ErrNoRows {
			return nil, nil
		}
		return nil, err
	}

	transaction.BuyerID = buyerID
	transaction.FinalSalePriceEtb = valueobjects.NewMoney(finalSalePriceCents)
	transaction.BuyerCommissionAmountEtb = valueobjects.NewMoney(buyerCommissionCents)
	transaction.SellerCommissionAmountEtb = valueobjects.NewMoney(sellerCommissionCents)

	paymentStatus, err := enums.ParsePaymentStatus(paymentStatusStr)
	if err != nil {
		return nil, fmt.Errorf("invalid payment status in database: %w", err)
	}
	transaction.PaymentStatus = paymentStatus

	return &transaction, nil
}

func (r *TransactionRepository) scanTransactions(rows pgx.Rows) ([]*entities.Transaction, error) {
	transactions := []*entities.Transaction{}
	for rows.Next() {
		t, err := r.scanTransaction(rows)
		if err != nil {
			return nil, err
		}
		if t != nil {
			transactions = append(transactions, t)
		}
	}
	return transactions, rows.Err()
}

var _ ports.TransactionRepository = (*TransactionRepository)(nil)
