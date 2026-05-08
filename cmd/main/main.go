package main

import (
	"context"
	"crypto/hmac"
	"crypto/sha256"
	"database/sql"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"math"
	"math/rand"
	"net/http"
	"os"
	"strings"
	"time"

	"github.com/golang-jwt/jwt/v5"
	"github.com/gorilla/mux"
	_ "github.com/lib/pq"
	"github.com/sirupsen/logrus"
	"golang.org/x/crypto/bcrypt"
)

type User struct {
	ID       int    `json:"id"`
	Email    string `json:"email"`
	Username string `json:"username"`
}

type RegisterRequest struct {
	Email    string `json:"email"`
	Username string `json:"username"`
	Password string `json:"password"`
}

type LoginRequest struct {
	Email    string `json:"email"`
	Password string `json:"password"`
}

type LoginResponse struct {
	Token string `json:"token"`
}

type Account struct {
	ID      int     `json:"id"`
	UserID  int     `json:"user_id"`
	Balance float64 `json:"balance"`
}

type TransferRequest struct {
	FromAccountID int     `json:"from_account_id"`
	ToAccountID   int     `json:"to_account_id"`
	Amount        float64 `json:"amount"`
}

type CreditRequest struct {
	AccountID int     `json:"account_id"`
	Amount    float64 `json:"amount"`
	Months    int     `json:"months"`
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

var db *sql.DB
var jwtSecret []byte

func main() {
	envMap := readEnvFile(".env")

	dbHost := getEnvValue(envMap, "DB_HOST", "localhost")
	dbPort := getEnvValue(envMap, "DB_PORT", "5432")
	dbUser := getEnvValue(envMap, "DB_USER", "bankuser")
	dbPassword := getEnvValue(envMap, "DB_PASSWORD", "123456")
	dbName := getEnvValue(envMap, "DB_NAME", "bankdb")

	jwtSecretStr := getEnvValue(envMap, "JWT_SECRET", "my_secret_key")
	jwtSecret = []byte(jwtSecretStr)

	connStr := fmt.Sprintf(
		"host=%s port=%s user=%s password=%s dbname=%s sslmode=disable",
		dbHost, dbPort, dbUser, dbPassword, dbName,
	)

	fmt.Println("Подключение к БД:")
	fmt.Printf("   host=%s, port=%s, user=%s, dbname=%s\n", dbHost, dbPort, dbUser, dbName)

	var err error
	db, err = sql.Open("postgres", connStr)
	if err != nil {
		logrus.Fatal("Ошибка Open:", err)
	}
	defer db.Close()

	err = db.Ping()
	if err != nil {
		logrus.Fatal("Не могу подключиться к PostgreSQL:", err)
	}

	fmt.Println("Подключено к PostgreSQL!")

	createTables()

	r := mux.NewRouter()

	r.HandleFunc("/register", registerHandler).Methods("POST")
	r.HandleFunc("/login", loginHandler).Methods("POST")
	r.HandleFunc("/health", healthHandler).Methods("GET")

	protected := r.PathPrefix("/api").Subrouter()
	protected.Use(authMiddleware)
	protected.HandleFunc("/me", getMeHandler).Methods("GET")
	protected.HandleFunc("/accounts", createAccountHandler).Methods("POST")
	protected.HandleFunc("/accounts", getMyAccountsHandler).Methods("GET")
	protected.HandleFunc("/transfer", transferHandler).Methods("POST")
	protected.HandleFunc("/deposit", depositHandler).Methods("POST")
	protected.HandleFunc("/cards", createCardHandler).Methods("POST")
	protected.HandleFunc("/cards", getMyCardsHandler).Methods("GET")
	protected.HandleFunc("/credits", createCreditHandler).Methods("POST")
	protected.HandleFunc("/credits", getMyCreditsHandler).Methods("GET")
	protected.HandleFunc("/credits/{creditId}/schedule", getPaymentScheduleHandler).Methods("GET")
	protected.HandleFunc("/test/scheduler", testSchedulerHandler).Methods("GET")
	protected.HandleFunc("/test/force-payment", forcePaymentHandler).Methods("POST")

	port := getEnvValue(envMap, "PORT", "8080")
	fmt.Printf("\nСЕРВЕР ЗАПУЩЕН на http://localhost:%s\n", port)

	logrus.Fatal(http.ListenAndServe(":"+port, r))
}

func readEnvFile(filename string) map[string]string {
	envMap := make(map[string]string)
	content, err := os.ReadFile(filename)
	if err != nil {
		fmt.Println(".env файл не найден")
		return envMap
	}
	lines := strings.Split(string(content), "\n")
	for _, line := range lines {
		line = strings.TrimSpace(line)
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		parts := strings.SplitN(line, "=", 2)
		if len(parts) == 2 {
			envMap[strings.TrimSpace(parts[0])] = strings.TrimSpace(parts[1])
		}
	}
	fmt.Println(".env файл загружен")
	return envMap
}

func getEnvValue(envMap map[string]string, key, defaultValue string) string {
	if value, ok := envMap[key]; ok && value != "" {
		return value
	}
	return defaultValue
}

func createTables() {
	queries := []string{
		`CREATE TABLE IF NOT EXISTS users (
            id SERIAL PRIMARY KEY,
            email VARCHAR(255) UNIQUE NOT NULL,
            username VARCHAR(100) UNIQUE NOT NULL,
            password_hash VARCHAR(255) NOT NULL,
            created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
        );`,
		`CREATE TABLE IF NOT EXISTS accounts (
            id SERIAL PRIMARY KEY,
            user_id INT NOT NULL REFERENCES users(id) ON DELETE CASCADE,
            balance DECIMAL(15,2) DEFAULT 0 CHECK (balance >= 0),
            currency VARCHAR(3) DEFAULT 'RUB',
            created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
        );`,
		`CREATE TABLE IF NOT EXISTS transactions (
            id SERIAL PRIMARY KEY,
            from_account_id INT REFERENCES accounts(id),
            to_account_id INT NOT NULL REFERENCES accounts(id),
            amount DECIMAL(15,2) NOT NULL CHECK (amount > 0),
            type VARCHAR(50) NOT NULL,
            created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
        );`,
		`CREATE TABLE IF NOT EXISTS cards (
            id SERIAL PRIMARY KEY,
            account_id INT NOT NULL REFERENCES accounts(id) ON DELETE CASCADE,
            card_number_encrypted TEXT NOT NULL,
            expiry_encrypted TEXT NOT NULL,
            cvv_hash VARCHAR(255) NOT NULL,
            hmac_signature TEXT NOT NULL,
            created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
        );`,
		`CREATE TABLE IF NOT EXISTS credits (
            id SERIAL PRIMARY KEY,
            account_id INT NOT NULL REFERENCES accounts(id) ON DELETE CASCADE,
            amount DECIMAL(15,2) NOT NULL CHECK (amount > 0),
            interest_rate DECIMAL(5,2) NOT NULL,
            months INT NOT NULL CHECK (months > 0),
            monthly_payment DECIMAL(15,2) NOT NULL,
            remaining_debt DECIMAL(15,2) NOT NULL,
            status VARCHAR(50) DEFAULT 'active',
            created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
        );`,
		`CREATE TABLE IF NOT EXISTS payment_schedules (
            id SERIAL PRIMARY KEY,
            credit_id INT NOT NULL REFERENCES credits(id) ON DELETE CASCADE,
            payment_number INT NOT NULL,
            due_date DATE NOT NULL,
            amount DECIMAL(15,2) NOT NULL,
            principal_amount DECIMAL(15,2) NOT NULL,
            interest_amount DECIMAL(15,2) NOT NULL,
            paid BOOLEAN DEFAULT FALSE,
            paid_at TIMESTAMP,
            penalty DECIMAL(15,2) DEFAULT 0,
            status VARCHAR(50) DEFAULT 'pending'
        );`,
	}
	for _, query := range queries {
		_, err := db.Exec(query)
		if err != nil {
			logrus.Println("Ошибка таблицы:", err)
		}
	}
	fmt.Println("Таблицы готовы")
}

func healthHandler(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]string{"status": "ok"})
}

