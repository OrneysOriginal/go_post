package main

import (
    "context"
    "log"
    "net/http"
    "os"
    "path/filepath"
    "time"

    "github.com/gorilla/mux"

    "orders_ddd/internal/application/service"
    "orders_ddd/internal/infrastructure/cache"
    "orders_ddd/internal/infrastructure/kafka"
    "orders_ddd/internal/infrastructure/postgres"
    "orders_ddd/internal/interfaces/http/handler"
    "orders_ddd/pkg/database"
)

func main() {
    db := database.InitDB()
    defer db.Close()

    cache := cache.NewCache()
    repo := postgres.NewOrderRepository(db)
    orderService := service.NewOrderService(repo, cache)

    if err := orderService.RestoreCache(); err != nil {
        log.Printf("Error restoring cache: %v", err)
    }

    // Инициализируем продюсер Kafka
    kafkaBrokers := []string{"kafka:9092"} // Для Docker
    if os.Getenv("KAFKA_BROKERS") != "" {
        // Можно переопределить через переменные окружения
        kafkaBrokers = []string{os.Getenv("KAFKA_BROKERS")}
    }
    
    producer := kafka.NewProducer(kafkaBrokers)
    defer producer.Close()

    ctx := context.Background()
    go kafka.StartConsumer(ctx, orderService)

    orderHandler := handler.NewOrderHandler(orderService, producer)

    r := mux.NewRouter()
    
    // API routes
    r.HandleFunc("/order", orderHandler.GetOrderByID).Methods("GET")
    r.HandleFunc("/order", orderHandler.CreateOrder).Methods("POST")
    
    // Serve static files
    staticDir := "/app/static"
    if _, err := os.Stat(staticDir); os.IsNotExist(err) {
        log.Printf("Static directory %s does not exist, trying ./static", staticDir)
        staticDir = "./static"
    }
    
    // Serve index.html for root path
    r.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
        http.ServeFile(w, r, filepath.Join(staticDir, "index.html"))
    })
    
    // Serve other static files
    r.PathPrefix("/").Handler(http.FileServer(http.Dir(staticDir)))

    srv := &http.Server{
        Handler:      r,
        Addr:         ":8080",
        WriteTimeout: 15 * time.Second,
        ReadTimeout:  15 * time.Second,
    }

    log.Printf("Starting server on :8080")
    log.Fatal(srv.ListenAndServe())
}