package persistence

import (
	"context"
	"database/sql"
	"errors"
	"time"

	. "github.com/Masterminds/squirrel"
	"github.com/navidrome/navidrome/model"
	"github.com/pocketbase/dbx"
)

type playlistStateRepository struct {
	sqlRepository
}

func NewPlaylistStateRepository(ctx context.Context, db dbx.Builder) model.PlaylistStateRepository {
	r := &playlistStateRepository{}
	r.ctx = ctx
	r.db = db
	r.tableName = "playlist_state"
	return r
}

func (r *playlistStateRepository) Store(state *model.PlaylistState) error {
	// Try to get existing state
	existing, err := r.Get(state.UserID, state.PlaylistID)
	if err != nil && !errors.Is(err, model.ErrNotFound) {
		return err
	}

	now := time.Now()

	// If exists, update it
	if !errors.Is(err, model.ErrNotFound) {
		state.ID = existing.ID
		state.CreatedAt = existing.CreatedAt
		state.UpdatedAt = now

		upd := Update(r.tableName).
			Set("current_index", state.CurrentIndex).
			Set("position", state.Position).
			Set("play_mode", state.PlayMode).
			Set("updated_at", state.UpdatedAt).
			Where(Eq{"id": state.ID})

		_, err = r.executeSQL(upd)
		return err
	}

	// Otherwise, insert new state
	if state.ID == "" {
		state.ID = model.NewID()
	}
	state.CreatedAt = now
	state.UpdatedAt = now

	ins := Insert(r.tableName).SetMap(map[string]interface{}{
		"id":            state.ID,
		"user_id":       state.UserID,
		"playlist_id":   state.PlaylistID,
		"current_index": state.CurrentIndex,
		"position":      state.Position,
		"play_mode":     state.PlayMode,
		"created_at":    state.CreatedAt,
		"updated_at":    state.UpdatedAt,
	})

	_, err = r.executeSQL(ins)
	return err
}

func (r *playlistStateRepository) Get(userId, playlistId string) (*model.PlaylistState, error) {
	sel := Select("*").From(r.tableName).Where(And{
		Eq{"user_id": userId},
		Eq{"playlist_id": playlistId},
	})

	var state model.PlaylistState
	err := r.queryOne(sel, &state)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, model.ErrNotFound
	}
	return &state, err
}

func (r *playlistStateRepository) Delete(userId, playlistId string) error {
	del := Delete(r.tableName).Where(And{
		Eq{"user_id": userId},
		Eq{"playlist_id": playlistId},
	})
	_, err := r.executeSQL(del)
	return err
}
