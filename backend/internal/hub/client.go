package hub

import "github.com/gorilla/websocket"

type Client struct {
	conn *websocket.Conn
	send chan []byte
}

type Hub interface {
	JoinRoom(roomID RoomID, client *Client) error
	LeaveRoom(roomID RoomID, client *Client) error
	Broadcast(roomID RoomID, sender *Client, message []byte) error
}

func New(typ Type, config Config) (Hub, error) {
	switch typ {
	case InMemoryHubType:
		return newInMemoryHub(), nil
	default:
		return nil, ErrUnknownHubType
	}
}
