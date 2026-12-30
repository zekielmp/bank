package services

import (
	"crypto/rand"
	"encoding/hex"

	"github.com/zekielmp/bank/internal/models"
)

func newID() (string, error) {
	b := make([]byte, 12)
	if _, err := rand.Read(b); err != nil {
		return "", err
	}
	return "wal_" + hex.EncodeToString(b), nil
}

func CreateWallet(userID, name, currency string) error {
	ctx := Context()
	id, err := newID()
	if err != nil {
		return err
	}

	w := &models.Wallet{RecentTransactions: []models.Transaction{}}

	err = db.QueryRowContext(ctx, `
		INSERT INTO wallets (id, user_id, name, currency, single_transaction_limit, daily_limit)
		VALUES ($1, $2, $3, $4, $5, $6)
		RETURNING id, user_id, name, type, currency, status,
		          available_balance, pending_balance, ledger_balance,
		          single_transaction_limit, daily_limit, created_at, updated_at`,
		id, userID, name, currency, 10_000_000, 50_000_000,
	).Scan(
		&w.ID, &w.UserID, &w.Name, &w.Type, &w.Currency, &w.Status,
		&w.Balance.Available, &w.Balance.Pending, &w.Balance.Ledger,
		&w.Limits.SingleTransaction, &w.Limits.Daily, &w.CreatedAt, &w.UpdatedAt,
	)
	if err != nil {
		return err
	}
	return nil
}

func GetWalletByUserID(userID string) (*models.Wallet, error) {
	ctx := Context()

	var w models.Wallet

	err := db.QueryRowContext(ctx, `
		SELECT id, user_id, name, type, currency, status,
		       available_balance, pending_balance, ledger_balance,
		       single_transaction_limit, daily_limit, created_at, updated_at
		FROM wallets WHERE user_id = $1`, userID).Scan(
		&w.ID, &w.UserID, &w.Name, &w.Type, &w.Currency, &w.Status,
		&w.Balance.Available, &w.Balance.Pending, &w.Balance.Ledger,
		&w.Limits.SingleTransaction, &w.Limits.Daily, &w.CreatedAt, &w.UpdatedAt,
	)
	if err != nil {
		return nil, err
	}

	return &w, nil
}
