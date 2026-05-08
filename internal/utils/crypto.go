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

func GenerateCardNumber(bin string) string {
	rand.Seed(time.Now().UnixNano())
	if bin == "" {
		bin = "4"
	}
	length := 16 - len(bin)
	for i := 0; i < length-1; i++ {
		bin += strconv.Itoa(rand.Intn(10))
	}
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

func GenerateCVV() string {
	return fmt.Sprintf("%03d", rand.Intn(1000))
}

func GenerateExpiry() string {
	now := time.Now()
	return fmt.Sprintf("%02d/%d", now.Month(), now.Year()+2)
}

func ComputeHMAC(data string, secret []byte) string {
	h := hmac.New(sha256.New, secret)
	h.Write([]byte(data))
	return hex.EncodeToString(h.Sum(nil))
}

func VerifyHMAC(data, mac string, secret []byte) bool {
	expectedMAC := ComputeHMAC(data, secret)
	return hmac.Equal([]byte(mac), []byte(expectedMAC))
}

func MaskCardNumber(cardNumber string) string {
	if len(cardNumber) < 16 {
		return "****"
	}
	return "**** **** **** " + cardNumber[len(cardNumber)-4:]
}
