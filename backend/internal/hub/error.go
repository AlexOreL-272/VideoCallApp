package hub

import "errors"

var (
	ErrUnknownHubType = errors.New("unknown hub type")

	ErrRoomNotFound = errors.New("room not found")
)
