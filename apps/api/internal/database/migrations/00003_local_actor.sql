-- +goose Up
ALTER TABLE users ADD COLUMN local_actor INTEGER NOT NULL DEFAULT 0 CHECK (local_actor IN (0, 1));
CREATE UNIQUE INDEX users_one_local_actor ON users (local_actor) WHERE local_actor = 1;

-- +goose Down
DROP INDEX users_one_local_actor;
ALTER TABLE users DROP COLUMN local_actor;
