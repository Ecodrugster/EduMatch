package service

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"log"
	"strconv"
	"strings"
	"time"

	"edumatch/config"
	"edumatch/internal/domain"
	"edumatch/internal/infra"
	"edumatch/internal/repository"
)

// TelegramInviteActions defines invite operations triggered from Telegram inline buttons (SOLID ISP).
type TelegramInviteActions interface {
	AcceptInvite(ctx context.Context, inviteID int64) error
	RejectInvite(ctx context.Context, inviteID int64) error
	GetInviteByID(ctx context.Context, inviteID int64) (*domain.Invite, error)
}

// ProjectOwnerLookup fetches the owner ID of a project to notify authors about invite responses.
type ProjectOwnerLookup interface {
	GetProjectOwnerID(ctx context.Context, projectID int64) (int64, error)
}

type TelegramService struct {
	repo          repository.TelegramRepo
	ownerLookup   ProjectOwnerLookup
	inviteActions TelegramInviteActions
	notifRepo     repository.NotificationRepo
	client        infra.TelegramBotClient
	cfg           config.TelegramConfig
	appPublicURL  string
	nowFunc       func() time.Time
}

func NewTelegramService(
	repo repository.TelegramRepo,
	ownerLookup ProjectOwnerLookup,
	inviteActions TelegramInviteActions,
	notifRepo repository.NotificationRepo,
	client infra.TelegramBotClient,
	cfg config.TelegramConfig,
	appPublicURL string,
) *TelegramService {
	if cfg.LinkTTLMinutes <= 0 {
		cfg.LinkTTLMinutes = 15
	}
	if cfg.MaxRetryAttempts <= 0 {
		cfg.MaxRetryAttempts = 3
	}
	if cfg.RetryBaseDelaySeconds <= 0 {
		cfg.RetryBaseDelaySeconds = 30
	}
	if cfg.DeadlineReminderHours <= 0 {
		cfg.DeadlineReminderHours = 48
	}
	if cfg.InviteReminderHours <= 0 {
		cfg.InviteReminderHours = 24
	}
	if cfg.BotUsername == "" {
		cfg.BotUsername = "EduMatchNotifyBot"
	}
	return &TelegramService{
		repo:          repo,
		ownerLookup:   ownerLookup,
		inviteActions: inviteActions,
		notifRepo:     notifRepo,
		client:        client,
		cfg:           cfg,
		appPublicURL:  strings.TrimRight(appPublicURL, "/"),
		nowFunc:       func() time.Time { return time.Now().UTC() },
	}
}

func (s *TelegramService) SetNowFunc(fn func() time.Time) {
	s.nowFunc = fn
}

func generateRandomToken() (string, error) {
	b := make([]byte, 16)
	if _, err := rand.Read(b); err != nil {
		return "", err
	}
	return hex.EncodeToString(b), nil
}

// GenerateLink creates a one-time deep link for binding a Telegram account to a user profile.
func (s *TelegramService) GenerateLink(ctx context.Context, userID int64) (*domain.TelegramLinkResponse, error) {
	token, err := generateRandomToken()
	if err != nil {
		return nil, err
	}
	expiresAt := s.nowFunc().Add(time.Duration(s.cfg.LinkTTLMinutes) * time.Minute)
	if err := s.repo.CreateLinkToken(ctx, userID, token, expiresAt); err != nil {
		return nil, err
	}
	deepLink := fmt.Sprintf("https://t.me/%s?start=%s", s.cfg.BotUsername, token)
	return &domain.TelegramLinkResponse{
		Token:       token,
		DeepLink:    deepLink,
		BotUsername: s.cfg.BotUsername,
		ExpiresAt:   expiresAt,
	}, nil
}

// CompleteLink consumes a one-time link token and binds chatID to the owning EduMatch account.
func (s *TelegramService) CompleteLink(ctx context.Context, token string, chatID int64, tgUsername string) (*domain.User, error) {
	token = strings.TrimSpace(token)
	if token == "" {
		return nil, errors.New("токен привязки не указан")
	}
	userID, err := s.repo.ConsumeLinkToken(ctx, token, s.nowFunc())
	if err != nil {
		return nil, err
	}
	if err := s.repo.BindTelegramAccount(ctx, userID, chatID, tgUsername); err != nil {
		return nil, err
	}
	return s.repo.GetUserTelegramInfo(ctx, userID)
}

