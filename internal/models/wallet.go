package models

import "time"

type Wallet struct {
	ID                 string        `json:"id"`
	UserID             string        `json:"user_id"`
	Name               string        `json:"name"`
	Type               string        `json:"type"`
	Currency           string        `json:"currency"`
	Status             Status        `json:"status"`
	Balance            Balance       `json:"balance"`
	Limits             Limits        `json:"limits"`
	Account            Account       `json:"account"`
	RecentTransactions []Transaction `json:"recent_transactions"`
	CreatedAt          time.Time     `json:"created_at"`
	UpdatedAt          time.Time     `json:"updated_at"`
}

// All amounts are in minor units (kobo for NGN).
type Balance struct {
	Available int64 `json:"available"`
	Pending   int64 `json:"pending"`
	Ledger    int64 `json:"ledger"`
}

type Limits struct {
	SingleTransaction int64 `json:"single_transaction"`
	Daily             int64 `json:"daily"`
	DailyUsed         int64 `json:"daily_used"`
}

type Account struct {
	AccountNumber string `json:"account_number"`
	AccountName   string `json:"account_name"`
	BankName      string `json:"bank_name"`
}

type Transaction struct {
	ID          string    `json:"id"`
	Type        TxType    `json:"type"`
	Amount      int64     `json:"amount"`
	Description string    `json:"description"`
	Status      TxStatus  `json:"status"`
	Reference   string    `json:"reference"`
	CreatedAt   time.Time `json:"created_at"`
}

type Status string

const (
	StatusActive Status = "active"
	StatusFrozen Status = "frozen"
	StatusClosed Status = "closed"
)

type TxType string

const (
	TxCredit TxType = "credit"
	TxDebit  TxType = "debit"
)

type TxStatus string

const (
	TxPending    TxStatus = "pending"
	TxSuccessful TxStatus = "successful"
	TxFailed     TxStatus = "failed"
)
