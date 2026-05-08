package main

import (
    "database/sql"
    "fmt"
    "log"
    
    _ "github.com/lib/pq"
)

func main() {
    // Пробуем подключиться с bankuser
    connStr := "host=localhost port=5432 user=bankuser password=123456 dbname=bankdb sslmode=disable"
    
    fmt.Println("🔍 Пробую подключиться с bankuser...")
    
    db, err := sql.Open("postgres", connStr)
    if err != nil {
        log.Println("Ошибка Open bankuser:", err)
    } else {
        err = db.Ping()
        if err == nil {
            fmt.Println("✅ УСПЕХ! Подключился с bankuser/123456")
            fmt.Println("🎉 PostgreSQL работает! Можешь запускать основной сервер.")
            db.Close()
            return
        } else {
            fmt.Println("❌ Ошибка подключения с bankuser/123456:", err)
        }
        db.Close()
    }
    
    // Пробуем с postgres
    fmt.Println("\n🔍 Пробую подключиться с postgres...")
    connStr2 := "host=localhost port=5432 user=postgres password=postgres dbname=postgres sslmode=disable"
    
    db2, err := sql.Open("postgres", connStr2)
    if err != nil {
        log.Fatal("Ошибка Open postgres:", err)
    }
    defer db2.Close()
    
    err = db2.Ping()
    if err != nil {
        fmt.Println("❌ Не подошло postgres/postgres:", err)
        
        // Пробуем без пароля
        fmt.Println("\n🔍 Пробую без пароля...")
        connStr3 := "host=localhost port=5432 user=postgres password= dbname=postgres sslmode=disable"
        db3, err := sql.Open("postgres", connStr3)
        if err == nil {
            err = db3.Ping()
            if err == nil {
                fmt.Println("✅ УСПЕХ! Подключился с postgres без пароля")
                fmt.Println("Используй в .env: DB_PASSWORD=")
            } else {
                fmt.Println("❌ Ошибка:", err)
            }
            db3.Close()
        }
    } else {
        fmt.Println("✅ УСПЕХ! Подключился с postgres/postgres")
        fmt.Println("Используй в .env: DB_PASSWORD=postgres")
    }
}
