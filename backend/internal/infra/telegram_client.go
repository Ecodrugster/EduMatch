package infra

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"time"
)

type InlineKeyboardButton struct {
	Text         string `json:"text"`
	CallbackData string `json:"callback_data,omitempty"`
	URL          string `json:"url,omitempty"`
}

type InlineKeyboardMarkup struct {
	InlineKeyboard [][]InlineKeyboardButton `json:"inline_keyboard"`
}

type TelegramUser struct {
	ID        int64  `json:"id"`
	Username  string `json:"username"`
	FirstName string `json:"first_name"`
}

type TelegramChat struct {
	ID   int64  `json:"id"`
	Type string `json:"type"`
}

type TelegramMessage struct {
	MessageID int64         `json:"message_id"`
	From      *TelegramUser `json:"from,omitempty"`
	Chat      TelegramChat  `json:"chat"`
	Text      string        `json:"text"`
}

type TelegramCallbackQuery struct {
	ID      string           `json:"id"`
	From    TelegramUser     `json:"from"`
	Message *TelegramMessage `json:"message,omitempty"`
	Data    string           `json:"data"`
}

type TelegramUpdate struct {
	UpdateID      int64                  `json:"update_id"`
	Message       *TelegramMessage       `json:"message,omitempty"`
	CallbackQuery *TelegramCallbackQuery `json:"callback_query,omitempty"`
}

// TelegramBotClient abstracts Telegram Bot API calls (SOLID dependency inversion for testability).
type TelegramBotClient interface {
	IsConfigured() bool
	SendMessage(ctx context.Context, chatID int64, text string, markup *InlineKeyboardMarkup) error
	AnswerCallbackQuery(ctx context.Context, callbackQueryID string, text string) error
	EditMessageText(ctx context.Context, chatID int64, messageID int64, text string) error
	GetUpdates(ctx context.Context, offset int64, timeoutSec int) ([]TelegramUpdate, error)
	SetWebhook(ctx context.Context, webhookURL string, secretToken string) error
	DeleteWebhook(ctx context.Context) error
}

type HTTPTelegramClient struct {
	token      string
	apiBaseURL string
	httpClient *http.Client
}

func NewHTTPTelegramClient(token string) *HTTPTelegramClient {
	return &HTTPTelegramClient{
		token:      token,
		apiBaseURL: "https://api.telegram.org",
		httpClient: &http.Client{Timeout: 35 * time.Second},
	}
}

func (c *HTTPTelegramClient) IsConfigured() bool {
	return c.token != ""
}

type tgAPIResponse struct {
	OK          bool            `json:"ok"`
	Description string          `json:"description"`
	Result      json.RawMessage `json:"result"`
}

func (c *HTTPTelegramClient) call(ctx context.Context, method string, payload any) (json.RawMessage, error) {
	if !c.IsConfigured() {
		return nil, fmt.Errorf("TELEGRAM_BOT_TOKEN не задан в .env")
	}

	bodyBytes, err := json.Marshal(payload)
	if err != nil {
		return nil, err
	}

	url := fmt.Sprintf("%s/bot%s/%s", c.apiBaseURL, c.token, method)
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, url, bytes.NewReader(bodyBytes))
	if err != nil {
		return nil, err
	}
	req.Header.Set("Content-Type", "application/json")

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return nil, fmt.Errorf("telegram network error: %w", err)
	}
	defer resp.Body.Close()

	respBytes, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, err
	}

	var parsed tgAPIResponse
	if err := json.Unmarshal(respBytes, &parsed); err != nil {
		return nil, fmt.Errorf("telegram invalid JSON response (HTTP %d): %w", resp.StatusCode, err)
	}
	if !parsed.OK {
		return nil, fmt.Errorf("telegram API error (HTTP %d): %s", resp.StatusCode, parsed.Description)
	}
	return parsed.Result, nil
}

func (c *HTTPTelegramClient) SendMessage(ctx context.Context, chatID int64, text string, markup *InlineKeyboardMarkup) error {
	payload := map[string]any{
		"chat_id":    chatID,
		"text":       text,
		"parse_mode": "HTML",
	}
	if markup != nil {
		payload["reply_markup"] = markup
	}
	_, err := c.call(ctx, "sendMessage", payload)
	return err
}

func (c *HTTPTelegramClient) AnswerCallbackQuery(ctx context.Context, callbackQueryID string, text string) error {
	if callbackQueryID == "" || !c.IsConfigured() {
		return nil
	}
	_, err := c.call(ctx, "answerCallbackQuery", map[string]any{
		"callback_query_id": callbackQueryID,
		"text":              text,
	})
	return err
}

func (c *HTTPTelegramClient) EditMessageText(ctx context.Context, chatID int64, messageID int64, text string) error {
	if chatID == 0 || messageID == 0 || !c.IsConfigured() {
		return nil
	}
	_, err := c.call(ctx, "editMessageText", map[string]any{
		"chat_id":    chatID,
		"message_id": messageID,
		"text":       text,
		"parse_mode": "HTML",
	})
	return err
}

func (c *HTTPTelegramClient) GetUpdates(ctx context.Context, offset int64, timeoutSec int) ([]TelegramUpdate, error) {
	raw, err := c.call(ctx, "getUpdates", map[string]any{
		"offset":  offset,
		"timeout": timeoutSec,
	})
	if err != nil {
		return nil, err
	}
	var updates []TelegramUpdate
	if err := json.Unmarshal(raw, &updates); err != nil {
		return nil, err
	}
	return updates, nil
}

func (c *HTTPTelegramClient) SetWebhook(ctx context.Context, webhookURL string, secretToken string) error {
	payload := map[string]any{
		"url": webhookURL,
	}
	if secretToken != "" {
		payload["secret_token"] = secretToken
	}
	_, err := c.call(ctx, "setWebhook", payload)
	return err
}

func (c *HTTPTelegramClient) DeleteWebhook(ctx context.Context) error {
	_, err := c.call(ctx, "deleteWebhook", map[string]any{})
	return err
}
