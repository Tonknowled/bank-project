package main

import (
	"database/sql"
	"fmt"
	"log"
	"os"
	"strings"

	_ "github.com/lib/pq"
)

func main() {
	// Читаем .env файл вручную
	envMap := make(map[string]string)

	content, err := os.ReadFile(".env")
	if err != nil {
		log.Println("⚠️ Не могу прочитать .env файл:", err)
	} else {
		lines := strings.Split(string(content), "\n")
		for _, line := range lines {
			line = strings.TrimSpace(line)
			if line == "" || strings.HasPrefix(line, "#") {
				continue
			}
			parts := strings.SplitN(line, "=", 2)
			if len(parts) == 2 {
				key := strings.TrimSpace(parts[0])
				value := strings.TrimSpace(parts[1])
				envMap[key] = value
				// Также устанавливаем переменную окружения
				os.Setenv(key, value)
			}
		}
	}

	// Получаем параметры из .env или используем значения по умолчанию
	host := getEnv(envMap, "DB_HOST", "localhost")
	port := getEnv(envMap, "DB_PORT", "5432")
	user := getEnv(envMap, "DB_USER", "bankuser")
	password := getEnv(envMap, "DB_PASSWORD", "123456")
	dbname := getEnv(envMap, "DB_NAME", "bankdb")

	connStr := fmt.Sprintf(
		"host=%s port=%s user=%s password=%s dbname=%s sslmode=disable",
		host, port, user, password, dbname,
	)

	fmt.Println("🔍 Подключаюсь к PostgreSQL...")
	fmt.Printf("   host=%s, port=%s, user=%s, dbname=%s\n", host, port, user, dbname)
	fmt.Printf("   password=%s\n", password)

	db, err := sql.Open("postgres", connStr)
	if err != nil {
		log.Fatal("❌ Ошибка Open:", err)
	}
	defer db.Close()

	err = db.Ping()
	if err != nil {
		log.Fatal("❌ Не могу подключиться:", err)
	}

	fmt.Println("\n✅ УСПЕШНО ПОДКЛЮЧЕНО К POSTGRESQL!")
	fmt.Println("🎉 Всё работает! Теперь создадим пользователя bankuser в pgAdmin.")
}

func getEnv(envMap map[string]string, key, defaultValue string) string {
	if value, ok := envMap[key]; ok && value != "" {
		return value
	}
	if value := os.Getenv(key); value != "" {
		return value
	}
	return defaultValue
}
