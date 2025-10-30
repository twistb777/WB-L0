package http

import (
    "context"
    "encoding/json"
    "log"
    "net/http"
    "l0/backend/cache"

    "github.com/go-chi/chi/v5"
)

type Server struct {
    cache      *cache.Cache
    httpServer *http.Server
}

func New(c *cache.Cache) *Server {
    return &Server{cache: c}
}

func (s *Server) Start(addr string) error {
    log.Printf("Starting HTTP server on %s", addr)

    router := s.setupRouter()

    s.httpServer = &http.Server{
        Addr:    addr,
        Handler: router,
    }

    if err := s.httpServer.ListenAndServe(); err != nil && err != http.ErrServerClosed {
        log.Printf("HTTP server error: %v", err)
        return err
    }

    return nil
}

func (s *Server) setupRouter() http.Handler {
    r := chi.NewRouter()

    r.Get("/order/{id}", s.getOrderHandler)

    r.Handle("/*", http.FileServer(http.Dir("web/")))

    return r
}

func (s *Server) getOrderHandler(w http.ResponseWriter, r *http.Request) {
    orderUID := chi.URLParam(r, "id")
    if orderUID == "" {
        http.Error(w, "order ID is required", http.StatusBadRequest)
        return
    }

    order, found := s.cache.Get(orderUID)
    if !found {
        http.Error(w, "order not found", http.StatusNotFound)
        return
    }

    w.Header().Set("Content-Type", "application/json")
    if err := json.NewEncoder(w).Encode(order); err != nil {
        log.Printf("error encoding order to JSON: %v", err)
        http.Error(w, "backend server error", http.StatusInternalServerError)
    }
}

func (s *Server) Shutdown(ctx context.Context) error {
    log.Println("Shutting down HTTP server...")
    if s.httpServer == nil {
        return nil
    }
    return s.httpServer.Shutdown(ctx)
}