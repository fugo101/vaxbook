-- +goose Up
-- modify "sessions" table
ALTER TABLE "sessions" ALTER COLUMN "id" TYPE character varying(64);

-- +goose Down
-- reverse: modify "sessions" table
ALTER TABLE "sessions" ALTER COLUMN "id" TYPE character varying;
