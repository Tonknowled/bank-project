package service

import (
	"database/sql"
)

type CardService struct {
	db *sql.DB
}

func NewCardService(db *sql.DB) *CardService {
	return &CardService{db: db}
}

// Другие методы будут добавлены позже
