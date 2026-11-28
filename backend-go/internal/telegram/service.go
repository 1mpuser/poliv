package telegram

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"errors"
	"fmt"
	"log"
	"strings"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"

	"poliv/internal/plants"
	"poliv/internal/secretbox"
)

type Settings struct {
	BotUsername    string `json:"bot_username,omitempty"`
	Link           string `json:"link,omitempty"`
	Connected      bool   `json:"connected"`
	IncludeFeeding bool   `json:"include_feeding"`
}

type Service struct {
	pool   *pgxpool.Pool
	plants *plants.Service
	secret string
	client *Client
}

func New(pool *pgxpool.Pool, plants *plants.Service, secret string) *Service {
	return &Service{pool: pool, plants: plants, secret: secret, client: newClient()}
}

var (
	ErrStorage      = errors.New("Не удалось сохранить или прочитать настройки Telegram.")
	ErrExpired      = errors.New("Ссылка истекла. Введите токен ещё раз.")
	ErrNotConnected = errors.New("Сначала подключите личный чат с ботом.")
)

func (s *Service) Settings(ctx context.Context, userID int) (Settings, error) {
	var out Settings
	var code *string
	err := s.pool.QueryRow(ctx, `SELECT bot_username, chat_id IS NOT NULL, include_feeding,
		CASE WHEN link_expires_at > now() THEN link_code END
		FROM telegram_notifications WHERE user_id=$1`, userID).
		Scan(&out.BotUsername, &out.Connected, &out.IncludeFeeding, &code)
	if errors.Is(err, pgx.ErrNoRows) {
		return out, nil
	}
	if err != nil {
		return Settings{}, ErrStorage
	}
	if code != nil {
		out.Link = "https://t.me/" + out.BotUsername + "?start=" + *code
	}
	return out, nil
}

func (s *Service) Configure(ctx context.Context, userID int, token string) (Settings, error) {
	token = strings.TrimSpace(token)
	bot, err := s.client.identify(ctx, token)
	if err != nil {
		return Settings{}, err
	}
	encrypted, err := secretbox.Encrypt(token, s.secret)
	if err != nil {
		return Settings{}, ErrStorage
	}
	var nonce [24]byte
	if _, err := rand.Read(nonce[:]); err != nil {
		return Settings{}, ErrStorage
	}
	code := hex.EncodeToString(nonce[:])
	_, err = s.pool.Exec(ctx, `INSERT INTO telegram_notifications
		(user_id, bot_id, bot_username, token, link_code, link_expires_at)
		VALUES ($1,$2,$3,$4,$5,now()+interval '15 minutes')
		ON CONFLICT (user_id) DO UPDATE SET bot_id=EXCLUDED.bot_id, bot_username=EXCLUDED.bot_username,
		token=EXCLUDED.token, link_code=EXCLUDED.link_code, link_expires_at=EXCLUDED.link_expires_at,
		chat_id=NULL`, userID, bot.ID, bot.Username, encrypted, code)
	var pgErr *pgconn.PgError
	if errors.As(err, &pgErr) && pgErr.Code == "23505" {
		return Settings{}, errors.New("Этот бот уже подключён к другой учётной записи.")
	}
	if err != nil {
		return Settings{}, ErrStorage
	}
	return s.Settings(ctx, userID)
}

func (s *Service) Connect(ctx context.Context, userID int) (Settings, error) {
	var encrypted, username, code string
	err := s.pool.QueryRow(ctx, `SELECT token, bot_username, link_code FROM telegram_notifications
		WHERE user_id=$1 AND chat_id IS NULL AND link_expires_at > now()`, userID).Scan(&encrypted, &username, &code)
	if errors.Is(err, pgx.ErrNoRows) {
		state, err := s.Settings(ctx, userID)
		if err != nil || state.Connected {
			return state, err
		}
		return Settings{}, ErrExpired
	}
	if err != nil {
		return Settings{}, ErrStorage
	}
	token, err := secretbox.Decrypt(encrypted, s.secret)
	if err != nil {
		return Settings{}, ErrStorage
	}
	chat, err := s.client.findChat(ctx, token, username, code)
	if err != nil {
		return Settings{}, err
	}
	if chat == 0 {
		return Settings{}, errors.New("Откройте бота по ссылке, нажмите «Старт» и проверьте подключение снова.")
	}
	tag, err := s.pool.Exec(ctx, `UPDATE telegram_notifications SET chat_id=$1, link_code=NULL, link_expires_at=NULL
		WHERE user_id=$2 AND link_code=$3 AND link_expires_at > now()`, chat, userID, code)
	if err != nil {
		return Settings{}, ErrStorage
	}
	state, err := s.Settings(ctx, userID)
	if err == nil && tag.RowsAffected() == 0 && !state.Connected {
		err = ErrExpired
	}
	return state, err
}

