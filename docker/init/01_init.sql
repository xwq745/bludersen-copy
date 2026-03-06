CREATE TABLE IF NOT EXISTS users (
    id BIGINT PRIMARY KEY,
    rating INTEGER NOT NULL,
    preferences JSONB,
    conversation JSONB
);