func registerHandler(w http.ResponseWriter, r *http.Request) {
	var req RegisterRequest
	json.NewDecoder(r.Body).Decode(&req)
	if req.Email == "" || req.Username == "" || req.Password == "" {
		http.Error(w, "Все поля обязательны", http.StatusBadRequest)
		return
	}
	hashedPassword, _ := bcrypt.GenerateFromPassword([]byte(req.Password), bcrypt.DefaultCost)
	var userID int
	err := db.QueryRow(
		"INSERT INTO users (email, username, password_hash) VALUES ($1, $2, $3) RETURNING id",
		req.Email, req.Username, string(hashedPassword),
	).Scan(&userID)
	if err != nil {
		http.Error(w, "Пользователь уже существует", http.StatusConflict)
		return
	}
	db.Exec("INSERT INTO accounts (user_id, balance) VALUES ($1, 0)", userID)
	w.WriteHeader(http.StatusCreated)
	json.NewEncoder(w).Encode(map[string]string{"message": "Зарегистрирован"})
}

func loginHandler(w http.ResponseWriter, r *http.Request) {
	var req LoginRequest
	json.NewDecoder(r.Body).Decode(&req)
	var user struct {
		ID           int
		Email        string
		Username     string
		PasswordHash string
	}
	err := db.QueryRow(
		"SELECT id, email, username, password_hash FROM users WHERE email=$1",
		req.Email,
	).Scan(&user.ID, &user.Email, &user.Username, &user.PasswordHash)
	if err != nil {
		http.Error(w, "Неверный email", http.StatusUnauthorized)
		return
	}
	err = bcrypt.CompareHashAndPassword([]byte(user.PasswordHash), []byte(req.Password))
	if err != nil {
		http.Error(w, "Неверный пароль", http.StatusUnauthorized)
		return
	}
	token := jwt.NewWithClaims(jwt.SigningMethodHS256, jwt.MapClaims{
		"user_id": float64(user.ID),
		"exp":     time.Now().Add(24 * time.Hour).Unix(),
	})
	tokenString, _ := token.SignedString(jwtSecret)
	json.NewEncoder(w).Encode(LoginResponse{Token: tokenString})
}

func authMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		tokenString := r.Header.Get("Authorization")
		if tokenString == "" {
			http.Error(w, "Требуется авторизация", http.StatusUnauthorized)
			return
		}
		if len(tokenString) > 7 && tokenString[:7] == "Bearer " {
			tokenString = tokenString[7:]
		}
		token, err := jwt.Parse(tokenString, func(token *jwt.Token) (interface{}, error) {
			return jwtSecret, nil
		})
		if err != nil || !token.Valid {
			http.Error(w, "Неверный токен", http.StatusUnauthorized)
			return
		}
		if claims, ok := token.Claims.(jwt.MapClaims); ok {
			userID := int(claims["user_id"].(float64))
			ctx := context.WithValue(r.Context(), "userID", userID)
			next.ServeHTTP(w, r.WithContext(ctx))
			return
		}
		http.Error(w, "Неверный токен", http.StatusUnauthorized)
	})
}

func getMeHandler(w http.ResponseWriter, r *http.Request) {
	userID := r.Context().Value("userID").(int)
	var user User
	db.QueryRow("SELECT id, email, username FROM users WHERE id=$1", userID).Scan(&user.ID, &user.Email, &user.Username)
	json.NewEncoder(w).Encode(user)
}

func createAccountHandler(w http.ResponseWriter, r *http.Request) {
	userID := r.Context().Value("userID").(int)
	var accountID int
	db.QueryRow("INSERT INTO accounts (user_id, balance) VALUES ($1, 0) RETURNING id", userID).Scan(&accountID)
	json.NewEncoder(w).Encode(map[string]interface{}{"id": accountID, "user_id": userID, "balance": 0})
}