func (s *Service) SetFeeding(ctx context.Context, userID int, enabled bool) error {
	tag, err := s.pool.Exec(ctx, `UPDATE telegram_notifications SET include_feeding=$1
		WHERE user_id=$2 AND chat_id IS NOT NULL`, enabled, userID)
	if err != nil {
		return ErrStorage
	}
	if tag.RowsAffected() == 0 {
		return ErrNotConnected
	}
	return nil
}

func (s *Service) Disconnect(ctx context.Context, userID int) error {
	if _, err := s.pool.Exec(ctx, `DELETE FROM telegram_notifications WHERE user_id=$1`, userID); err != nil {
		return ErrStorage
	}
	return nil
}

func (s *Service) Test(ctx context.Context, userID int) error {
	var encrypted string
	var chat int64
	err := s.pool.QueryRow(ctx, `SELECT token, chat_id FROM telegram_notifications
		WHERE user_id=$1 AND chat_id IS NOT NULL`, userID).Scan(&encrypted, &chat)
	if errors.Is(err, pgx.ErrNoRows) {
		return ErrNotConnected
	}
	if err != nil {
		return ErrStorage
	}
	token, err := secretbox.Decrypt(encrypted, s.secret)
	if err != nil {
		return ErrStorage
	}
	return s.client.send(ctx, token, chat, "🪴 Поливалочка подключена. В 12:00 МСК напомню, если пора проверить грунт.")
}

func (s *Service) Run(ctx context.Context) {
	ticker := time.NewTicker(30 * time.Second)
	defer ticker.Stop()
	for {
		if err := s.Tick(ctx, time.Now()); err != nil && ctx.Err() == nil {
			log.Printf("telegram: %v", err)
		}
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
		}
	}
}

func (s *Service) Tick(ctx context.Context, now time.Time) error {
	day := deliveryDay(now)
	if day == "" {
		return nil
	}
	rows, err := s.pool.Query(ctx, `SELECT t.user_id FROM telegram_notifications t JOIN users u ON u.id=t.user_id
		WHERE u.blocked_at IS NULL AND t.chat_id IS NOT NULL AND (t.last_digest_date IS NULL OR t.last_digest_date < $1::text::date)`, day)
	if err != nil {
		return ErrStorage
	}
	ids, err := pgx.CollectRows(rows, pgx.RowTo[int])
	if err != nil {
		return ErrStorage
	}
	for _, id := range ids {
		if err := s.deliver(ctx, id, day, now); err != nil && ctx.Err() == nil {
			log.Printf("telegram: учётка %d: %v", id, err)
		}
	}
	return nil
}

func (s *Service) deliver(ctx context.Context, userID int, day string, now time.Time) error {
	summaries, err := s.plants.SummariesForUser(ctx, userID, now)
	if err != nil {
		return errors.New("Не удалось собрать сводку растений.")
	}
	tx, err := s.pool.Begin(ctx)
	if err != nil {
		return ErrStorage
	}
	defer tx.Rollback(ctx)
	var encrypted string
	var chat int64
	var includeFeeding bool
	var alerted map[string]string
	err = tx.QueryRow(ctx, `SELECT t.token, t.chat_id, t.include_feeding, t.alerted_feedings
		FROM telegram_notifications t JOIN users u ON u.id=t.user_id
		WHERE t.user_id=$1 AND u.blocked_at IS NULL AND t.chat_id IS NOT NULL
		AND (t.last_digest_date IS NULL OR t.last_digest_date < $2::text::date)
		FOR UPDATE OF t SKIP LOCKED`, userID, day).Scan(&encrypted, &chat, &includeFeeding, &alerted)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil
	}
	if err != nil {
		return ErrStorage
	}
	if message := digest(summaries, includeFeeding, now, alerted); message != "" {
		token, err := secretbox.Decrypt(encrypted, s.secret)
		if err != nil {
			return ErrStorage
		}
		if err := s.client.send(ctx, token, chat, message); err != nil {
			return err
		}
	}
	// Отмечаем и дни без напоминаний. Если Telegram уже принял сообщение,
	// сохраняем дату даже при остановке сервера.
	saveCtx, cancel := context.WithTimeout(context.WithoutCancel(ctx), 5*time.Second)
	defer cancel()
	if _, err := tx.Exec(saveCtx, `UPDATE telegram_notifications SET last_digest_date=$1::text::date, alerted_feedings=$2::jsonb WHERE user_id=$3`, day, alerted, userID); err != nil {
		return ErrStorage
	}
	if err := tx.Commit(saveCtx); err != nil {
		return fmt.Errorf("не удалось записать дату отправки: %w", ErrStorage)
	}
	return nil
}
