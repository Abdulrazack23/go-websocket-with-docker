package main

import (
	"database/sql"
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"sync"
	"time"

	_ "github.com/go-sql-driver/mysql"
	"github.com/gorilla/websocket"
)

var (
	upgrader    = websocket.Upgrader{}
	db          *sql.DB
	clients     = make(map[*websocket.Conn]bool)
	mutex       sync.Mutex
	messageChan = make(chan string, 100) // buffered channel for messages
)

type Message struct {
	ID        int       `json:"id"`
	Content   string    `json:"message"`
	CreatedAt time.Time `json:"created_at"`
}

func main() {
	var err error

	// Connect to MySQL (XAMPP)
	db, err = sql.Open("mysql", "root:@tcp(127.0.0.1:3306)/go_test")
	if err != nil {
		log.Fatal("Database connection error: ", err)
	}

	err = db.Ping()
	if err != nil {
		log.Fatal("Database ping error: ", err)
	}
	defer db.Close()

	// Start DB writer goroutine
	go startMessageWriter()

	// Define routes
	http.HandleFunc("/ws", handleConnections)
	http.HandleFunc("/messages", getMessages)

	fmt.Println("🚀 Server running on :8080")
	log.Fatal(http.ListenAndServe(":8080", nil))
}

// ------------------- HANDLERS -------------------

func handleConnections(w http.ResponseWriter, r *http.Request) {
	upgrader.CheckOrigin = func(r *http.Request) bool { return true }

	ws, err := upgrader.Upgrade(w, r, nil)
	if err != nil {
		log.Println("WebSocket upgrade error:", err)
		return
	}
	defer ws.Close()

	// Add client
	mutex.Lock()
	clients[ws] = true
	mutex.Unlock()

	for {
		var msg string
		err := ws.ReadJSON(&msg)
		if err != nil {
			log.Println("Read error:", err)
			mutex.Lock()
			delete(clients, ws)
			mutex.Unlock()
			break
		}

		log.Println("Received:", msg)

		// Send message to channel
		messageChan <- msg

		// Broadcast message to all clients
		broadcastMessage(msg)
	}
}

func startMessageWriter() {
	for msg := range messageChan {
		saveMessage(msg)
	}
}

func saveMessage(message string) {
	_, err := db.Exec("INSERT INTO chat (message, created_at) VALUES (?, ?)", message, time.Now())
	if err != nil {
		log.Println("Insert error:", err)
	}
}

func getMessages(w http.ResponseWriter, r *http.Request) {
	rows, err := db.Query("SELECT id, message, created_at FROM chat ORDER BY created_at DESC")
	if err != nil {
		log.Println("Query error:", err)
		http.Error(w, "Database error", http.StatusInternalServerError)
		return
	}
	defer rows.Close()

	var messages []Message
	for rows.Next() {
		var m Message
		if err := rows.Scan(&m.ID, &m.Content, &m.CreatedAt); err != nil {
			log.Println("Scan error:", err)
			continue
		}
		messages = append(messages, m)
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(messages)
}

func broadcastMessage(msg string) {
	mutex.Lock()
	defer mutex.Unlock()

	for client := range clients {
		err := client.WriteJSON(msg)
		if err != nil {
			log.Println("Broadcast error:", err)
			client.Close()
			delete(clients, client)
		}
	}
}
