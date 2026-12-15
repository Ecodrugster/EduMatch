package delivery

import (
	"net/http"
	"strconv"
	"strings"

	"edumatch/config"
	"edumatch/internal/infra"
	"edumatch/internal/service"
	"github.com/gin-gonic/gin"
)

type TelegramHandler struct {
	svc *service.TelegramService
	cfg config.TelegramConfig
}

func NewTelegramHandler(svc *service.TelegramService, cfg config.TelegramConfig) *TelegramHandler {
	return &TelegramHandler{svc: svc, cfg: cfg}
}

func (h *TelegramHandler) requireUser(c *gin.Context) (int64, string, bool) {
	uid := currentUserID(c)
	if uid == 0 {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "Требуется авторизация"})
		return 0, "", false
	}
	roleVal, _ := c.Get("userRole")
	role, _ := roleVal.(string)
	if role == "" {
		role = "student"
	}
	return uid, role, true
}

// GET /api/telegram/status
func (h *TelegramHandler) GetStatus(c *gin.Context) {
	uid, _, ok := h.requireUser(c)
	if !ok {
		return
	}
	status, err := h.svc.GetStatus(c.Request.Context(), uid)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"status": status})
}

// POST /api/telegram/link
func (h *TelegramHandler) GenerateLink(c *gin.Context) {
	uid, _, ok := h.requireUser(c)
	if !ok {
		return
	}
	resp, err := h.svc.GenerateLink(c.Request.Context(), uid)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, resp)
}

// DELETE /api/telegram/unlink
func (h *TelegramHandler) Unlink(c *gin.Context) {
	uid, _, ok := h.requireUser(c)
	if !ok {
		return
	}
	if err := h.svc.Unlink(c.Request.Context(), uid); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"message": "Telegram отвязан от профиля"})
}

// PATCH /api/telegram/preferences
func (h *TelegramHandler) UpdatePreferences(c *gin.Context) {
	uid, _, ok := h.requireUser(c)
	if !ok {
		return
	}
	var in struct {
		Enabled bool `json:"enabled"`
	}
	if err := c.ShouldBindJSON(&in); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Некорректный формат настроек"})
		return
	}
	if err := h.svc.SetNotificationsEnabled(c.Request.Context(), uid, in.Enabled); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"enabled": in.Enabled})
}

// GET /api/telegram/logs
func (h *TelegramHandler) ListLogs(c *gin.Context) {
	uid, role, ok := h.requireUser(c)
	if !ok {
		return
	}
	all := strings.EqualFold(c.Query("all"), "true")
	logs, err := h.svc.ListLogs(c.Request.Context(), uid, role, all)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"logs": logs})
}

// POST /api/telegram/logs/:id/retry
func (h *TelegramHandler) RetryLog(c *gin.Context) {
	uid, role, ok := h.requireUser(c)
	if !ok {
		return
	}
	logID, err := strconv.ParseInt(c.Param("id"), 10, 64)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Некорректный ID записи"})
		return
	}
	updated, err := h.svc.RetryLogByID(c.Request.Context(), logID, uid, role)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"log": updated})
}

// POST /api/telegram/reminders/run
func (h *TelegramHandler) RunReminders(c *gin.Context) {
	_, role, ok := h.requireUser(c)
	if !ok {
		return
	}
	if role != "curator" && role != "admin" && role != "author" {
		c.JSON(http.StatusForbidden, gin.H{"error": "Запуск напоминаний доступен авторам и кураторам"})
		return
	}
	summary, err := h.svc.RunScheduledReminders(c.Request.Context())
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"summary": summary})
}

// POST /api/telegram/webhook
func (h *TelegramHandler) Webhook(c *gin.Context) {
	if h.cfg.WebhookSecret != "" {
		secret := c.GetHeader("X-Telegram-Bot-Api-Secret-Token")
		if secret != h.cfg.WebhookSecret {
			c.JSON(http.StatusUnauthorized, gin.H{"error": "invalid webhook secret"})
			return
		}
	}
	var update infra.TelegramUpdate
	if err := c.ShouldBindJSON(&update); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid telegram update"})
		return
	}
	reply, err := h.svc.HandleUpdate(c.Request.Context(), update)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"ok": true, "reply": reply})
}

// POST /api/telegram/simulate allows authenticated testing of bot commands & inline buttons in local/demo environments.
func (h *TelegramHandler) SimulateUpdate(c *gin.Context) {
	uid, _, ok := h.requireUser(c)
	if !ok {
		return
	}
	var in struct {
		Command      string `json:"command"`
		CallbackData string `json:"callback_data"`
		ChatID       int64  `json:"chat_id"`
		Username     string `json:"username"`
	}
	if err := c.ShouldBindJSON(&in); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Некорректный запрос симуляции"})
		return
	}

	chatID := in.ChatID
	if chatID == 0 {
		// Derive deterministic chat ID from linked status or user ID
		if st, err := h.svc.GetStatus(c.Request.Context(), uid); err == nil && st.TelegramChatID != nil && *st.TelegramChatID != 0 {
			chatID = *st.TelegramChatID
		} else {
			chatID = 900000 + uid
		}
	}
	tgUser := in.Username
	if tgUser == "" {
		tgUser = "student_tg_" + strconv.FormatInt(uid, 10)
	}

	var update infra.TelegramUpdate
	if in.CallbackData != "" {
		update.CallbackQuery = &infra.TelegramCallbackQuery{
			ID:   "sim-cb",
			From: infra.TelegramUser{ID: chatID, Username: tgUser},
			Message: &infra.TelegramMessage{
				MessageID: 1,
				Chat:      infra.TelegramChat{ID: chatID, Type: "private"},
			},
			Data: in.CallbackData,
		}
	} else {
		update.Message = &infra.TelegramMessage{
			MessageID: 1,
			From:      &infra.TelegramUser{ID: chatID, Username: tgUser},
			Chat:      infra.TelegramChat{ID: chatID, Type: "private"},
			Text:      in.Command,
		}
	}

	reply, err := h.svc.HandleUpdate(c.Request.Context(), update)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"reply": reply, "chat_id": chatID})
}
