package service

import (
	"context"
	"errors"
	"strings"
	"testing"
	"time"

	"edumatch/config"
	"edumatch/internal/domain"
	"edumatch/internal/infra"
	"edumatch/internal/repository"
)

type mockTelegramRepo struct {
	tokens        map[string]*domain.TelegramLinkToken
	users         map[int64]*domain.User
	logs          []*domain.TelegramNotificationLog
	nextLogID     int64
	projectsByUID map[int64][]repository.UserProjectSummary
	invitesByUID  map[int64][]domain.Invite
	deadlines     []repository.DeadlineReminderTarget
	staleInvites  []domain.Invite
}

func newMockTelegramRepo() *mockTelegramRepo {
	return &mockTelegramRepo{
		tokens:        make(map[string]*domain.TelegramLinkToken),
		users:         make(map[int64]*domain.User),
		projectsByUID: make(map[int64][]repository.UserProjectSummary),
		invitesByUID:  make(map[int64][]domain.Invite),
		nextLogID:     1,
	}
}

func (m *mockTelegramRepo) CreateLinkToken(ctx context.Context, userID int64, token string, expiresAt time.Time) error {
	m.tokens[token] = &domain.TelegramLinkToken{
		Token:     token,
		UserID:    userID,
		ExpiresAt: expiresAt,
	}
	return nil
}

func (m *mockTelegramRepo) ConsumeLinkToken(ctx context.Context, token string, now time.Time) (int64, error) {
	t, ok := m.tokens[token]
	if !ok {
		return 0, errors.New("ссылка привязки не найдена")
	}
	if t.UsedAt != nil {
		return 0, errors.New("эта одноразовая ссылка уже была использована")
	}
	if t.ExpiresAt.Before(now) {
		return 0, errors.New("срок действия ссылки привязки истёк")
	}
	used := now
	t.UsedAt = &used
	return t.UserID, nil
}

func (m *mockTelegramRepo) BindTelegramAccount(ctx context.Context, userID int64, chatID int64, username string) error {
	u, ok := m.users[userID]
	if !ok {
		return errors.New("user not found")
	}
	u.TelegramChatID = &chatID
	u.TelegramUsername = &username
	u.TelegramNotificationsEnabled = true
	return nil
}

func (m *mockTelegramRepo) UnbindTelegramAccount(ctx context.Context, userID int64) error {
	if u, ok := m.users[userID]; ok {
		u.TelegramChatID = nil
		u.TelegramUsername = nil
	}
	return nil
}

func (m *mockTelegramRepo) SetNotificationsEnabled(ctx context.Context, userID int64, enabled bool) error {
	if u, ok := m.users[userID]; ok {
		u.TelegramNotificationsEnabled = enabled
	}
	return nil
}

func (m *mockTelegramRepo) GetUserByTelegramChatID(ctx context.Context, chatID int64) (*domain.User, error) {
	for _, u := range m.users {
		if u.TelegramChatID != nil && *u.TelegramChatID == chatID {
			return u, nil
		}
	}
	return nil, errors.New("not found")
}

func (m *mockTelegramRepo) GetUserTelegramInfo(ctx context.Context, userID int64) (*domain.User, error) {
	u, ok := m.users[userID]
	if !ok {
		return nil, errors.New("user not found")
	}
	return u, nil
}

func (m *mockTelegramRepo) CreateNotificationLog(ctx context.Context, entry *domain.TelegramNotificationLog) error {
	entry.ID = m.nextLogID
	m.nextLogID++
	cp := *entry
	m.logs = append(m.logs, &cp)
	return nil
}

func (m *mockTelegramRepo) UpdateNotificationLogResult(ctx context.Context, id int64, status string, attempts int, lastErr *string, nextRetryAt *time.Time, sentAt *time.Time) error {
	for _, l := range m.logs {
		if l.ID == id {
			l.Status = status
			l.Attempts = attempts
			l.LastError = lastErr
			l.NextRetryAt = nextRetryAt
			l.SentAt = sentAt
			return nil
		}
	}
	return errors.New("log not found")
}

func (m *mockTelegramRepo) GetNotificationLogByID(ctx context.Context, id int64) (*domain.TelegramNotificationLog, error) {
	for _, l := range m.logs {
		if l.ID == id {
			cp := *l
			return &cp, nil
		}
	}
	return nil, errors.New("log not found")
}