func (s *TelegramService) GetStatus(ctx context.Context, userID int64) (*domain.TelegramStatus, error) {
	u, err := s.repo.GetUserTelegramInfo(ctx, userID)
	if err != nil {
		return nil, err
	}
	return &domain.TelegramStatus{
		Linked:               u.TelegramChatID != nil && *u.TelegramChatID != 0,
		BotConfigured:        s.client != nil && s.client.IsConfigured(),
		BotUsername:          s.cfg.BotUsername,
		TelegramChatID:       u.TelegramChatID,
		TelegramUsername:     u.TelegramUsername,
		NotificationsEnabled: u.TelegramNotificationsEnabled,
	}, nil
}

func (s *TelegramService) Unlink(ctx context.Context, userID int64) error {
	return s.repo.UnbindTelegramAccount(ctx, userID)
}

func (s *TelegramService) SetNotificationsEnabled(ctx context.Context, userID int64, enabled bool) error {
	return s.repo.SetNotificationsEnabled(ctx, userID, enabled)
}

func (s *TelegramService) ListLogs(ctx context.Context, userID int64, role string, all bool) ([]domain.TelegramNotificationLog, error) {
	if all && (role == "curator" || role == "admin") {
		return s.repo.ListAllNotificationLogs(ctx, 100)
	}
	return s.repo.ListNotificationLogsByUser(ctx, userID, 50)
}

func buildInviteKeyboard(inviteID int64) *infra.InlineKeyboardMarkup {
	return &infra.InlineKeyboardMarkup{
		InlineKeyboard: [][]infra.InlineKeyboardButton{
			{
				{Text: "✅ Принять", CallbackData: fmt.Sprintf("invite:accept:%d", inviteID)},
				{Text: "❌ Отказаться", CallbackData: fmt.Sprintf("invite:reject:%d", inviteID)},
			},
		},
	}
}

// SendToUser logs the notification and delivers it to Telegram, recording delivery status and scheduling retries on failure.
func (s *TelegramService) SendToUser(
	ctx context.Context,
	userID int64,
	eventType string,
	eventKey *string,
	text string,
	markup *infra.InlineKeyboardMarkup,
) (*domain.TelegramNotificationLog, error) {
	u, err := s.repo.GetUserTelegramInfo(ctx, userID)
	if err != nil {
		return nil, err
	}

	var markupJSON *string
	if markup != nil {
		if raw, mErr := json.Marshal(markup); mErr == nil {
			str := string(raw)
			markupJSON = &str
		}
	}

	uidCopy := userID
	entry := &domain.TelegramNotificationLog{
		UserID:          &uidCopy,
		EventType:       eventType,
		EventKey:        eventKey,
		MessageText:     text,
		ReplyMarkupJSON: markupJSON,
		MaxAttempts:     s.cfg.MaxRetryAttempts,
	}

	// User has not linked Telegram or disabled notifications -> record as skipped
	if u.TelegramChatID == nil || *u.TelegramChatID == 0 {
		reason := "Telegram не привязан к профилю"
		entry.Status = "skipped"
		entry.LastError = &reason
		_ = s.repo.CreateNotificationLog(ctx, entry)
		return entry, nil
	}
	entry.ChatID = *u.TelegramChatID

	if !u.TelegramNotificationsEnabled {
		reason := "Уведомления отключены пользователем (/off)"
		entry.Status = "skipped"
		entry.LastError = &reason
		_ = s.repo.CreateNotificationLog(ctx, entry)
		return entry, nil
	}

	entry.Status = "pending"
	if err := s.repo.CreateNotificationLog(ctx, entry); err != nil {
		return nil, err
	}

	s.attemptDelivery(ctx, entry, markup)
	return entry, nil
}

