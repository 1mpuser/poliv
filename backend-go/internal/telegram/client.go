package telegram

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"regexp"
	"time"
)

var (
	tokenFormat     = regexp.MustCompile(`^[0-9]{1,20}:[A-Za-z0-9_-]{20,100}$`)
	usernameFormat  = regexp.MustCompile(`^[A-Za-z0-9_]{1,64}$`)
	errInvalidToken = errors.New("Telegram не принял токен. Проверьте токен в BotFather.")
)

type Client struct {
	baseURL string
	http    *http.Client
}

func newClient() *Client {
	return &Client{
		baseURL: "https://api.telegram.org",
		http: &http.Client{
			Timeout:       8 * time.Second,
			CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse },
		},
	}
}

type bot struct {
	ID       int64
	Username string
}

type update struct {
	Message *struct {
		Text string
		Chat struct {
			ID   int64
			Type string
		}
	}
}

func (c *Client) call(ctx context.Context, token, method string, payload any, result any) error {
	body, err := json.Marshal(payload)
	if err != nil {
		return err
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, c.baseURL+"/bot"+token+"/"+method, bytes.NewReader(body))
	if err != nil {
		return errors.New("Не удалось подготовить запрос к Telegram.")
	}
	req.Header.Set("Content-Type", "application/json")
	res, err := c.http.Do(req)
	if err != nil {
		// Ошибка net/http содержит URL с токеном.
		return errors.New("Telegram недоступен. Попробуйте ещё раз.")
	}
	defer res.Body.Close()
	switch res.StatusCode {
	case http.StatusUnauthorized, http.StatusNotFound:
		return errInvalidToken
	case http.StatusConflict:
		return errors.New("Бот уже принимает сообщения в другой интеграции. Используйте отдельного бота.")
	case http.StatusForbidden:
		return errors.New("Бот не может отправить сообщение. Проверьте, что он не заблокирован в Telegram.")
	}
	var response struct {
		OK     bool
		Result json.RawMessage
	}
	if err := json.NewDecoder(http.MaxBytesReader(nil, res.Body, 2<<20)).Decode(&response); err != nil || !response.OK || res.StatusCode != http.StatusOK {
		return errors.New("Telegram не выполнил запрос. Попробуйте ещё раз.")
	}
	if result != nil {
		if err := json.Unmarshal(response.Result, result); err != nil {
			return errors.New("Telegram вернул неожиданный ответ.")
		}
	}
	return nil
}

func (c *Client) identify(ctx context.Context, token string) (bot, error) {
	var b bot
	if !tokenFormat.MatchString(token) {
		return b, errInvalidToken
	}
	err := c.call(ctx, token, "getMe", struct{}{}, &b)
	if err == nil && (b.ID <= 0 || !usernameFormat.MatchString(b.Username)) {
		err = errInvalidToken
	}
	return b, err
}

func (c *Client) findChat(ctx context.Context, token, username, code string) (int64, error) {
	var updates []update
	// Без offset Telegram сохраняет команду до следующего подтверждения. При полной
	// очереди берём последние сообщения, включая только что отправленную команду.
	err := c.call(ctx, token, "getUpdates", map[string]any{
		"offset": -100, "allowed_updates": []string{"message"},
	}, &updates)
	if err != nil {
		return 0, err
	}
	for _, u := range updates {
		if u.Message == nil || u.Message.Chat.Type != "private" || u.Message.Chat.ID <= 0 {
			continue
		}
		text := u.Message.Text
		if text == "/start "+code || text == "/start@"+username+" "+code {
			return u.Message.Chat.ID, nil
		}
	}
	return 0, nil
}

func (c *Client) send(ctx context.Context, token string, chat int64, message string) error {
	return c.call(ctx, token, "sendMessage", map[string]any{"chat_id": chat, "text": message}, nil)
}
