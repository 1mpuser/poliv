ALTER TABLE telegram_notifications
    ADD COLUMN IF NOT EXISTS alerted_feedings jsonb NOT NULL DEFAULT '{}',
    ALTER COLUMN include_feeding SET DEFAULT true;
