-- +goose Up
ALTER TABLE bookings
    ADD COLUMN comment text;

-- +goose Down
ALTER TABLE bookings
    DROP COLUMN comment;
