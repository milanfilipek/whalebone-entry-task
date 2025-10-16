package main

import (
    "database/sql"
    "fmt"
    "log"
    "os"

    "github.com/labstack/echo/v4"
    "github.com/labstack/echo/v4/middleware"
    _ "github.com/lib/pq"
)


func main() {
    dsn := fmt.Sprintf("host=%s port=%s user=%s password=%s dbname=%s sslmode=disable",
        getEnv("DB_HOST", "localhost"),
        getEnv("DB_PORT", "5432"),
        getEnv("DB_USER", "appuser"),
        getEnv("DB_PASS", "secret"),
        getEnv("DB_NAME", "devicedb"),
    )

    db, err := sql.Open("postgres", dsn)
    if err != nil {
        log.Fatalf("failed to open db: %v", err)
    }
    defer db.Close()

    if err := db.Ping(); err != nil {
        log.Fatalf("failed to ping db: %v", err)
    }

    store := NewStore(db)

    e := echo.New()
    e.Use(middleware.Logger())
    e.Use(middleware.Recover())

    e.POST("/devices", createDeviceHandler(store))
    e.GET("/devices", listDevicesHandler(store))
    e.GET("/devices/:id", listDeviceByIdHandler(store))

    addr := getEnv("LISTEN_ADDR", ":8080")
    log.Printf("listening on %s", addr)
    e.Logger.Fatal(e.Start(addr))
}


func getEnv(key, fallback string) string {
    if v := os.Getenv(key); v != "" {
        return v
    }

    return fallback
}