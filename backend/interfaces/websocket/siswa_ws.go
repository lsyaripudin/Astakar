package websocket

import (
	"asta-karya-application/domain/models"
	"encoding/json"
	"log"
	"net/http"
	"sync"

	"github.com/gorilla/websocket"
)

var clients = make(map[*websocket.Conn]bool)
var broadcast = make(chan []*models.Siswa) // Gunakan pointer agar efisien
var mu sync.Mutex                          // Untuk menghindari race condition

var upgrader = websocket.Upgrader{
	CheckOrigin: func(r *http.Request) bool {
		return true
	},
}

func SiswaWebSocket(w http.ResponseWriter, r *http.Request) {
	ws, err := upgrader.Upgrade(w, r, nil)
	if err != nil {
		log.Println("WebSocket upgrade error:", err)
		return
	}
	defer ws.Close()

	mu.Lock()
	clients[ws] = true
	mu.Unlock()

	defer func() {
		mu.Lock()
		delete(clients, ws)
		mu.Unlock()
	}()

	// Tahan koneksi tetap terbuka
	for {
		_, _, err := ws.ReadMessage()
		if err != nil {
			log.Println("WebSocket read error:", err)
			break
		}
	}
}

// Fungsi ini akan dipanggil ketika ada perubahan data siswa
func TriggerSiswaBroadcast(data []*models.Siswa) {
	broadcast <- data
}

// Worker yang mendistribusikan data ke semua client
func StartBroadcastWorker() {
	for {
		siswaList := <-broadcast
		message, err := json.Marshal(siswaList)
		if err != nil {
			log.Println("Error marshal siswa data:", err)
			continue
		}

		mu.Lock()
		for client := range clients {
			err := client.WriteMessage(websocket.TextMessage, message)
			if err != nil {
				log.Println("WebSocket write error:", err)
				client.Close()
				delete(clients, client)
			}
		}
		mu.Unlock()
	}
}