func (m *mockTelegramRepo) ListNotificationLogsByUser(ctx context.Context, userID int64, limit int) ([]domain.TelegramNotificationLog, error) {
	var out []domain.TelegramNotificationLog
	for _, l := range m.logs {
		if l.UserID != nil && *l.UserID == userID {
			out = append(out, *l)
		}
	}
	return out, nil
}

func (m *mockTelegramRepo) ListAllNotificationLogs(ctx context.Context, limit int) ([]domain.TelegramNotificationLog, error) {
	var out []domain.TelegramNotificationLog
	for _, l := range m.logs {
		out = append(out, *l)
	}
	return out, nil
}

func (m *mockTelegramRepo) ListRetryableLogs(ctx context.Context, now time.Time, limit int) ([]domain.TelegramNotificationLog, error) {
	var out []domain.TelegramNotificationLog
	for _, l := range m.logs {
		if l.Status == "failed" && l.Attempts < l.MaxAttempts && l.ChatID != 0 {
			if l.NextRetryAt == nil || !l.NextRetryAt.After(now) {
				out = append(out, *l)
			}
		}
	}
	return out, nil
}

func (m *mockTelegramRepo) HasEventKey(ctx context.Context, eventKey string) (bool, error) {
	for _, l := range m.logs {
		if l.EventKey != nil && *l.EventKey == eventKey && (l.Status == "sent" || l.Status == "pending") {
			return true, nil
		}
	}
	return false, nil
}

func (m *mockTelegramRepo) ListUserProjectsSummary(ctx context.Context, userID int64) ([]repository.UserProjectSummary, error) {
	return m.projectsByUID[userID], nil
}

func (m *mockTelegramRepo) ListPendingInvitesForUser(ctx context.Context, userID int64) ([]domain.Invite, error) {
	return m.invitesByUID[userID], nil
}

func (m *mockTelegramRepo) ListUpcomingDeadlineTargets(ctx context.Context, now time.Time, withinHours int) ([]repository.DeadlineReminderTarget, error) {
	return m.deadlines, nil
}

func (m *mockTelegramRepo) ListStalePendingInvites(ctx context.Context, cutoff time.Time) ([]domain.Invite, error) {
	return m.staleInvites, nil
}

type fakeTelegramClient struct {
	configured     bool
	failNext       bool
	sentMessages   []struct {
		chatID int64
		text   string
		markup *infra.InlineKeyboardMarkup
	}
	callbackReplies []string
	editedMessages  []string
}

func (f *fakeTelegramClient) IsConfigured() bool { return f.configured }
func (f *fakeTelegramClient) SendMessage(ctx context.Context, chatID int64, text string, markup *infra.InlineKeyboardMarkup) error {
	if f.failNext {
		return errors.New("simulated 502 telegram timeout")
	}
	f.sentMessages = append(f.sentMessages, struct {
		chatID int64
		text   string
		markup *infra.InlineKeyboardMarkup
	}{chatID: chatID, text: text, markup: markup})
	return nil
}
func (f *fakeTelegramClient) AnswerCallbackQuery(ctx context.Context, callbackQueryID string, text string) error {
	f.callbackReplies = append(f.callbackReplies, text)
	return nil
}
func (f *fakeTelegramClient) EditMessageText(ctx context.Context, chatID int64, messageID int64, text string) error {
	f.editedMessages = append(f.editedMessages, text)
	return nil
}
func (f *fakeTelegramClient) GetUpdates(ctx context.Context, offset int64, timeoutSec int) ([]infra.TelegramUpdate, error) {
	return nil, nil
}
func (f *fakeTelegramClient) SetWebhook(ctx context.Context, webhookURL string, secretToken string) error {
	return nil
}
func (f *fakeTelegramClient) DeleteWebhook(ctx context.Context) error {
	return nil
}

type stubOwnerLookup struct {
	owners map[int64]int64
}

func (s *stubOwnerLookup) GetProjectOwnerID(ctx context.Context, projectID int64) (int64, error) {
	return s.owners[projectID], nil
}