func getMyAccountsHandler(w http.ResponseWriter, r *http.Request) {
	userID := r.Context().Value("userID").(int)
	rows, _ := db.Query("SELECT id, user_id, balance FROM accounts WHERE user_id=$1", userID)
	defer rows.Close()
	var accounts []Account
	for rows.Next() {
		var acc Account
		rows.Scan(&acc.ID, &acc.UserID, &acc.Balance)
		accounts = append(accounts, acc)
	}
	json.NewEncoder(w).Encode(accounts)
}

func depositHandler(w http.ResponseWriter, r *http.Request) {
	userID := r.Context().Value("userID").(int)

	var req struct {
		AccountID int     `json:"account_id"`
		Amount    float64 `json:"amount"`
	}
	json.NewDecoder(r.Body).Decode(&req)

	if req.Amount <= 0 {
		http.Error(w, "Сумма должна быть положительной", http.StatusBadRequest)
		return
	}

	var ownerID int
	err := db.QueryRow("SELECT user_id FROM accounts WHERE id=$1", req.AccountID).Scan(&ownerID)
	if err != nil {
		http.Error(w, "Счёт не найден", http.StatusNotFound)
		return
	}
	if ownerID != userID {
		http.Error(w, "Нет доступа к этому счёту", http.StatusForbidden)
		return
	}

	_, err = db.Exec("UPDATE accounts SET balance = balance + $1 WHERE id = $2", req.Amount, req.AccountID)
	if err != nil {
		http.Error(w, "Ошибка пополнения", http.StatusInternalServerError)
		return
	}

	_, err = db.Exec("INSERT INTO transactions (to_account_id, amount, type) VALUES ($1, $2, 'deposit')", req.AccountID, req.Amount)
	if err != nil {
		logrus.Println("Ошибка записи транзакции:", err)
	}

	json.NewEncoder(w).Encode(map[string]interface{}{
		"message":    "Счёт успешно пополнен",
		"account_id": req.AccountID,
		"amount":     req.Amount,
	})
}

func transferHandler(w http.ResponseWriter, r *http.Request) {
	userID := r.Context().Value("userID").(int)

	var req TransferRequest
	json.NewDecoder(r.Body).Decode(&req)

	if req.Amount <= 0 {
		http.Error(w, "Сумма должна быть положительной", http.StatusBadRequest)
		return
	}

	if req.FromAccountID == req.ToAccountID {
		http.Error(w, "Нельзя перевести на тот же счёт", http.StatusBadRequest)
		return
	}

	var ownerID int
	err := db.QueryRow("SELECT user_id FROM accounts WHERE id=$1", req.FromAccountID).Scan(&ownerID)
	if err != nil {
		http.Error(w, "Счёт отправителя не найден", http.StatusNotFound)
		return
	}
	if ownerID != userID {
		http.Error(w, "Нет доступа к этому счёту", http.StatusForbidden)
		return
	}

	tx, err := db.Begin()
	if err != nil {
		http.Error(w, "Ошибка сервера", http.StatusInternalServerError)
		return
	}
	defer tx.Rollback()

	var fromBalance float64
	err = tx.QueryRow("SELECT balance FROM accounts WHERE id=$1 FOR UPDATE", req.FromAccountID).Scan(&fromBalance)
	if err != nil {
		http.Error(w, "Ошибка проверки баланса", http.StatusInternalServerError)
		return
	}

	if fromBalance < req.Amount {
		http.Error(w, "Недостаточно средств", http.StatusBadRequest)
		return
	}

	var toBalance float64
	err = tx.QueryRow("SELECT balance FROM accounts WHERE id=$1 FOR UPDATE", req.ToAccountID).Scan(&toBalance)
	if err != nil {
		http.Error(w, "Счёт получателя не найден", http.StatusBadRequest)
		return
	}

	_, err = tx.Exec("UPDATE accounts SET balance = balance - $1 WHERE id = $2", req.Amount, req.FromAccountID)
	if err != nil {
		http.Error(w, "Ошибка списания", http.StatusInternalServerError)
		return
	}

	_, err = tx.Exec("UPDATE accounts SET balance = balance + $1 WHERE id = $2", req.Amount, req.ToAccountID)
	if err != nil {
		http.Error(w, "Ошибка зачисления", http.StatusInternalServerError)
		return
	}

	_, err = tx.Exec("INSERT INTO transactions (from_account_id, to_account_id, amount, type) VALUES ($1, $2, $3, 'transfer')", req.FromAccountID, req.ToAccountID, req.Amount)
	if err != nil {
		http.Error(w, "Ошибка записи транзакции", http.StatusInternalServerError)
		return
	}

	err = tx.Commit()
	if err != nil {
		http.Error(w, "Ошибка подтверждения перевода", http.StatusInternalServerError)
		return
	}

	json.NewEncoder(w).Encode(map[string]interface{}{
		"message":         "Перевод успешно выполнен",
		"from_account_id": req.FromAccountID,
		"to_account_id":   req.ToAccountID,
		"amount":          req.Amount,
	})
}

