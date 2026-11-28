CREATE TABLE IF NOT EXISTS telegram_notifications (
    user_id integer PRIMARY KEY REFERENCES users(id) ON DELETE CASCADE,
    bot_id bigint NOT NULL UNIQUE,
    bot_username text NOT NULL,
    token text NOT NULL,
    chat_id bigint,
    link_code text,
    link_expires_at timestamptz,
    include_feeding boolean NOT NULL DEFAULT false,
    last_digest_date date
);