func (s *TelegramService) attemptDelivery(ctx context.Context, entry *domain.TelegramNotificationLog, markup *infra.InlineKeyboardMarkup) {
	now := s.nowFunc()
	entry.Attempts++

	var sendErr error
	if s.client == nil {
		sendErr = errors.New("telegram client not initialized")
	} else {
		sendErr = s.client.SendMessage(ctx, entry.ChatID, entry.MessageText, markup)
	}

	if sendErr == nil {
		entry.Status = "sent"
		entry.LastError = nil
		entry.NextRetryAt = nil
		entry.SentAt = &now
		_ = s.repo.UpdateNotificationLogResult(ctx, entry.ID, entry.Status, entry.Attempts, nil, nil, &now)
		return
	}

	errMsg := sendErr.Error()
	entry.Status = "failed"
	entry.LastError = &errMsg
	if entry.Attempts < entry.MaxAttempts {
		backoff := time.Duration(s.cfg.RetryBaseDelaySeconds*(1<<(entry.Attempts-1))) * time.Second
		next := now.Add(backoff)
		entry.NextRetryAt = &next
	} else {
		entry.NextRetryAt = nil
	}
	_ = s.repo.UpdateNotificationLogResult(ctx, entry.ID, entry.Status, entry.Attempts, entry.LastError, entry.NextRetryAt, nil)
}

func parseMarkupJSON(raw *string) *infra.InlineKeyboardMarkup {
	if raw == nil || *raw == "" {
		return nil
	}
	var m infra.InlineKeyboardMarkup
	if err := json.Unmarshal([]byte(*raw), &m); err != nil {
		return nil
	}
	return &m
}

// RetryFailedNotifications retries all due failed notification logs.
func (s *TelegramService) RetryFailedNotifications(ctx context.Context) (int, error) {
	logs, err := s.repo.ListRetryableLogs(ctx, s.nowFunc(), 50)
	if err != nil {
		return 0, err
	}
	retried := 0
	for i := range logs {
		entry := logs[i]
		s.attemptDelivery(ctx, &entry, parseMarkupJSON(entry.ReplyMarkupJSON))
		retried++
	}
	return retried, nil
}

// RetryLogByID allows manual retry of a failed log entry (owner of log or curator/admin).
func (s *TelegramService) RetryLogByID(ctx context.Context, logID int64, callerUserID int64, callerRole string) (*domain.TelegramNotificationLog, error) {
	entry, err := s.repo.GetNotificationLogByID(ctx, logID)
	if err != nil {
		return nil, errors.New("запись журнала не найдена")
	}
	if callerRole != "curator" && callerRole != "admin" {
		if entry.UserID == nil || *entry.UserID != callerUserID {
			return nil, errors.New("нет доступа к этой записи журнала")
		}
	}
	if entry.ChatID == 0 {
		return nil, errors.New("невозможно повторить отправку: у пользователя не привязан Telegram")
	}
	if entry.Status == "sent" {
		return entry, nil
	}
	if entry.Attempts >= entry.MaxAttempts {
		entry.MaxAttempts = entry.Attempts + 1
	}
	s.attemptDelivery(ctx, entry, parseMarkupJSON(entry.ReplyMarkupJSON))
	return entry, nil
}

// OnInviteCreated implements InviteEventNotifier: sends Telegram invite with Accept/Reject buttons + in-app notification.
func (s *TelegramService) OnInviteCreated(ctx context.Context, invite *domain.Invite) {
	if invite == nil {
		return
	}
	text := fmt.Sprintf(
		"📩 <b>Приглашение в проект «%s»</b>\nРоль: <b>%s</b>\n\nВы можете принять или отклонить приглашение прямо здесь:",
		invite.ProjectTitle, invite.RoleTitle,
	)
	if s.appPublicURL != "" && invite.ProjectID > 0 {
		text += fmt.Sprintf("\n🔗 %s/projects/%d", s.appPublicURL, invite.ProjectID)
	}

	if s.notifRepo != nil {
		_ = s.notifRepo.Create(ctx, &domain.Notification{
			UserID:    invite.UserID,
			Type:      "role_invite",
			Message:   fmt.Sprintf("Вас пригласили на роль «%s» в проект «%s»", invite.RoleTitle, invite.ProjectTitle),
			IsRead:    false,
			CreatedAt: s.nowFunc(),
		})
	}

	key := fmt.Sprintf("invite_sent:%d", invite.ID)
	_, _ = s.SendToUser(ctx, invite.UserID, "invite_sent", &key, text, buildInviteKeyboard(invite.ID))
}