func createCardHandler(w http.ResponseWriter, r *http.Request) {
	userID := r.Context().Value("userID").(int)

	var req struct {
		AccountID int `json:"account_id"`
	}
	json.NewDecoder(r.Body).Decode(&req)

	if req.AccountID == 0 {
		http.Error(w, "account_id обязателен", http.StatusBadRequest)
		return
	}

	var ownerID int
	err := db.QueryRow("SELECT user_id FROM accounts WHERE id=$1", req.AccountID).Scan(&ownerID)
	if err != nil {
		http.Error(w, "Счёт не найден", http.StatusNotFound)
		return
	}
	if ownerID != userID {
		http.Error(w, "Нет доступа к этому счёту", http.StatusForbidden)
		return
	}

	cardNumber := generateCardNumber()
	cvv := generateCVV()
	expiry := generateExpiry()

	cvvHash, _ := bcrypt.GenerateFromPassword([]byte(cvv), bcrypt.DefaultCost)

	hmacSecret := []byte("hmac_secret_key_2024")
	hmacSignature := computeHMAC(cardNumber+expiry, hmacSecret)

	var cardID int
	err = db.QueryRow(`
        INSERT INTO cards (account_id, card_number_encrypted, expiry_encrypted, cvv_hash, hmac_signature) 
        VALUES ($1, $2, $3, $4, $5) RETURNING id`,
		req.AccountID, cardNumber, expiry, string(cvvHash), hmacSignature,
	).Scan(&cardID)

	if err != nil {
		logrus.Println("Ошибка создания карты:", err)
		http.Error(w, "Ошибка создания карты", http.StatusInternalServerError)
		return
	}

	json.NewEncoder(w).Encode(map[string]interface{}{
		"id":          cardID,
		"account_id":  req.AccountID,
		"card_number": maskCardNumber(cardNumber),
		"expiry":      expiry,
		"message":     "Карта успешно создана",
	})
}

func getMyCardsHandler(w http.ResponseWriter, r *http.Request) {
	userID := r.Context().Value("userID").(int)

	rows, err := db.Query(`
        SELECT c.id, c.account_id, c.card_number_encrypted, c.expiry_encrypted, c.created_at
        FROM cards c
        JOIN accounts a ON c.account_id = a.id
        WHERE a.user_id = $1
        ORDER BY c.created_at DESC
    `, userID)
	if err != nil {
		http.Error(w, "Ошибка получения карт", http.StatusInternalServerError)
		return
	}
	defer rows.Close()

	var cards []map[string]interface{}
	for rows.Next() {
		var id, accountID int
		var cardNumberEncrypted, expiryEncrypted string
		var createdAt string

		rows.Scan(&id, &accountID, &cardNumberEncrypted, &expiryEncrypted, &createdAt)

		cards = append(cards, map[string]interface{}{
			"id":                 id,
			"account_id":         accountID,
			"card_number_masked": maskCardNumber(cardNumberEncrypted),
			"expiry":             expiryEncrypted,
			"created_at":         createdAt,
		})
	}

	json.NewEncoder(w).Encode(cards)
}

