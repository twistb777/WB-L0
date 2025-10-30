package cache

import (
    "context"
    "log"
    "sync"
    "time"

    "l0/backend/models"
)

type Cache[K comparable, V any] interface {
    Set(ctx context.Context, key K, value V)
    Get(ctx context.Context, key K) (V, bool)
    LoadAll(ctx context.Context, items map[K]V)
    Delete(ctx context.Context, key K) bool
    Size(ctx context.Context) int
    Clear(ctx context.Context)
}

type InMemoryCache[K comparable, V any] struct {
    mu       sync.RWMutex
    items    map[K]V
    logger   Logger
    metrics  Metrics
    notifier Notifier[K]
}

type Logger interface {
    Printf(format string, v ...any)
}

type Metrics interface {
    IncrementCacheSets()
    IncrementCacheGets()
    IncrementCacheHits()
    IncrementCacheMisses()
}

type Notifier[K comparable] interface {
    NotifySet(key K)
    NotifyGet(key K, found bool)
    NotifyDelete(key K)
}

type Options[K comparable, V any] struct {
    Logger   Logger
    Metrics  Metrics
    Notifier Notifier[K]
    Capacity int
}

func New[K comparable, V any](opts Options[K, V]) Cache[K, V] {
    if opts.Logger == nil {
        opts.Logger = &defaultLogger{}
    }
    if opts.Capacity <= 0 {
        opts.Capacity = 100
    }

    return &InMemoryCache[K, V]{
        items:    make(map[K]V, opts.Capacity),
        logger:   opts.Logger,
        metrics:  opts.Metrics,
        notifier: opts.Notifier,
    }
}

func NewOrderCache(opts Options[string, models.Order]) Cache[string, models.Order] {
    return New(opts)
}

func (c *InMemoryCache[K, V]) Set(ctx context.Context, key K, value V) {
    c.mu.Lock()
    defer c.mu.Unlock()

    c.items[key] = value
    c.logger.Printf("Item %v added to cache", key)

    if c.metrics != nil {
        c.metrics.IncrementCacheSets()
    }
    if c.notifier != nil {
        c.notifier.NotifySet(key)
    }
}

func (c *InMemoryCache[K, V]) Get(ctx context.Context, key K) (V, bool) {
    c.mu.RLock()
    defer c.mu.RUnlock()

    value, found := c.items[key]
    if c.metrics != nil {
        c.metrics.IncrementCacheGets()
        if found {
            c.metrics.IncrementCacheHits()
        } else {
            c.metrics.IncrementCacheMisses()
        }
    }
    if c.notifier != nil {
        c.notifier.NotifyGet(key, found)
    }

    return value, found
}

func (c *InMemoryCache[K, V]) LoadAll(ctx context.Context, items map[K]V) {
    c.mu.Lock()
    defer c.mu.Unlock()

    c.items = items
    c.logger.Printf("Cache loaded with %d items", len(c.items))
}

func (c *InMemoryCache[K, V]) Delete(ctx context.Context, key K) bool {
    c.mu.Lock()
    defer c.mu.Unlock()

    if _, exists := c.items[key]; exists {
        delete(c.items, key)
        c.logger.Printf("Item %v deleted from cache", key)
        if c.notifier != nil {
            c.notifier.NotifyDelete(key)
        }
        return true
    }
    return false
}

func (c *InMemoryCache[K, V]) Size(ctx context.Context) int {
    c.mu.RLock()
    defer c.mu.RUnlock()
    return len(c.items)
}

func (c *InMemoryCache[K, V]) Clear(ctx context.Context) {
    c.mu.Lock()
    defer c.mu.Unlock()

    c.items = make(map[K]V)
    c.logger.Printf("Cache cleared")
}

type defaultLogger struct{}

func (l *defaultLogger) Printf(format string, v ...any) {
    log.Printf(format, v...)
}

type OrderCacheType = Cache[string, models.Order]

func NewSimpleOrderCache() OrderCacheType {
    return New(Options[string, models.Order]{})
}