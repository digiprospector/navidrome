-- +goose Up
CREATE TABLE IF NOT EXISTS playlist_state (
    id              TEXT PRIMARY KEY,
    user_id         TEXT NOT NULL,
    playlist_id     TEXT NOT NULL,
    current_index   INTEGER DEFAULT 0 NOT NULL,
    position        INTEGER DEFAULT 0 NOT NULL,
    play_mode       TEXT DEFAULT 'order',
    created_at      DATETIME NOT NULL,
    updated_at      DATETIME NOT NULL,
    UNIQUE(user_id, playlist_id),
    FOREIGN KEY (user_id) REFERENCES user(id) ON DELETE CASCADE ON UPDATE CASCADE,
    FOREIGN KEY (playlist_id) REFERENCES playlist(id) ON DELETE CASCADE ON UPDATE CASCADE
);

CREATE INDEX IF NOT EXISTS playlist_state_user_id ON playlist_state(user_id);
CREATE INDEX IF NOT EXISTS playlist_state_playlist_id ON playlist_state(playlist_id);

-- +goose Down
DROP TABLE IF EXISTS playlist_state;
