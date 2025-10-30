
package nats

import (
    "context" 
    "encoding/json"
    "fmt"
    "log"
    "l0/backend/database"
    "l0/backend/models"
    "l0/backend/cache"

    "github.com/nats-io/stan.go"
)

const (
    clusterID = "test-cluster"
    clientID  = "l0"
    channel   = "orders"
)


func Subscribe(sc stan.Conn, db *database.Database, c *cache.Cache) {
    log.Printf("Subscribing to NATS channel: %s", channel)

    sub, err := sc.Subscribe(channel, func(msg *stan.Msg) {
        if err := processMessage(msg, db, c); err != nil {
            log.Printf("Error processing message: %v. Sequence: %d", err, msg.Sequence)
            return
        }

        msg.Ack()
        log.Printf("Message processed and acknowledged. Sequence: %d", msg.Sequence)

    }, stan.SetManualAckMode(), stan.DeliverAllAvailable())

    if err != nil {
        log.Fatalf("Failed to subscribe to channel: %v", err)
    }

    log.Println("Successfully subscribed to NATS channel.")
    _ = sub
}


func processMessage(msg *stan.Msg, db *database.Database, c *cache.Cache) error {
    var order models.Order

    
    if err := json.Unmarshal(msg.Data, &order); err != nil {
        return err
    }
    if order.OrderUID == "" {
        return ErrInvalidOrderUID
    }

    
    if err := db.SaveOrder(context.Background(), order); err != nil {
        return err
    }

    
    c.Set(order)

    return nil
}


var (
    ErrInvalidOrderUID = fmt.Errorf("order_uid is empty")
)