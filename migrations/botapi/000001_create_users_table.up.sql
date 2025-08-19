CREATE TABLE IF NOT EXISTS users (
                       id SERIAL PRIMARY KEY,
                       user_chat_id BIGINT UNIQUE NOT NULL,
                       username TEXT UNIQUE NOT NULL
);

