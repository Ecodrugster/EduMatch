package repository

import (
    "context"
    "github.com/jackc/pgx/v5/pgxpool"
    "edumatch/internal/domain"
)

type UserRepo interface {
    Create(ctx context.Context, u *domain.User) error
    GetByEmail(ctx context.Context, email string) (*domain.User, error)
    GetByID(ctx context.Context, id int64) (*domain.User, error)
    UpdateProfile(ctx context.Context, u *domain.User) error
    UpdateAvatar(ctx context.Context, id int64, avatarURL string) error
    Delete(ctx context.Context, id int64) error // soft delete
    List(ctx context.Context, skills []string) ([]*domain.User, error)
}

type ProjectRepo interface {
    Create(ctx context.Context, p *domain.Project) error
    GetByID(ctx context.Context, id int64) (*domain.Project, error)
    Update(ctx context.Context, p *domain.Project) error
    Delete(ctx context.Context, id int64) error 
    List(ctx context.Context, filter ProjectFilter) ([]*domain.Project, error)
}

type ProjectFilter struct {
    TitleContains  string
    Skills         []string
    OwnerID        int64
    InvolvedUserID int64
    OpenOnly       bool
    Status         string
}

type ApplicationRepo interface {
    Create(ctx context.Context, a *domain.Application) error
    GetByID(ctx context.Context, id int64) (*domain.Application, error)
    UpdateStatus(ctx context.Context, id int64, status string) error
    ListByProject(ctx context.Context, projectID int64) ([]*domain.Application, error)
    ListByUser(ctx context.Context, userID int64) ([]*domain.Application, error)
}

type MessageRepo interface {
    Create(ctx context.Context, m *domain.Message) error
    ListByProject(ctx context.Context, projectID int64, limit, offset int) ([]*domain.Message, error)
}

type MemberRepo interface {
    Add(ctx context.Context, m *domain.Member) error
    ListByProject(ctx context.Context, projectID int64) ([]*domain.Member, error)
    IsMember(ctx context.Context, projectID, userID int64) (bool, error)
    Leave(ctx context.Context, projectID, userID int64) error
}

type TaskRepo interface {
    Create(ctx context.Context, t *domain.Task) error
    ListByProject(ctx context.Context, projectID int64) ([]*domain.Task, error)
    UpdateStatus(ctx context.Context, id int64, status string) error
    Update(ctx context.Context, t *domain.Task) error
    Delete(ctx context.Context, id int64) error
    GetByID(ctx context.Context, id int64) (*domain.Task, error)
}

type NotificationRepo interface {
    Create(ctx context.Context, n *domain.Notification) error
    ListByUser(ctx context.Context, userID int64) ([]*domain.Notification, error)
    MarkAsRead(ctx context.Context, id int64) error
    MarkAllAsRead(ctx context.Context, userID int64) error
}

type ProjectDocumentRepo interface {
    Create(ctx context.Context, d *domain.ProjectDocument) error
    ListByProject(ctx context.Context, projectID int64) ([]*domain.ProjectDocument, error)
    GetByID(ctx context.Context, id int64) (*domain.ProjectDocument, error)
    Delete(ctx context.Context, id int64) error
}

func NewRepositories(pool *pgxpool.Pool) *Repos {
    return &Repos{
        User:            NewPostgresUserRepo(pool),
        Project:         NewPostgresProjectRepo(pool),
        Application:     NewPostgresApplicationRepo(pool),
        Message:         NewPostgresMessageRepo(pool),
        Member:          NewPostgresMemberRepo(pool),
        Task:            NewPostgresTaskRepo(pool),
        Notification:    NewPostgresNotificationRepo(pool),
        ProjectDocument: NewPostgresProjectDocumentRepo(pool),
        SmartMatching:   NewPostgresSmartMatchingRepo(pool),
        Telegram:        NewPostgresTelegramRepo(pool),
    }
}

type Repos struct {
    User            UserRepo
    Project         ProjectRepo
    Application     ApplicationRepo
    Message         MessageRepo
    Member          MemberRepo
    Task            TaskRepo
    Notification    NotificationRepo
    ProjectDocument ProjectDocumentRepo
    SmartMatching   SmartMatchingRepo
    Telegram        TelegramRepo
}
