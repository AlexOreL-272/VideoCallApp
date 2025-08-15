package hub

import (
	"sync"
)

type InMemoryHub struct {
	// TODO: rewrite to cache or something
	// maps RoomID to Room
	rooms sync.Map
}

func newInMemoryHub() *InMemoryHub {
	return &InMemoryHub{
		rooms: sync.Map{},
	}
}

func (h *InMemoryHub) JoinRoom(roomID RoomID, client *Client) error {
	room, loaded := h.rooms.LoadOrStore(roomID, &Room{
		ID: roomID,
		clients: map[*Client]struct{}{
			client: {},
		},
	})

	if !loaded {
		return ErrRoomNotFound
	}

	room.(*Room).clients[client] = struct{}{}

	return nil
}

func (h *InMemoryHub) LeaveRoom(roomID RoomID, client *Client) error {
	room, loaded := h.rooms.Load(roomID)

	if !loaded {
		return ErrRoomNotFound
	}

	delete(room.(*Room).clients, client)

	if len(room.(*Room).clients) == 0 {
		h.rooms.Delete(roomID)
	}

	return nil
}

func (h *InMemoryHub) Broadcast(roomID RoomID, sender *Client, message []byte) error {
	room, loaded := h.rooms.Load(roomID)

	if !loaded {
		return ErrRoomNotFound
	}

	room.(*Room).Broadcast(sender, message)

	return nil
}