// OnInviteResponded implements InviteEventNotifier: notifies the project author about the student's decision.
func (s *TelegramService) OnInviteResponded(ctx context.Context, invite *domain.Invite, accepted bool) {
	if invite == nil || s.ownerLookup == nil {
		return
	}
	ownerID, err := s.ownerLookup.GetProjectOwnerID(ctx, invite.ProjectID)
	if err != nil || ownerID == 0 {
		return
	}

	eventType := "invite_rejected"
	statusText := "отклонил приглашение"
	emoji := "❌"
	if accepted {
		eventType = "invite_accepted"
		statusText = "принял приглашение"
		emoji = "✅"
	}

	studentName := invite.Username
	if studentName == "" {
		studentName = fmt.Sprintf("Пользователь #%d", invite.UserID)
	}
	text := fmt.Sprintf(
		"%s <b>Ответ на приглашение в проект «%s»</b>\nСтудент <b>%s</b> %s на роль «%s».",
		emoji, invite.ProjectTitle, studentName, statusText, invite.RoleTitle,
	)

	if s.notifRepo != nil {
		_ = s.notifRepo.Create(ctx, &domain.Notification{
			UserID:    ownerID,
			Type:      eventType,
			Message:   fmt.Sprintf("Студент %s %s на роль «%s» в проекте «%s»", studentName, statusText, invite.RoleTitle, invite.ProjectTitle),
			IsRead:    false,
			CreatedAt: s.nowFunc(),
		})
	}

	key := fmt.Sprintf("%s:%d", eventType, invite.ID)
	_, _ = s.SendToUser(ctx, ownerID, eventType, &key, text, nil)
}

// HandleUpdate processes incoming Telegram bot commands and inline button callbacks.
func (s *TelegramService) HandleUpdate(ctx context.Context, update infra.TelegramUpdate) (string, error) {
	if update.CallbackQuery != nil {
		return s.handleCallbackQuery(ctx, update.CallbackQuery)
	}
	if update.Message != nil {
		return s.handleMessage(ctx, update.Message)
	}
	return "", nil
}

func (s *TelegramService) handleCallbackQuery(ctx context.Context, cb *infra.TelegramCallbackQuery) (string, error) {
	parts := strings.Split(cb.Data, ":")
	if len(parts) != 3 || parts[0] != "invite" {
		_ = s.client.AnswerCallbackQuery(ctx, cb.ID, "Неизвестное действие")
		return "Неизвестное действие", nil
	}

	action := parts[1]
	inviteID, err := strconv.ParseInt(parts[2], 10, 64)
	if err != nil {
		_ = s.client.AnswerCallbackQuery(ctx, cb.ID, "Некорректный ID приглашения")
		return "Некорректный ID приглашения", nil
	}

	chatID := cb.From.ID
	if cb.Message != nil && cb.Message.Chat.ID != 0 {
		chatID = cb.Message.Chat.ID
	}

	linkedUser, err := s.repo.GetUserByTelegramChatID(ctx, chatID)
	if err != nil {
		reply := "Ваш Telegram не привязан к аккаунту EduMatch."
		_ = s.client.AnswerCallbackQuery(ctx, cb.ID, reply)
		return reply, nil
	}

	inv, err := s.inviteActions.GetInviteByID(ctx, inviteID)
	if err != nil {
		reply := "Приглашение не найдено."
		_ = s.client.AnswerCallbackQuery(ctx, cb.ID, reply)
		return reply, nil
	}
	if inv.UserID != linkedUser.ID {
		reply := "Это приглашение предназначено другому студенту."
		_ = s.client.AnswerCallbackQuery(ctx, cb.ID, reply)
		return reply, nil
	}

	var resultText string
	switch action {
	case "accept":
		if err := s.inviteActions.AcceptInvite(ctx, inviteID); err != nil {
			resultText = fmt.Sprintf("⚠️ Не удалось принять приглашение: %v", err)
		} else {
			resultText = fmt.Sprintf("✅ Вы приняли приглашение на роль «%s» в проекте «%s»!", inv.RoleTitle, inv.ProjectTitle)
		}
	case "reject":
		if err := s.inviteActions.RejectInvite(ctx, inviteID); err != nil {
			resultText = fmt.Sprintf("⚠️ Не удалось отклонить приглашение: %v", err)
		} else {
			resultText = fmt.Sprintf("❌ Вы отклонили приглашение на роль «%s» в проекте «%s».", inv.RoleTitle, inv.ProjectTitle)
		}
	default:
		resultText = "Неизвестное действие."
	}

	_ = s.client.AnswerCallbackQuery(ctx, cb.ID, resultText)
	if cb.Message != nil && cb.Message.MessageID != 0 {
		_ = s.client.EditMessageText(ctx, chatID, cb.Message.MessageID, resultText)
	}
	return resultText, nil
}

