package main

import (
    "encoding/json"
    "log"
    "net/http"
    "os"
    "sync"
    "time"
)

type Item struct {
    ID        int       `json:"id"`
    Message   string    `json:"message"`
    CreatedAt time.Time `json:"created_at"`
}

var (
    items  []Item
    nextID int
    mu     sync.Mutex
)

func main() {
    http.HandleFunc("/api/items", func(w http.ResponseWriter, r *http.Request) {
        w.Header().Set("Content-Type", "application/json")
        w.Header().Set("Access-Control-Allow-Origin", "*")

        switch r.Method {
        case "GET":
            mu.Lock()
            json.NewEncoder(w).Encode(items)
            mu.Unlock()
        case "POST":
            var input struct{ Message string }
            if err := json.NewDecoder(r.Body).Decode(&input); err != nil {
                http.Error(w, `{"error":"Invalid JSON"}`, 400)
                return
            }
            mu.Lock()
            nextID++
            item := Item{ID: nextID, Message: input.Message, CreatedAt: time.Now()}
            items = append(items, item)
            mu.Unlock()
            w.WriteHeader(201)
            json.NewEncoder(w).Encode(item)
        }
    })

    port := os.Getenv("PORT")
    if port == "" { port = "8080" }
    log.Printf("JSON API on :%s", port)
    log.Fatal(http.ListenAndServe(":"+port, nil))
}