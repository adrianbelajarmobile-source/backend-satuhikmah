package database

import (
    "database/sql"
    "log"

    _ "github.com/lib/pq"
)

func ConnectPostgres(url string) *sql.DB {
    db, err := sql.Open("postgres", url)
    if err != nil {
        log.Fatal("Cannot connect to PostgreSQL:", err)
    }

    if err := db.Ping(); err != nil {
        log.Fatal("Cannot ping SQL:", err)
    }

    log.Println("Database connected")
    return db
}
