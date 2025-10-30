
package main

import (
    "context"
    "log"
    "net/http" 
    "os"
    "os/signal"
    "syscall"
    "time"

    "l0/backend/cache"
    "l0/backend/database"
    httpserver "l0/backend/http" 
    "l0/backend/nats"

    "github.com/nats-io/stan.go"
)

const (
    httpPort         = ":8080"
    natsURL          = "nats://localhost:54321"
    dbConnString     = "postgres://orderuser:mysecretpassword@127.0.0.1:5433/orderdb?sslmode=disable"
    natsClusterID    = "test-cluster"
    natsClientID     = "l0"
)

func main() {
    log.Println("Starting Order Service...")

    
    db, err := database.New(context.Background(), dbConnString)
    if err != nil {
        log.Fatalf("Failed to initialize database: %v", err)
    }
    defer db.Close()

    
    c := cache.New()

    
    log.Println("Restoring cache from database...")
    ordersFromDB, err := db.LoadAllOrders(context.Background())
    if err != nil {
        log.Fatalf("Failed to load orders from database: %v", err)
    }
    c.LoadAll(ordersFromDB)

    
    sc, err := stan.Connect(natsClusterID, natsClientID, stan.NatsURL(natsURL))
    if err != nil {
        log.Fatalf("Failed to connect to NATS Streaming: %v", err)
    }
    defer sc.Close()
    log.Println("Connected to NATS Streaming.")

    
    go nats.Subscribe(sc, db, c)

    
    server := httpserver.New(c)

    
    go func() {
        if err := server.Start(httpPort); err != nil && err != http.ErrServerClosed {
            log.Fatalf("Failed to start HTTP server: %v", err)
        }
    }()
    log.Println("Service is ready to accept requests.")

    
    quit := make(chan os.Signal, 1)
    signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
    <-quit
    log.Println("Shutting down server...")

    
    ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
    defer cancel()

    
    if err := server.Shutdown(ctx); err != nil {
        log.Printf("Server forced to shutdown: %v", err)
    }

    log.Println("Server exited.")
}