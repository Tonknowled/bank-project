type Card struct {
	ID                  int       `json:"id"`
	AccountID           int       `json:"account_id"`
	CardNumberMasked    string    `json:"card_number_masked"` // Маскированный номер для показа
	CardNumberEncrypted string    `json:"-"`                  // Зашифрованный номер
	ExpiryEncrypted     string    `json:"-"`                  // Зашифрованный срок
	CVVHash             string    `json:"-"`                  // Хеш CVV
	HMACSignature       string    `json:"-"`                  // HMAC для проверки
	CreatedAt           time.Time `json:"created_at"`
}

type CreateCardRequest struct {
	AccountID int `json:"account_id"`
}