func createCreditHandler(w http.ResponseWriter, r *http.Request) {
	userID := r.Context().Value("userID").(int)

	var req CreditRequest
	json.NewDecoder(r.Body).Decode(&req)

	if req.AccountID == 0 || req.Amount <= 0 || req.Months <= 0 {
		http.Error(w, "Все поля обязательны", http.StatusBadRequest)
		return
	}

	if req.Months > 60 {
		http.Error(w, "Максимальный срок кредита - 60 месяцев", http.StatusBadRequest)
		return
	}

	var ownerID int
	err := db.QueryRow("SELECT user_id FROM accounts WHERE id=$1", req.AccountID).Scan(&ownerID)
	if err != nil {
		http.Error(w, "Счёт не найден", http.StatusNotFound)
		return
	}
	if ownerID != userID {
		http.Error(w, "Нет доступа к этому счёту", http.StatusForbidden)
		return
	}

	interestRate := 21.0

	monthlyPayment := calculateAnnuityPayment(req.Amount, interestRate, req.Months)
	schedule := calculatePaymentSchedule(req.Amount, interestRate, req.Months, monthlyPayment)

	tx, err := db.Begin()
	if err != nil {
		http.Error(w, "Ошибка сервера", http.StatusInternalServerError)
		return
	}
	defer tx.Rollback()

	var creditID int
	remainingDebt := req.Amount
	err = tx.QueryRow(`
        INSERT INTO credits (account_id, amount, interest_rate, months, monthly_payment, remaining_debt, status) 
        VALUES ($1, $2, $3, $4, $5, $6, 'active') RETURNING id`,
		req.AccountID, req.Amount, interestRate, req.Months, monthlyPayment, remainingDebt,
	).Scan(&creditID)
	if err != nil {
		http.Error(w, "Ошибка создания кредита", http.StatusInternalServerError)
		return
	}

	for _, payment := range schedule {
		_, err = tx.Exec(`
            INSERT INTO payment_schedules (credit_id, payment_number, due_date, amount, principal_amount, interest_amount, status) 
            VALUES ($1, $2, $3, $4, $5, $6, 'pending')`,
			creditID,
			payment["payment_number"],
			payment["due_date"],
			payment["amount"],
			payment["principal_amount"],
			payment["interest_amount"],
		)
		if err != nil {
			http.Error(w, "Ошибка сохранения графика", http.StatusInternalServerError)
			return
		}
	}

	_, err = tx.Exec("UPDATE accounts SET balance = balance + $1 WHERE id = $2", req.Amount, req.AccountID)
	if err != nil {
		http.Error(w, "Ошибка зачисления", http.StatusInternalServerError)
		return
	}

	_, err = tx.Exec("INSERT INTO transactions (to_account_id, amount, type) VALUES ($1, $2, 'credit')", req.AccountID, req.Amount)
	if err != nil {
		logrus.Println("Ошибка записи транзакции:", err)
	}

	err = tx.Commit()
	if err != nil {
		http.Error(w, "Ошибка подтверждения", http.StatusInternalServerError)
		return
	}

	json.NewEncoder(w).Encode(map[string]interface{}{
		"message":         "Кредит одобрен и зачислен на счёт",
		"credit_id":       creditID,
		"amount":          req.Amount,
		"interest_rate":   interestRate,
		"months":          req.Months,
		"monthly_payment": monthlyPayment,
		"total_payment":   monthlyPayment * float64(req.Months),
		"overpayment":     monthlyPayment*float64(req.Months) - req.Amount,
	})
}