func TestTelegram_OneTimeLinkToken_SuccessReuseAndExpiry(t *testing.T) {
	repo := newMockTelegramRepo()
	repo.users[1] = &domain.User{ID: 1, Username: "ivan", Email: "ivan@edumatch.ru", TelegramNotificationsEnabled: true}
	client := &fakeTelegramClient{configured: true}
	svc := NewTelegramService(repo, nil, nil, nil, client, config.DefaultTelegramConfig(), "https://edumatch.app")

	baseTime := time.Date(2026, 12, 15, 10, 0, 0, 0, time.UTC)
	svc.SetNowFunc(func() time.Time { return baseTime })

	ctx := context.Background()
	linkResp, err := svc.GenerateLink(ctx, 1)
	if err != nil {
		t.Fatalf("GenerateLink failed: %v", err)
	}
	if !strings.Contains(linkResp.DeepLink, "?start="+linkResp.Token) {
		t.Fatalf("unexpected deep link format: %s", linkResp.DeepLink)
	}

	// First use via /start <token> must succeed
	reply, err := svc.HandleUpdate(ctx, infra.TelegramUpdate{
		Message: &infra.TelegramMessage{
			Chat: infra.TelegramChat{ID: 777001},
			From: &infra.TelegramUser{ID: 777001, Username: "ivan_tg"},
			Text: "/start " + linkResp.Token,
		},
	})
	if err != nil || !strings.Contains(reply, "успешно привязан") {
		t.Fatalf("expected successful link, got reply=%q err=%v", reply, err)
	}

	// Reuse of same one-time token must fail
	if _, err := svc.CompleteLink(ctx, linkResp.Token, 777002, "attacker"); err == nil {
		t.Fatalf("expected one-time token reuse to fail")
	}

	// Expired token must fail
	linkResp2, _ := svc.GenerateLink(ctx, 1)
	svc.SetNowFunc(func() time.Time { return baseTime.Add(30 * time.Minute) })
	if _, err := svc.CompleteLink(ctx, linkResp2.Token, 777001, "ivan_tg"); err == nil {
		t.Fatalf("expected expired token to fail")
	}
}

func TestTelegram_InviteInlineAcceptAndAuthorNotification(t *testing.T) {
	tgRepo := newMockTelegramRepo()
	authorChat := int64(10001)
	studentChat := int64(20002)
	tgRepo.users[10] = &domain.User{ID: 10, Username: "author_alex", TelegramChatID: &authorChat, TelegramNotificationsEnabled: true}
	tgRepo.users[20] = &domain.User{ID: 20, Username: "student_ivan", TelegramChatID: &studentChat, TelegramNotificationsEnabled: true}

	matchRepo := newMockSmartMatchingRepo()
	matchSvc := NewSmartMatchingService(matchRepo)
	client := &fakeTelegramClient{configured: true}
	owners := &stubOwnerLookup{owners: map[int64]int64{50: 10}}

	tgSvc := NewTelegramService(tgRepo, owners, matchSvc, nil, client, config.DefaultTelegramConfig(), "https://edumatch.app")
	matchSvc.SetInviteNotifier(tgSvc)

	ctx := context.Background()
	inv := &domain.Invite{
		RoleID: 5, ProjectID: 50, ProjectTitle: "Сервис аренды",
		RoleTitle: "Frontend", UserID: 20, Username: "student_ivan", Direction: "invite",
	}
	if err := matchSvc.CreateInvite(ctx, inv); err != nil {
		t.Fatalf("CreateInvite failed: %v", err)
	}

	// Student must receive Telegram invite with Accept & Reject inline buttons
	if len(client.sentMessages) != 1 || client.sentMessages[0].chatID != studentChat {
		t.Fatalf("expected 1 invite message to student chat, got %+v", client.sentMessages)
	}
	markup := client.sentMessages[0].markup
	if markup == nil || len(markup.InlineKeyboard) == 0 || len(markup.InlineKeyboard[0]) != 2 {
		t.Fatalf("expected Accept/Reject inline keyboard buttons, got %+v", markup)
	}

	// Foreign Telegram chat must NOT be allowed to accept student's invite
	foreignChat := int64(99999)
	tgRepo.users[30] = &domain.User{ID: 30, Username: "intruder", TelegramChatID: &foreignChat, TelegramNotificationsEnabled: true}
	_, _ = tgSvc.HandleUpdate(ctx, infra.TelegramUpdate{
		CallbackQuery: &infra.TelegramCallbackQuery{
			ID:      "cb-intruder",
			From:    infra.TelegramUser{ID: foreignChat},
			Message: &infra.TelegramMessage{MessageID: 1, Chat: infra.TelegramChat{ID: foreignChat}},
			Data:    "invite:accept:1",
		},
	})
	if matchRepo.invites[1].Status != "pending" {
		t.Fatalf("foreign user should not change invite status, got %s", matchRepo.invites[1].Status)
	}

	// Student clicks "✅ Принять" button in Telegram
	reply, err := tgSvc.HandleUpdate(ctx, infra.TelegramUpdate{
		CallbackQuery: &infra.TelegramCallbackQuery{
			ID:      "cb-accept",
			From:    infra.TelegramUser{ID: studentChat},
			Message: &infra.TelegramMessage{MessageID: 1, Chat: infra.TelegramChat{ID: studentChat}},
			Data:    "invite:accept:1",
		},
	})
	if err != nil || !strings.Contains(reply, "приняли приглашение") {
		t.Fatalf("expected accept reply, got %q err=%v", reply, err)
	}
	if matchRepo.invites[1].Status != "accepted" {
		t.Fatalf("expected website invite status 'accepted', got %s", matchRepo.invites[1].Status)
	}

	// Project author must receive Telegram notification about student's acceptance!
	if len(client.sentMessages) != 2 || client.sentMessages[1].chatID != authorChat {
		t.Fatalf("expected author notification to chat %d, got %+v", authorChat, client.sentMessages)
	}
	if !strings.Contains(client.sentMessages[1].text, "принял приглашение") {
		t.Fatalf("unexpected author notification text: %s", client.sentMessages[1].text)
	}
}

