CREATE TABLE IF NOT EXISTS chats(
                      id SERIAL PRIMARY KEY,
                      name TEXT NOT NULL,
                      user_id BIGINT NOT NULL,
                      FOREIGN KEY (user_id) REFERENCES users (user_chat_id)
                          ON DELETE CASCADE
)