func (s *TelegramService) handleMessage(ctx context.Context, msg *infra.TelegramMessage) (string, error) {
	chatID := msg.Chat.ID
	if chatID == 0 && msg.From != nil {
		chatID = msg.From.ID
	}
	tgUsername := ""
	if msg.From != nil {
		tgUsername = msg.From.Username
	}

	text := strings.TrimSpace(msg.Text)
	fields := strings.Fields(text)
	if len(fields) == 0 {
		return "", nil
	}
	cmd := strings.ToLower(strings.Split(fields[0], "@")[0])

	reply := func(body string, markup *infra.InlineKeyboardMarkup) (string, error) {
		if s.client != nil && s.client.IsConfigured() && chatID != 0 {
			_ = s.client.SendMessage(ctx, chatID, body, markup)
		}
		return body, nil
	}

	switch cmd {
	case "/start":
		if len(fields) >= 2 {
			token := fields[1]
			user, err := s.CompleteLink(ctx, token, chatID, tgUsername)
			if err != nil {
				return reply(fmt.Sprintf("⚠️ Ошибка привязки: %v", err), nil)
			}
			return reply(fmt.Sprintf(
				"✅ Telegram успешно привязан к аккаунту <b>%s</b> (%s)!\n\nДоступные команды:\n/projects — ваши проекты\n/invites — активные приглашения\n/on — включить уведомления\n/off — отключить уведомления",
				user.Username, user.Email,
			), nil)
		}
		return reply("👋 Привет! Я бот <b>EduMatch</b>.\nЧтобы привязать аккаунт, откройте «Мой Профиль» на сайте и нажмите «Привязать Telegram».\n\nКоманды: /projects, /invites, /on, /off", nil)

	case "/help":
		return reply("📋 <b>Команды EduMatch бота:</b>\n/projects — список ваших проектов и дедлайнов\n/invites — приглашения с кнопками Принять / Отказаться\n/on — включить уведомления\n/off — отключить уведомления", nil)

	case "/projects":
		user, err := s.repo.GetUserByTelegramChatID(ctx, chatID)
		if err != nil {
			return reply("⚠️ Сначала привяжите Telegram через одноразовую ссылку в профиле EduMatch.", nil)
		}
		projects, err := s.repo.ListUserProjectsSummary(ctx, user.ID)
		if err != nil {
			_, _ = reply("Ошибка загрузки проектов.", nil)
			return "Ошибка загрузки проектов.", err
		}
		if len(projects) == 0 {
			return reply("📂 У вас пока нет проектов на EduMatch.", nil)
		}
		var sb strings.Builder
		sb.WriteString("📂 <b>Ваши проекты:</b>\n")
		for _, p := range projects {
			statusLabel := "Активен"
			if p.Status == "completed" {
				statusLabel = "Завершён"
			}
			dl := "не указан"
			if p.Deadline != nil {
				dl = p.Deadline.Format("02.01.2006")
			}
			sb.WriteString(fmt.Sprintf("\n• <b>%s</b> (%s)\n  Роль: %s | Дедлайн: %s", p.Title, statusLabel, p.RoleTitle, dl))
		}
		return reply(sb.String(), nil)

	case "/invites":
		user, err := s.repo.GetUserByTelegramChatID(ctx, chatID)
		if err != nil {
			return reply("⚠️ Сначала привяжите Telegram через одноразовую ссылку в профиле EduMatch.", nil)
		}
		invites, err := s.repo.ListPendingInvitesForUser(ctx, user.ID)
		if err != nil {
			_, _ = reply("Ошибка загрузки приглашений.", nil)
			return "Ошибка загрузки приглашений.", err
		}
		if len(invites) == 0 {
			return reply("📭 У вас нет активных приглашений.", nil)
		}
		var lines []string
		for _, inv := range invites {
			itemText := fmt.Sprintf("📩 <b>%s</b> — роль «%s»", inv.ProjectTitle, inv.RoleTitle)
			lines = append(lines, itemText)
			if s.client != nil && s.client.IsConfigured() && chatID != 0 {
				_ = s.client.SendMessage(ctx, chatID, itemText, buildInviteKeyboard(inv.ID))
			}
		}
		return strings.Join(lines, "\n"), nil

	case "/on":
		user, err := s.repo.GetUserByTelegramChatID(ctx, chatID)
		if err != nil {
			return reply("⚠️ Сначала привяжите Telegram через одноразовую ссылку в профиле EduMatch.", nil)
		}
		if err := s.repo.SetNotificationsEnabled(ctx, user.ID, true); err != nil {
			_, _ = reply("Не удалось включить уведомления.", nil)
			return "Не удалось включить уведомления.", err
		}
		return reply("🔔 Уведомления EduMatch <b>включены</b>.", nil)

	case "/off":
		user, err := s.repo.GetUserByTelegramChatID(ctx, chatID)
		if err != nil {
			return reply("⚠️ Сначала привяжите Telegram через одноразовую ссылку в профиле EduMatch.", nil)
		}
		if err := s.repo.SetNotificationsEnabled(ctx, user.ID, false); err != nil {
			_, _ = reply("Не удалось отключить уведомления.", nil)
			return "Не удалось отключить уведомления.", err
		}
		return reply("🔕 Уведомления EduMatch <b>отключены</b>. Чтобы включить снова, отправьте /on.", nil)

	default:
		return reply("Неизвестная команда. Используйте /projects, /invites, /on, /off или /help.", nil)
	}
}