func TestTelegram_BotCommands_ProjectsInvitesOnOff(t *testing.T) {
	repo := newMockTelegramRepo()
	chatID := int64(55501)
	repo.users[7] = &domain.User{ID: 7, Username: "daria", TelegramChatID: &chatID, TelegramNotificationsEnabled: true}
	dl := time.Date(2026, 12, 20, 12, 0, 0, 0, time.UTC)
	repo.projectsByUID[7] = []repository.UserProjectSummary{
		{ProjectID: 1, Title: "Сервис аренды", Status: "open", RoleTitle: "Frontend", Deadline: &dl},
	}
	repo.invitesByUID[7] = []domain.Invite{
		{ID: 12, ProjectTitle: "Платформа курсов", RoleTitle: "QA", UserID: 7, Status: "pending"},
	}

	client := &fakeTelegramClient{configured: true}
	svc := NewTelegramService(repo, nil, nil, nil, client, config.DefaultTelegramConfig(), "https://edumatch.app")
	ctx := context.Background()

	// /projects
	projReply, _ := svc.HandleUpdate(ctx, infra.TelegramUpdate{
		Message: &infra.TelegramMessage{Chat: infra.TelegramChat{ID: chatID}, Text: "/projects"},
	})
	if !strings.Contains(projReply, "Сервис аренды") {
		t.Fatalf("expected project title in /projects reply, got %q", projReply)
	}

	// /invites
	invReply, _ := svc.HandleUpdate(ctx, infra.TelegramUpdate{
		Message: &infra.TelegramMessage{Chat: infra.TelegramChat{ID: chatID}, Text: "/invites"},
	})
	if !strings.Contains(invReply, "Платформа курсов") {
		t.Fatalf("expected pending invite in /invites reply, got %q", invReply)
	}

	// /off disables notifications and logs subsequent notifications as skipped
	offReply, _ := svc.HandleUpdate(ctx, infra.TelegramUpdate{
		Message: &infra.TelegramMessage{Chat: infra.TelegramChat{ID: chatID}, Text: "/off"},
	})
	if !strings.Contains(offReply, "отключены") || repo.users[7].TelegramNotificationsEnabled {
		t.Fatalf("expected notifications disabled after /off, reply=%q", offReply)
	}
	logEntry, _ := svc.SendToUser(ctx, 7, "test_event", nil, "Test muted", nil)
	if logEntry.Status != "skipped" {
		t.Fatalf("expected skipped log status while muted, got %s", logEntry.Status)
	}

	// /on re-enables notifications
	onReply, _ := svc.HandleUpdate(ctx, infra.TelegramUpdate{
		Message: &infra.TelegramMessage{Chat: infra.TelegramChat{ID: chatID}, Text: "/on"},
	})
	if !strings.Contains(onReply, "включены") || !repo.users[7].TelegramNotificationsEnabled {
		t.Fatalf("expected notifications enabled after /on, reply=%q", onReply)
	}
}