func getMyCreditsHandler(w http.ResponseWriter, r *http.Request) {
	userID := r.Context().Value("userID").(int)

	rows, err := db.Query(`
        SELECT c.id, c.account_id, c.amount, c.interest_rate, c.months, 
               c.monthly_payment, c.remaining_debt, c.status, c.created_at
        FROM credits c
        JOIN accounts a ON c.account_id = a.id
        WHERE a.user_id = $1
        ORDER BY c.created_at DESC`,
		userID,
	)
	if err != nil {
		http.Error(w, "Ошибка получения кредитов", http.StatusInternalServerError)
		return
	}
	defer rows.Close()

	var credits []map[string]interface{}
	for rows.Next() {
		var credit Credit
		rows.Scan(&credit.ID, &credit.AccountID, &credit.Amount, &credit.InterestRate,
			&credit.Months, &credit.MonthlyPayment, &credit.RemainingDebt,
			&credit.Status, &credit.CreatedAt)

		credits = append(credits, map[string]interface{}{
			"id":              credit.ID,
			"account_id":      credit.AccountID,
			"amount":          credit.Amount,
			"interest_rate":   credit.InterestRate,
			"months":          credit.Months,
			"monthly_payment": credit.MonthlyPayment,
			"remaining_debt":  credit.RemainingDebt,
			"status":          credit.Status,
			"created_at":      credit.CreatedAt,
		})
	}

	json.NewEncoder(w).Encode(credits)
}

func getPaymentScheduleHandler(w http.ResponseWriter, r *http.Request) {
	userID := r.Context().Value("userID").(int)

	vars := mux.Vars(r)
	creditID := vars["creditId"]

	var creditAccountID int
	err := db.QueryRow(`
        SELECT c.account_id FROM credits c
        JOIN accounts a ON c.account_id = a.id
        WHERE c.id = $1 AND a.user_id = $2`,
		creditID, userID,
	).Scan(&creditAccountID)
	if err != nil {
		http.Error(w, "Кредит не найден", http.StatusNotFound)
		return
	}

	rows, err := db.Query(`
        SELECT payment_number, due_date, amount, principal_amount, interest_amount, paid, status 
        FROM payment_schedules 
        WHERE credit_id = $1 
        ORDER BY payment_number`,
		creditID,
	)
	if err != nil {
		http.Error(w, "Ошибка получения графика", http.StatusInternalServerError)
		return
	}
	defer rows.Close()

	var schedule []map[string]interface{}
	for rows.Next() {
		var paymentNumber int
		var dueDate time.Time
		var amount, principalAmount, interestAmount float64
		var paid bool
		var status string

		rows.Scan(&paymentNumber, &dueDate, &amount, &principalAmount, &interestAmount, &paid, &status)

		schedule = append(schedule, map[string]interface{}{
			"payment_number":   paymentNumber,
			"due_date":         dueDate.Format("2006-01-02"),
			"amount":           amount,
			"principal_amount": principalAmount,
			"interest_amount":  interestAmount,
			"paid":             paid,
			"status":           status,
		})
	}

	json.NewEncoder(w).Encode(map[string]interface{}{
		"credit_id": creditID,
		"schedule":  schedule,
	})
}

func testSchedulerHandler(w http.ResponseWriter, r *http.Request) {
	rows, err := db.Query(`
        SELECT ps.id, ps.credit_id, ps.payment_number, ps.amount, ps.due_date, c.account_id
        FROM payment_schedules ps
        JOIN credits c ON ps.credit_id = c.id
        WHERE ps.due_date < NOW() AND ps.paid = false
    `)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	defer rows.Close()

	results := []map[string]interface{}{}
	for rows.Next() {
		var id, creditID, paymentNumber, accountID int
		var amount float64
		var dueDate time.Time

		rows.Scan(&id, &creditID, &paymentNumber, &amount, &dueDate, &accountID)

		results = append(results, map[string]interface{}{
			"schedule_id":    id,
			"credit_id":      creditID,
			"payment_number": paymentNumber,
			"amount":         amount,
			"due_date":       dueDate,
			"account_id":     accountID,
		})
	}

	json.NewEncoder(w).Encode(map[string]interface{}{
		"overdue_payments": results,
		"message":          "Для теста измените дату платежа в БД на вчерашнюю",
	})
}

