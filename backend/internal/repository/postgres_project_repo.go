package repository

import (
    "context"
    "fmt"
    "strings"
    "time"

    "edumatch/internal/domain"
    "github.com/jackc/pgx/v5/pgxpool"
)

type postgresProjectRepo struct {
    pool *pgxpool.Pool
}

func NewPostgresProjectRepo(pool *pgxpool.Pool) ProjectRepo {
    return &postgresProjectRepo{pool: pool}
}

func (r *postgresProjectRepo) Create(ctx context.Context, p *domain.Project) error {
    const q = `
        INSERT INTO projects (owner_id, title, description, skills_required, status, deadline, is_open, start_date, end_date, created_at, updated_at)
        VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11)
        RETURNING id, created_at, updated_at;
    `
    now := time.Now().UTC()
    status := p.Status
    if status == "" {
        status = "open"
    }
    deadline := p.Deadline
    if deadline == nil {
        deadline = p.EndDate
    }
    err := r.pool.QueryRow(ctx, q,
        p.OwnerID,
        p.Title,
        p.Description,
        p.SkillsRequired,
        status,
        deadline,
        p.IsOpen,
        p.StartDate,
        p.EndDate,
        now,
        now,
    ).Scan(&p.ID, &p.CreatedAt, &p.UpdatedAt)
    return err
}

func (r *postgresProjectRepo) GetByID(ctx context.Context, id int64) (*domain.Project, error) {
    const q = `
        SELECT id, owner_id, title, COALESCE(description, ''), skills_required, COALESCE(status, 'open'), deadline, is_open, start_date, end_date, created_at, updated_at, deleted_at
        FROM projects WHERE id = $1 AND deleted_at IS NULL;
    `
    var p domain.Project
    err := r.pool.QueryRow(ctx, q, id).Scan(
        &p.ID, &p.OwnerID, &p.Title, &p.Description,
        &p.SkillsRequired, &p.Status, &p.Deadline, &p.IsOpen, &p.StartDate, &p.EndDate,
        &p.CreatedAt, &p.UpdatedAt, &p.DeletedAt,
    )
    if err != nil {
        return nil, err
    }
    return &p, nil
}

func (r *postgresProjectRepo) Update(ctx context.Context, p *domain.Project) error {
    const q = `
        UPDATE projects SET title = $1, description = $2, skills_required = $3, status = $4, deadline = $5, is_open = $6, start_date = $7, end_date = $8, updated_at = $9
        WHERE id = $10 AND deleted_at IS NULL;
    `
    status := p.Status
    if status == "" {
        if p.IsOpen {
            status = "open"
        } else {
            status = "completed"
        }
    }
    deadline := p.Deadline
    if deadline == nil {
        deadline = p.EndDate
    }
    _, err := r.pool.Exec(ctx, q, p.Title, p.Description, p.SkillsRequired, status, deadline, p.IsOpen, p.StartDate, p.EndDate, time.Now().UTC(), p.ID)
    return err
}

func (r *postgresProjectRepo) Delete(ctx context.Context, id int64) error {
    const q = `UPDATE projects SET deleted_at = $1 WHERE id = $2;`
    _, err := r.pool.Exec(ctx, q, time.Now().UTC(), id)
    return err
}

func (r *postgresProjectRepo) List(ctx context.Context, filter ProjectFilter) ([]*domain.Project, error) {
    // Build dynamic query based on filter fields
    base := `SELECT id, owner_id, title, COALESCE(description, ''), skills_required, COALESCE(status, 'open'), deadline, is_open, start_date, end_date, created_at, updated_at FROM projects WHERE deleted_at IS NULL`
    args := []any{}
    idx := 1
    if filter.TitleContains != "" {
        base += fmt.Sprintf(" AND (title ILIKE $%d OR description ILIKE $%d)", idx, idx)
        args = append(args, "%"+filter.TitleContains+"%")
        idx++
    }
    if filter.OwnerID != 0 {
        base += fmt.Sprintf(" AND owner_id = $%d", idx)
        args = append(args, filter.OwnerID)
        idx++
    }
    if filter.InvolvedUserID != 0 {
        base += fmt.Sprintf(" AND (owner_id = $%d OR id IN (SELECT project_id FROM members WHERE user_id = $%d AND deleted_at IS NULL) OR id IN (SELECT project_id FROM team_members WHERE user_id = $%d))", idx, idx, idx)
        args = append(args, filter.InvolvedUserID)
        idx++
    }
    if filter.OpenOnly {
        base += " AND is_open = true AND COALESCE(status, 'open') != 'completed'"
    }
    if filter.Status != "" {
        base += fmt.Sprintf(" AND COALESCE(status, 'open') = $%d", idx)
        args = append(args, filter.Status)
        idx++
    }
    // Skills filter – case-insensitive substring match against skills_required OR role_requirements skills
    if len(filter.Skills) > 0 {
        base += fmt.Sprintf(` AND (
            EXISTS (SELECT 1 FROM unnest(skills_required) sk WHERE lower(sk) = ANY($%d))
            OR EXISTS (
                SELECT 1 FROM project_roles pr
                JOIN role_requirements rr ON rr.role_id = pr.id
                JOIN skills s ON s.id = rr.skill_id
                WHERE pr.project_id = projects.id AND lower(s.name) = ANY($%d)
            )
        )`, idx, idx)
        lowerSkills := make([]string, 0, len(filter.Skills))
        for _, sk := range filter.Skills {
            trimmed := strings.ToLower(strings.TrimSpace(sk))
            if trimmed != "" {
                lowerSkills = append(lowerSkills, trimmed)
            }
        }
        args = append(args, lowerSkills)
        idx++
    }
    base += " ORDER BY created_at DESC"
    rows, err := r.pool.Query(ctx, base, args...)
    if err != nil {
        return nil, err
    }
    defer rows.Close()
    var results []*domain.Project
    for rows.Next() {
        var p domain.Project
        if err := rows.Scan(&p.ID, &p.OwnerID, &p.Title, &p.Description, &p.SkillsRequired, &p.Status, &p.Deadline, &p.IsOpen, &p.StartDate, &p.EndDate, &p.CreatedAt, &p.UpdatedAt); err != nil {
            return nil, err
        }
        results = append(results, &p)
    }
    return results, nil
}
