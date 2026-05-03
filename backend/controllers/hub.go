package controllers

type Hub struct {
	clients    map[*Client]bool
	broadcast  chan []byte
	register   chan *Client
	unregister chan *Client
}

func newHub() *Hub {
	return &Hub{
		broadcast:  make(chan []byte),
		register:   make(chan *Client),
		unregister: make(chan *Client),
		clients:    make(map[*Client]bool),
	}
}

func (h *Hub) run() {
	for {
		select {
		case client := <-h.register:
			h.clients[client] = true
		case client := <-h.unregister:
				delete(h.clients, client)
		case message := <-h.broadcast:
			for client := range h.clients{
				select {
				case client.send <-message:
				default:
					close(client.send)
					delete(h.clients, client)
				}
			}
		}
	}
}

func (h*Hub) BroadcastMessage(msg string){
	h.broadcast<- []byte(msg)
}