// RunScheduledReminders sends upcoming deadline reminders, unanswered invite reminders, and retries failed logs.
func (s *TelegramService) RunScheduledReminders(ctx context.Context) (*domain.TelegramReminderSummary, error) {
	now := s.nowFunc()
	dayStamp := now.Format("2006-01-02")
	summary := &domain.TelegramReminderSummary{}

	// 1. Project deadline reminders
	targets, err := s.repo.ListUpcomingDeadlineTargets(ctx, now, s.cfg.DeadlineReminderHours)
	if err == nil {
		for _, t := range targets {
			key := fmt.Sprintf("deadline:%d:%d:%s", t.ProjectID, t.UserID, dayStamp)
			exists, _ := s.repo.HasEventKey(ctx, key)
			if exists {
				continue
			}
			hoursLeft := int(time.Until(t.Deadline).Hours())
			if hoursLeft < 0 {
				hoursLeft = 0
			}
			text := fmt.Sprintf(
				"⏰ <b>Напоминание о дедлайне</b>\nПроект «%s» должен быть завершён до <b>%s</b> (~%d ч.).",
				t.Title, t.Deadline.Format("02.01.2006 15:04"), hoursLeft,
			)
			logEntry, sendErr := s.SendToUser(ctx, t.UserID, "deadline_reminder", &key, text, nil)
			if sendErr == nil && logEntry != nil && logEntry.Status != "skipped" {
				summary.DeadlineRemindersSent++
			}
		}
	}

	// 2. Unanswered pending invites reminders
	cutoff := now.Add(-time.Duration(s.cfg.InviteReminderHours) * time.Hour)
	staleInvites, err := s.repo.ListStalePendingInvites(ctx, cutoff)
	if err == nil {
		for _, inv := range staleInvites {
			key := fmt.Sprintf("invite_reminder:%d:%s", inv.ID, dayStamp)
			exists, _ := s.repo.HasEventKey(ctx, key)
			if exists {
				continue
			}
			text := fmt.Sprintf(
				"⏳ <b>Напоминание о приглашении без ответа</b>\nВас ждут на роль «%s» в проекте «%s». Ответьте кнопкой ниже:",
				inv.RoleTitle, inv.ProjectTitle,
			)
			logEntry, sendErr := s.SendToUser(ctx, inv.UserID, "invite_reminder", &key, text, buildInviteKeyboard(inv.ID))
			if sendErr == nil && logEntry != nil && logEntry.Status != "skipped" {
				summary.InviteRemindersSent++
			}
		}
	}

	// 3. Retry failed notifications
	retried, err := s.RetryFailedNotifications(ctx)
	if err == nil {
		summary.RetriedCount = retried
	}

	return summary, nil
}

