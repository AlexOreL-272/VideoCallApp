package hub

type RoomID string

type Room struct {
	ID RoomID

	clients map[*Client]struct{}
}

func (r *Room) Broadcast(sender *Client, message []byte) {
	for client := range r.clients {
		if client == sender {
			continue
		}

		select {
		case client.send <- message:
		default:
			close(client.send)
			delete(r.clients, client)
		}
	}
}
