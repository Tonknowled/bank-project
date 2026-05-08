package scheduler

import (
	"database/sql"
	"log"
	"time"
)

type Scheduler struct {
	db *sql.DB
}

func NewScheduler(db *sql.DB) *Scheduler {
	return &Scheduler{db: db}
}

func (s *Scheduler) Start() {
	ticker := time.NewTicker(12 * time.Hour)
	go func() {
		for range ticker.C {
			s.processOverduePayments()
		}
	}()
	log.Println("Шедулер запущен (проверка каждые 12 часов)")
}

func (s *Scheduler) processOverduePayments() {
	log.Println("Проверка просроченных платежей...")

	// Находим просроченные платежи
	rows, err := s.db.Query(`
        SELECT ps.id, ps.credit_id, ps.amount, c.account_id, c.interest_rate
        FROM payment_schedules ps
        JOIN credits c ON ps.credit_id = c.id
        WHERE ps.due_date < NOW() 
        AND ps.paid = false 
        AND ps.status = 'pending'
    `)
	if err != nil {
		log.Println("Ошибка поиска просрочек:", err)
		return
	}
	defer rows.Close()

	for rows.Next() {
		var scheduleID, creditID, accountID int
		var amount float64
		var interestRate float64

		rows.Scan(&scheduleID, &creditID, &amount, &accountID, &interestRate)

		// Начисляем штраф (10% от платежа)
		penalty := amount * 0.1

		// Обновляем платёж с штрафом
		_, err := s.db.Exec(`
            UPDATE payment_schedules 
            SET penalty = $1, status = 'overdue' 
            WHERE id = $2`,
			penalty, scheduleID,
		)
		if err != nil {
			log.Printf("Ошибка обновления штрафа для платежа %d: %v", scheduleID, err)
			continue
		}

		log.Printf("Начислен штраф %.2f на платёж %d кредита %d", penalty, scheduleID, creditID)
	}

	log.Println("Обработка просрочек завершена")
}

// Попытка автоматического списания платежа
func (s *Scheduler) TryAutoPay(creditID int, paymentNumber int, amount float64, accountID int) bool {
	tx, err := s.db.Begin()
	if err != nil {
		return false
	}
	defer tx.Rollback()

	// Проверяем баланс
	var balance float64
	err = tx.QueryRow("SELECT balance FROM accounts WHERE id=$1 FOR UPDATE", accountID).Scan(&balance)
	if err != nil {
		return false
	}

	if balance >= amount {
		// Списываем
		_, err = tx.Exec("UPDATE accounts SET balance = balance - $1 WHERE id = $2", amount, accountID)
		if err != nil {
			return false
		}

		// Отмечаем платёж как оплаченный
		_, err = tx.Exec(`
            UPDATE payment_schedules 
            SET paid = true, paid_at = NOW(), status = 'paid' 
            WHERE credit_id = $1 AND payment_number = $2`,
			creditID, paymentNumber,
		)
		if err != nil {
			return false
		}

		// Обновляем остаток долга
		_, err = tx.Exec(`
            UPDATE credits 
            SET remaining_debt = remaining_debt - $1 
            WHERE id = $2`,
			amount, creditID,
		)
		if err != nil {
			return false
		}

		tx.Commit()
		return true
	}

	return false
}
