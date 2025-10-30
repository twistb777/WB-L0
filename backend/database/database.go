package database

import (
    "context"
    "encoding/json"
    "fmt"
    "log"

    "github.com/jackc/pgx/v5/pgxpool"
    "l0/backend/models"
)


type OrderRepository interface {
    SaveOrder(ctx context.Context, order models.Order) error
    LoadAllOrders(ctx context.Context) (map[string]models.Order, error)
    Close()
}


type Database struct {
    pool *pgxpool.Pool
}

func NewDatabase(ctx context.Context, connString string) (OrderRepository, error) {
    config, err := pgxpool.ParseConfig(connString)
    if err != nil {
        return nil, fmt.Errorf("parse connection string: %w", err)
    }

    pool, err := pgxpool.NewWithConfig(ctx, config)
    if err != nil {
        return nil, fmt.Errorf("create connection pool: %w", err)
    }

    if err := pool.Ping(ctx); err != nil {
        return nil, fmt.Errorf("ping database: %w", err)
    }

    log.Println("Successfully connected to database")
    return &Database{pool: pool}, nil
}


func (db *Database) SaveOrder(ctx context.Context, order models.Order) error {
    
    orderData, err := json.Marshal(order)
    if err != nil {
        return fmt.Errorf("marshal order data: %w", err)
    }

   
    const query = `
        INSERT INTO orders (order_uid, data)
        VALUES ($1, $2)
        ON CONFLICT (order_uid) DO NOTHING
    `

    commandTag, err := db.pool.Exec(ctx, query, order.OrderUID, orderData)
    if err != nil {
        return fmt.Errorf("execute insert query: %w", err)
    }

    if commandTag.RowsAffected() == 0 {
        log.Printf("Order with UID %s already exists, skipping", order.OrderUID)
    } else {
        log.Printf("Successfully saved order with UID %s", order.OrderUID)
    }

    return nil
}

func (db *Database) LoadAllOrders(ctx context.Context) (map[string]models.Order, error) {
    const query = `SELECT data FROM orders`

    rows, err := db.pool.Query(ctx, query)
    if err != nil {
        return nil, fmt.Errorf("execute select query: %w", err)
    }
    defer rows.Close()

    orders := make(map[string]models.Order)

    for rows.Next() {
        var orderData []byte
        if err := rows.Scan(&orderData); err != nil {
            log.Printf("Failed to scan row: %v", err)
            continue
        }

        var order models.Order
        if err := json.Unmarshal(orderData, &order); err != nil {
            log.Printf("Failed to unmarshal order data: %v", err)
            continue
        }

        orders[order.OrderUID] = order
    }

    if err := rows.Err(); err != nil {
        return nil, fmt.Errorf("iterate over rows: %w", err)
    }

    log.Printf("Successfully loaded %d orders from database", len(orders))
    return orders, nil
}

func (db *Database) Close() {
    if db.pool != nil {
        db.pool.Close()
        log.Println("Database connection closed")
    }
}