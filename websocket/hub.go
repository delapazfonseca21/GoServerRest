package websocket

import (
	"encoding/json"
	"log"
	"net/http"
	"sync"

	"github.com/gorilla/websocket"
)

var upgrader = websocket.Upgrader{
	CheckOrigin: func(r *http.Request) bool { return true },
}

type Hub struct {
	clientes   []*Client
	register   chan *Client
	unregister chan *Client
	mutex      *sync.Mutex
}

func NewHub() *Hub {
	return &Hub{
		clientes:   make([]*Client, 0),
		register:   make(chan *Client),
		unregister: make(chan *Client),
		mutex:      &sync.Mutex{},
	}
}

func (hub *Hub) HandleWebSocket(w http.ResponseWriter, r *http.Request) {
	socket, err := upgrader.Upgrade(w, r, nil)
	if err != nil {
		log.Println(err)
		http.Error(w, "No se ha podido abrir la conexión con el websocket", http.StatusBadRequest)
	}
	client := NewClient(hub, socket)
	hub.register <- client
	go client.Write()
}

func (hub *Hub) Run() {
	for {
		select {
		case client := <-hub.register:
			hub.onConnect(client)
		case client := <-hub.unregister:
			hub.onDisconnect(client)
		}
	}
}

func (hub *Hub) onConnect(client *Client) {
	log.Println("Un cliente se ha conectado", client.socket.RemoteAddr())
	hub.mutex.Lock()
	defer hub.mutex.Unlock()
	client.Id = client.socket.RemoteAddr().String()
	hub.clientes = append(hub.clientes, client)
}
func (hub *Hub) onDisconnect(client *Client) {
	log.Println("Un cliente se ha desconectado", client.socket.RemoteAddr())
	hub.mutex.Lock()
	defer hub.mutex.Unlock()

	i := -1
	for j, c := range hub.clientes {
		for c.Id == client.Id {
			i = j
		}
	}
	copy(hub.clientes[i:], hub.clientes[i+1:])
	hub.clientes[len(hub.clientes)-1] = nil
	hub.clientes = hub.clientes[:len(hub.clientes)-1]

}

func (hub *Hub) Broadcast(message interface{}, ignore *Client) {
	data, _ := json.Marshal(message)
	for _, client := range hub.clientes {
		if client != ignore {
			client.outbound <- data
		}
	}
}