// StartBackgroundWorkers launches the reminder/retry scheduler and (if configured) Telegram long polling.
func (s *TelegramService) StartBackgroundWorkers(ctx context.Context) {
	interval := time.Duration(s.cfg.ReminderIntervalMinutes) * time.Minute
	if interval <= 0 {
		interval = 15 * time.Minute
	}

	// Scheduler goroutine: reminders + retry failed deliveries
	go func() {
		ticker := time.NewTicker(interval)
		defer ticker.Stop()
		log.Printf("🤖 Telegram reminder & retry scheduler started (every %v)", interval)
		for {
			select {
			case <-ctx.Done():
				return
			case <-ticker.C:
				res, err := s.RunScheduledReminders(ctx)
				if err != nil {
					log.Printf("Telegram scheduler error: %v", err)
				} else if res.DeadlineRemindersSent > 0 || res.InviteRemindersSent > 0 || res.RetriedCount > 0 {
					log.Printf("🤖 Telegram scheduler run: deadlines=%d invites=%d retried=%d",
						res.DeadlineRemindersSent, res.InviteRemindersSent, res.RetriedCount)
				}
			}
		}
	}()

	// Telegram update transport: auto-register webhook on Render/cloud OR run long polling locally/VPS
	if s.client != nil && s.client.IsConfigured() {
		if !s.cfg.PollingEnabled && s.cfg.WebhookURL != "" {
			go func() {
				if err := s.client.SetWebhook(ctx, s.cfg.WebhookURL, s.cfg.WebhookSecret); err != nil {
					log.Printf("⚠️ Telegram setWebhook (%s) failed: %v", s.cfg.WebhookURL, err)
				} else {
					log.Printf("🤖 Telegram Bot webhook registered at %s for @%s", s.cfg.WebhookURL, s.cfg.BotUsername)
				}
			}()
		} else if s.cfg.PollingEnabled {
			go func() {
				if err := s.client.DeleteWebhook(ctx); err != nil {
					log.Printf("⚠️ Telegram deleteWebhook before polling warning: %v", err)
				}
				log.Printf("🤖 Telegram Bot long polling started for @%s", s.cfg.BotUsername)
				var offset int64
				for {
					select {
					case <-ctx.Done():
						return
					default:
					}
					updates, err := s.client.GetUpdates(ctx, offset, 25)
					if err != nil {
						log.Printf("Telegram getUpdates error: %v", err)
						time.Sleep(5 * time.Second)
						continue
					}
					for _, upd := range updates {
						if upd.UpdateID >= offset {
							offset = upd.UpdateID + 1
						}
						if _, err := s.HandleUpdate(ctx, upd); err != nil {
							log.Printf("Telegram HandleUpdate error: %v", err)
						}
					}
				}
			}()
		} else {
			log.Printf("🤖 Telegram Bot configured for @%s in manual webhook mode", s.cfg.BotUsername)
		}
	} else {
		log.Println("ℹ️ Telegram Bot running in webhook/simulator mode (set TELEGRAM_BOT_TOKEN in .env for live Bot API delivery)")
	}
}
