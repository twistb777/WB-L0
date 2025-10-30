package main

import (
    "log"
    "os"
    "time"

    "github.com/nats-io/stan.go"
)

const (
    clusterID = "test-cluster"
    clientID  = "publisher-script"
    channel   = "orders"
    natsURL   = "nats://localhost:54321" 
)

func main() {
    
    data, err := os.ReadFile("model.json")
    if err != nil {
        log.Fatalf("Error reading model.json: %v", err)
    }

    
    sc, err := stan.Connect(clusterID, clientID, stan.NatsURL(natsURL))
    if err != nil {
        log.Fatalf("Error connecting to NATS Streaming: %v", err)
    }
    defer sc.Close()

    log.Println("Successfully connected to NATS Streaming.")

    
    log.Printf("Publishing message to channel '%s'...", channel)
    
    
    err = sc.Publish(channel, data)
    if err != nil {
        log.Fatalf("Error publishing message: %v", err)
    }

    log.Println("Message published successfully!")

    
    time.Sleep(2 * time.Second)
}