func TestTelegram_DeliveryJournalAndRetryOnFailure(t *testing.T) {
	repo := newMockTelegramRepo()
	chatID := int64(88801)
	repo.users[1] = &domain.User{ID: 1, Username: "mikhail", TelegramChatID: &chatID, TelegramNotificationsEnabled: true}
	client := &fakeTelegramClient{configured: true, failNext: true}

	cfg := config.DefaultTelegramConfig()
	cfg.MaxRetryAttempts = 3
	cfg.RetryBaseDelaySeconds = 10
	svc := NewTelegramService(repo, nil, nil, nil, client, cfg, "https://edumatch.app")

	now := time.Date(2026, 12, 15, 12, 0, 0, 0, time.UTC)
	svc.SetNowFunc(func() time.Time { return now })

	ctx := context.Background()
	entry, err := svc.SendToUser(ctx, 1, "invite_sent", nil, "Приглашение", buildInviteKeyboard(42))
	if err != nil {
		t.Fatalf("SendToUser error: %v", err)
	}
	if entry.Status != "failed" || entry.Attempts != 1 || entry.NextRetryAt == nil {
		t.Fatalf("expected failed status with attempts=1 and next_retry_at, got %+v", entry)
	}

	// Simulate Telegram recovery and advance clock past next_retry_at
	client.failNext = false
	svc.SetNowFunc(func() time.Time { return now.Add(20 * time.Second) })

	retried, err := svc.RetryFailedNotifications(ctx)
	if err != nil || retried != 1 {
		t.Fatalf("expected 1 retried notification, got retried=%d err=%v", retried, err)
	}
	updated, _ := repo.GetNotificationLogByID(ctx, entry.ID)
	if updated.Status != "sent" || updated.Attempts != 2 || updated.SentAt == nil {
		t.Fatalf("expected sent status with attempts=2 after retry, got %+v", updated)
	}
}

func TestTelegram_ScheduledRemindersAndDeduplication(t *testing.T) {
	repo := newMockTelegramRepo()
	chatID := int64(99001)
	repo.users[5] = &domain.User{ID: 5, Username: "sofia", TelegramChatID: &chatID, TelegramNotificationsEnabled: true}

	now := time.Date(2026, 12, 15, 12, 0, 0, 0, time.UTC)
	repo.deadlines = []repository.DeadlineReminderTarget{
		{ProjectID: 10, Title: "Сервис аренды", Deadline: now.Add(24 * time.Hour), UserID: 5},
	}
	repo.staleInvites = []domain.Invite{
		{ID: 77, ProjectTitle: "Платформа курсов", RoleTitle: "UI/UX", UserID: 5, Status: "pending"},
	}

	client := &fakeTelegramClient{configured: true}
	svc := NewTelegramService(repo, nil, nil, nil, client, config.DefaultTelegramConfig(), "https://edumatch.app")
	svc.SetNowFunc(func() time.Time { return now })

	ctx := context.Background()
	firstRun, err := svc.RunScheduledReminders(ctx)
	if err != nil {
		t.Fatalf("RunScheduledReminders failed: %v", err)
	}
	if firstRun.DeadlineRemindersSent != 1 || firstRun.InviteRemindersSent != 1 {
		t.Fatalf("expected 1 deadline and 1 invite reminder, got %+v", firstRun)
	}

	// Second run on the same day must deduplicate and send 0 duplicates
	secondRun, err := svc.RunScheduledReminders(ctx)
	if err != nil {
		t.Fatalf("second RunScheduledReminders failed: %v", err)
	}
	if secondRun.DeadlineRemindersSent != 0 || secondRun.InviteRemindersSent != 0 {
		t.Fatalf("expected deduplication (0 sent on repeat), got %+v", secondRun)
	}
}
