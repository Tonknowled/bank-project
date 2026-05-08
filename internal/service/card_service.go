package service

import (
	"database/sql"
	"errors"
	"log"

	"bank-project/internal/utils"

	"golang.org/x/crypto/bcrypt"
)

type CardService struct {
	db         *sql.DB
	hmacSecret []byte
}

func NewCardService(db *sql.DB, hmacSecret []byte) *CardService {
	return &CardService{
		db:         db,
		hmacSecret: hmacSecret,
	}
}

// Создание новой карты
func (s *CardService) CreateCard(accountID, userID int) (map[string]interface{}, error) {
	// Проверяем, что счёт принадлежит пользователю
	var ownerID int
	err := s.db.QueryRow("SELECT user_id FROM accounts WHERE id=$1", accountID).Scan(&ownerID)
	if err != nil {
		return nil, errors.New("счёт не найден")
	}
	if ownerID != userID {
		return nil, errors.New("нет доступа к этому счёту")
	}

	// Генерируем данные карты
	cardNumber := utils.GenerateCardNumber("4") // Visa
	cvv := utils.GenerateCVV()
	expiry := utils.GenerateExpiry()

	// Хешируем CVV
	cvvHash, err := bcrypt.GenerateFromPassword([]byte(cvv), bcrypt.DefaultCost)
	if err != nil {
		return nil, errors.New("ошибка шифрования CVV")
	}

	// TODO: Добавить PGP шифрование для cardNumber и expiry
	// Пока сохраняем в открытом виде (добавим шифрование позже)

	// Вычисляем HMAC для проверки целостности
	hmacSignature := utils.ComputeHMAC(cardNumber+expiry, s.hmacSecret)

	// Сохраняем в базу
	var cardID int
	err = s.db.QueryRow(`
        INSERT INTO cards (account_id, card_number_encrypted, expiry_encrypted, cvv_hash, hmac_signature) 
        VALUES ($1, $2, $3, $4, $5) RETURNING id`,
		accountID, cardNumber, expiry, string(cvvHash), hmacSignature,
	).Scan(&cardID)

	if err != nil {
		log.Println("Ошибка создания карты:", err)
		return nil, errors.New("ошибка создания карты")
	}

	return map[string]interface{}{
		"id":          cardID,
		"account_id":  accountID,
		"card_number": utils.MaskCardNumber(cardNumber),
		"expiry":      expiry,
		"message":     "Карта успешно создана",
	}, nil
}

// Получение карт пользователя
func (s *CardService) GetUserCards(userID int) ([]map[string]interface{}, error) {
	rows, err := s.db.Query(`
        SELECT c.id, c.account_id, c.card_number_encrypted, c.expiry_encrypted, c.created_at
        FROM cards c
        JOIN accounts a ON c.account_id = a.id
        WHERE a.user_id = $1
        ORDER BY c.created_at DESC
    `, userID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var cards []map[string]interface{}
	for rows.Next() {
		var id, accountID int
		var cardNumberEncrypted, expiryEncrypted string
		var createdAt string

		err := rows.Scan(&id, &accountID, &cardNumberEncrypted, &expiryEncrypted, &createdAt)
		if err != nil {
			continue
		}

		// TODO: Расшифровка PGP
		// Пока используем как есть

		cards = append(cards, map[string]interface{}{
			"id":                 id,
			"account_id":         accountID,
			"card_number_masked": utils.MaskCardNumber(cardNumberEncrypted),
			"expiry":             expiryEncrypted,
			"created_at":         createdAt,
		})
	}

	return cards, nil
}
