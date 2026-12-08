package main

import (
    "backend/internal/database"
    "backend/internal/server"
    "context"
    "log"
    "net/http"
    "time"
)

func main() {
    ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)

    client, err := database.Connect(ctx, "mongodb://localhost:27017/")

    cancel()

    if err != nil {
        log.Fatal(err)
    }

    defer func() {
        closeCtx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
        defer cancel()

        if err := client.Disconnect(closeCtx); err != nil {
            log.Println(err)
        }
    }()

    db := client.Database("backend")

    router := server.NewRouter(db)

    log.Println("Server started on port 8080")

    if err := http.ListenAndServe(":8080", router); err != nil {
        log.Println(err)
    }
}