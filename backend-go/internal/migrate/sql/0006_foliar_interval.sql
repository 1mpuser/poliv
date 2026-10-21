-- Листовая подкормка — отдельный уход со своим интервалом: не сбрасывает корневую подкормку
-- и не двигает очередь удобрений. NULL (по умолчанию) — листовая не отслеживается.
ALTER TABLE plants ADD COLUMN foliar_interval_days integer;
ALTER TABLE plants ADD CONSTRAINT foliar_interval_positive
    CHECK (foliar_interval_days IS NULL OR foliar_interval_days > 0);
