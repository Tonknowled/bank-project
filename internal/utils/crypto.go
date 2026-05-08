package utils

import (
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"math/rand"
	"strconv"
	"time"
)

// Алгоритм Луна для проверки валидности номера карты
func LuhnCheck(cardNumber string) bool {
	sum := 0
	alternate := false

	for i := len(cardNumber) - 1; i >= 0; i-- {
		n, _ := strconv.Atoi(string(cardNumber[i]))
		if alternate {
			n *= 2
			if n > 9 {
				n = n%10 + 1
			}
		}
		sum += n
		alternate = !alternate
	}
	return sum%10 == 0
}

// Генерация валидного номера карты (алгоритм Луна)
func GenerateCardNumber(bin string) string {
	rand.Seed(time.Now().UnixNano())

	if bin == "" {
		bin = "4" // Visa по умолчанию
	}

	// Генерируем первые 15 цифр
	length := 16 - len(bin)
	for i := 0; i < length-1; i++ {
		bin += strconv.Itoa(rand.Intn(10))
	}

	// Вычисляем контрольную цифру (алгоритм Луна)
	sum := 0
	alternate := true

	for i := len(bin) - 1; i >= 0; i-- {
		n, _ := strconv.Atoi(string(bin[i]))
		if alternate {
			n *= 2
			if n > 9 {
				n = n%10 + 1
			}
		}
		sum += n
		alternate = !alternate
	}

	checkDigit := (sum * 9) % 10
	return bin + strconv.Itoa(checkDigit)
}

// Генерация CVV
func GenerateCVV() string {
	return fmt.Sprintf("%03d", rand.Intn(1000))
}

// Генерация срока действия (2 года от текущей даты)
func GenerateExpiry() string {
	now := time.Now()
	return fmt.Sprintf("%02d/%d", now.Month(), now.Year()+2)
}

// HMAC-SHA256 для проверки целостности
func ComputeHMAC(data string, secret []byte) string {
	h := hmac.New(sha256.New, secret)
	h.Write([]byte(data))
	return hex.EncodeToString(h.Sum(nil))
}

// Проверка HMAC
func VerifyHMAC(data, mac string, secret []byte) bool {
	expectedMAC := ComputeHMAC(data, secret)
	return hmac.Equal([]byte(mac), []byte(expectedMAC))
}

// Маскирование номера карты (показываем только последние 4 цифры)
func MaskCardNumber(cardNumber string) string {
	if len(cardNumber) < 16 {
		return "****"
	}
	return "**** **** **** " + cardNumber[len(cardNumber)-4:]
}
