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
	// Здесь код обработки просрочек
}