func forcePaymentHandler(w http.ResponseWriter, r *http.Request) {
	var req struct {
		CreditID      int `json:"credit_id"`
		PaymentNumber int `json:"payment_number"`
	}
	json.NewDecoder(r.Body).Decode(&req)

	var amount float64
	var accountID int
	err := db.QueryRow(`
        SELECT ps.amount, c.account_id
        FROM payment_schedules ps
        JOIN credits c ON ps.credit_id = c.id
        WHERE ps.credit_id = $1 AND ps.payment_number = $2
    `, req.CreditID, req.PaymentNumber).Scan(&amount, &accountID)
	if err != nil {
		http.Error(w, "Платёж не найден", http.StatusNotFound)
		return
	}

	var balance float64
	db.QueryRow("SELECT balance FROM accounts WHERE id=$1", accountID).Scan(&balance)

	if balance >= amount {
		db.Exec("UPDATE accounts SET balance = balance - $1 WHERE id = $2", amount, accountID)
		db.Exec(`UPDATE payment_schedules SET paid = true, paid_at = NOW(), status = 'paid' 
                 WHERE credit_id = $1 AND payment_number = $2`, req.CreditID, req.PaymentNumber)
		db.Exec("UPDATE credits SET remaining_debt = remaining_debt - $1 WHERE id = $2", amount, req.CreditID)

		json.NewEncoder(w).Encode(map[string]interface{}{
			"message":     "Платёж успешно списан",
			"amount":      amount,
			"new_balance": balance - amount,
		})
	} else {
		json.NewEncoder(w).Encode(map[string]interface{}{
			"message":  "Недостаточно средств для списания",
			"balance":  balance,
			"required": amount,
		})
	}
}

// Вспомогательные функции
func generateCardNumber() string {
	rand.Seed(time.Now().UnixNano())
	cardNumber := "4"
	for i := 0; i < 14; i++ {
		cardNumber += fmt.Sprintf("%d", rand.Intn(10))
	}
	sum := 0
	for i := len(cardNumber) - 1; i >= 0; i-- {
		n := int(cardNumber[i] - '0')
		if (len(cardNumber)-i)%2 == 0 {
			n *= 2
			if n > 9 {
				n = n%10 + 1
			}
		}
		sum += n
	}
	checkDigit := (10 - (sum % 10)) % 10
	return cardNumber + fmt.Sprintf("%d", checkDigit)
}

func generateCVV() string {
	return fmt.Sprintf("%03d", rand.Intn(1000))
}

func generateExpiry() string {
	now := time.Now()
	return fmt.Sprintf("%02d/%d", now.Month(), now.Year()+2)
}

func maskCardNumber(cardNumber string) string {
	if len(cardNumber) < 16 {
		return "****"
	}
	return "**** **** **** " + cardNumber[len(cardNumber)-4:]
}

func computeHMAC(data string, secret []byte) string {
	h := hmac.New(sha256.New, secret)
	h.Write([]byte(data))
	return hex.EncodeToString(h.Sum(nil))
}

func calculateAnnuityPayment(amount float64, annualRate float64, months int) float64 {
	monthlyRate := annualRate / 12 / 100
	if monthlyRate == 0 {
		return amount / float64(months)
	}
	factor := math.Pow(1+monthlyRate, float64(months))
	payment := amount * monthlyRate * factor / (factor - 1)
	return payment
}

func calculatePaymentSchedule(amount float64, annualRate float64, months int, monthlyPayment float64) []map[string]interface{} {
	schedule := []map[string]interface{}{}
	remainingDebt := amount
	monthlyRate := annualRate / 12 / 100

	for i := 1; i <= months; i++ {
		interestAmount := remainingDebt * monthlyRate
		principalAmount := monthlyPayment - interestAmount
		if principalAmount > remainingDebt {
			principalAmount = remainingDebt
		}
		remainingDebt -= principalAmount

		dueDate := time.Now().AddDate(0, i, 0)

		schedule = append(schedule, map[string]interface{}{
			"payment_number":   i,
			"due_date":         dueDate,
			"amount":           monthlyPayment,
			"principal_amount": principalAmount,
			"interest_amount":  interestAmount,
			"remaining_debt":   remainingDebt,
		})
	}

	return schedule
}
