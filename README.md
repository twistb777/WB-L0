## Start

Убедитесь, что Docker установлен и запущен.

1.  **Запуск инфраструктуры:**

    ```bash
    docker run --name postgres-db -e POSTGRES_PASSWORD=mysecretpassword -e POSTGRES_USER=orderuser -e POSTGRES_DB=orderdb -p 5433:5432 -d postgres:14-alpine
    docker run --name nats-streaming -p 54321:4222 -d nats-streaming:0.25.3 -m 8222 --store file --dir /data/stan
    ```

2.  **Настройка базы данных:**

    ```bash
    docker exec -it postgres-db psql -U orderuser -d orderdb -c "CREATE TABLE orders (order_uid TEXT PRIMARY KEY, data JSONB NOT NULL, received_at TIMESTAMPTZ DEFAULT NOW());"
    ```

3.  **Запуск сервиса:**

    ```bash
    go run cmd/service/main.go
    ```

4.  **Публикация тестового заказа (в новом терминале):**

    ```bash
    go run cmd/publisher/main.go
    ```

5.  **Доступ к веб-интерфейсу:**
    Откройте [http://localhost:8080](http://localhost:8080) и используйте UID заказа `b563feb7b2b84b6test`.
