-- +goose Up
CREATE TABLE Users (
    user_uuid uuid PRIMARY KEY,
    login text not null,
    password text not null,
    email text not null,
    notification_methods JSONB not null
);
-- +goose Down
drop table Users