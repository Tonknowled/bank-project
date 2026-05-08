package models

import "time"

type User struct {
	ID           int       `json:"id"`
	Email        string    `json:"email"`
	Username     string    `json:"username"`
	PasswordHash string    `json:"-"`
	CreatedAt    time.Time `json:"created_at"`
}

type Account struct {
	ID        int       `json:"id"`
	UserID    int       `json:"user_id"`
	Balance   float64   `json:"balance"`
	Currency  string    `json:"currency"`
	CreatedAt time.Time `json:"created_at"`
}

type Card struct {
	ID                  int       `json:"id"`
	AccountID           int       `json:"account_id"`
	CardNumberMasked    string    `json:"card_number_masked"`
	CardNumberEncrypted string    `json:"-"`
	ExpiryEncrypted     string    `json:"-"`
	CVVHash             string    `json:"-"`
	HMACSignature       string    `json:"-"`
	CreatedAt           time.Time `json:"created_at"`
}

type Transaction struct {
	ID            int       `json:"id"`
	FromAccountID *int      `json:"from_account_id,omitempty"`
	ToAccountID   int       `json:"to_account_id"`
	Amount        float64   `json:"amount"`
	Type          string    `json:"type"`
	CreatedAt     time.Time `json:"created_at"`
}

type Credit struct {
	ID             int       `json:"id"`
	AccountID      int       `json:"account_id"`
	Amount         float64   `json:"amount"`
	InterestRate   float64   `json:"interest_rate"`
	Months         int       `json:"months"`
	MonthlyPayment float64   `json:"monthly_payment"`
	RemainingDebt  float64   `json:"remaining_debt"`
	Status         string    `json:"status"`
	CreatedAt      time.Time `json:"created_at"`
}

type PaymentSchedule struct {
	ID       int       `json:"id"`
	CreditID int       `json:"credit_id"`
	DueDate  time.Time `json:"due_date"`
	Amount   float64   `json:"amount"`
	Paid     bool      `json:"paid"`
	Penalty  float64   `json:"penalty"`
}
