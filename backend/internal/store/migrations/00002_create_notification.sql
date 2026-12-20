-- +goose Up
CREATE TABLE notification (id bigint GENERATED ALWAYS AS IDENTITY PRIMARY KEY);

-- +goose Down
DROP TABLE notification;
