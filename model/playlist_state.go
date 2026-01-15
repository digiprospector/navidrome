package model

import (
	"time"
)

type PlaylistState struct {
	ID           string    `structs:"id" json:"id"`
	UserID       string    `structs:"user_id" json:"userId"`
	PlaylistID   string    `structs:"playlist_id" json:"playlistId"`
	CurrentIndex int       `structs:"current_index" json:"currentIndex"`
	Position     int       `structs:"position" json:"position"`
	PlayMode     string    `structs:"play_mode" json:"playMode"`
	CreatedAt    time.Time `structs:"created_at" json:"createdAt"`
	UpdatedAt    time.Time `structs:"updated_at" json:"updatedAt"`
}

type PlaylistStateRepository interface {
	Store(state *PlaylistState) error
	Get(userId, playlistId string) (*PlaylistState, error)
	Delete(userId, playlistId string) error
}
