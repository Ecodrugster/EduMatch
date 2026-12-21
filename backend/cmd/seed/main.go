package main

import (
	"context"
	"fmt"
	"log"
	"time"

	"edumatch/config"
	"edumatch/internal/migrations"
	"github.com/jackc/pgx/v5/pgxpool"
	"golang.org/x/crypto/bcrypt"
)

type skillDef struct {
	Name     string
	Category string
}

type userDef struct {
	Username     string
	Email        string
	Role         string
	PortfolioURL string
	Bio          string
	HoursPerWeek int
	AvgPeerScore *float64
	Skills       []userSkillDef
}

type userSkillDef struct {
	SkillName    string
	Level        int
	Verified     bool
	EvidenceType string
	EvidenceURL  string
}

func main() {
	config.Load()
	cfg := config.AppConfig

	pool, err := pgxpool.New(context.Background(), cfg.PostgresDSN)
	if err != nil {
		log.Fatalf("failed to connect to postgres: %v", err)
	}
	defer pool.Close()

	ctx := context.Background()

	if err := migrations.ApplyLatest(ctx, pool); err != nil {
		log.Fatalf("failed to ensure migrations before seed: %v", err)
	}

	fmt.Println("🌱 Seeding database for EduMatch...")

	// 1. Skills
	skills := []skillDef{
		{"React", "Frontend"},
		{"TypeScript", "Frontend"},
		{"Vue.js", "Frontend"},
		{"Next.js", "Frontend"},
		{"HTML/CSS", "Frontend"},
		{"Tailwind CSS", "Frontend"},
		{"Node.js", "Backend"},
		{"Go", "Backend"},
		{"Python", "Backend"},
		{"PostgreSQL", "Backend"},
		{"Express", "Backend"},
		{"Django", "Backend"},
		{"Figma", "Design"},
		{"UI/UX", "Design"},
		{"QA Testing", "QA"},
		{"Docker", "DevOps"},
		{"Git", "Tools"},
		{"Linux", "DevOps"},
	}

	skillIDMap := make(map[string]int64)
	for _, s := range skills {
		var id int64
		err := pool.QueryRow(ctx, `
			INSERT INTO skills (name, category)
			VALUES ($1, $2)
			ON CONFLICT (name) DO UPDATE SET category = EXCLUDED.category
			RETURNING id
		`, s.Name, s.Category).Scan(&id)
		if err != nil {
			log.Fatalf("failed to insert skill %s: %v", s.Name, err)
		}
		skillIDMap[s.Name] = id
	}
	fmt.Printf("✓ %d skills seeded\n", len(skills))

	// Password hash for all test accounts: "password123"
	hashedPassword, err := bcrypt.GenerateFromPassword([]byte("password123"), bcrypt.DefaultCost)
	if err != nil {
		log.Fatalf("failed to hash password: %v", err)
	}

	fPtr := func(v float64) *float64 { return &v }

	// 2. Curator + Demo Author + 27 Students
	students := []userDef{
		{
			Username:     "curator_admin",
			Email:        "curator@edumatch.ru",
			Role:         "curator",
			PortfolioURL: "https://edumatch.ru/curator",
			Bio:          "Куратор проектной деятельности и модератор платформы EduMatch.",
			HoursPerWeek: 20,
			AvgPeerScore: fPtr(5.0),
			Skills: []userSkillDef{
				{"Git", 4, true, "certificate", "Agile & Project Mentoring"},
				{"UI/UX", 3, true, "portfolio", ""},
			},
		},
		{
			Username:     "alex_author",
			Email:        "author@edumatch.ru",
			Role:         "author",
			PortfolioURL: "https://github.com/alex_author",
			Bio:          "Создатель и тимлид образовательных и студенческих стартапов.",
			HoursPerWeek: 30,
			AvgPeerScore: fPtr(4.9),
			Skills: []userSkillDef{
				{"Go", 4, true, "github", "https://github.com/alex_author/go-service"},
				{"PostgreSQL", 4, true, "certificate", "Coursera DB Master"},
				{"React", 3, false, "none", ""},
			},
		},
		{
			Username:     "ivan_frontend_star",
			Email:        "ivan.react@edumatch.ru",
			Role:         "student",
			PortfolioURL: "https://github.com/ivan/react-portfolio",
			Bio:          "Опытный фронтендер, пишу на React и TypeScript, побеждал в хакатонах.",
			HoursPerWeek: 25,
			AvgPeerScore: fPtr(4.8),
			Skills: []userSkillDef{
				{"React", 5, true, "github", "https://github.com/ivan/react-portfolio"},
				{"TypeScript", 4, true, "peer_review", ""},
				{"HTML/CSS", 5, true, "portfolio", "https://ivan.dev"},
				{"Tailwind CSS", 4, true, "github", ""},
			},
		},
		{
			Username:     "daria_unverified_pro",
			Email:        "daria.dev@edumatch.ru",
			Bio:          "Хорошо знаю React и веб-технологии, но пока не прикрепила ссылки на репозитории.",
			HoursPerWeek: 25,
			AvgPeerScore: fPtr(4.8),
			Skills: []userSkillDef{
				{"React", 5, false, "none", ""}, // Не подтверждён - для сравнения со звездой Иваном!
				{"TypeScript", 4, false, "none", ""},
				{"HTML/CSS", 4, false, "none", ""},
			},
		},
		{
			Username:     "kirill_parttime",
			Email:        "kirill.parttime@edumatch.ru",
			Bio:          "Frontend-разработчик с высокой надежностью, но могу уделять только 10 часов в неделю.",
			HoursPerWeek: 10,
			AvgPeerScore: fPtr(4.7),
			Skills: []userSkillDef{
				{"React", 4, true, "github", "https://github.com/kirill/demo"},
				{"TypeScript", 3, true, "portfolio", ""},
				{"HTML/CSS", 4, true, "certificate", ""},
			},
		},
		{
			Username:     "elena_newbie",
			Email:        "elena.newbie@edumatch.ru",
			Bio:          "Новичок на платформе EduMatch. Готова учиться и уделять много времени проектам.",
			HoursPerWeek: 35,
			AvgPeerScore: nil, // Новичок без отзывов -> надёжность 0.6
			Skills: []userSkillDef{
				{"React", 4, true, "github", "https://github.com/elena/pet-project"},
				{"HTML/CSS", 4, true, "portfolio", ""},
				{"TypeScript", 3, false, "none", ""},
			},
		},
		{
			Username:     "sergey_busy",
			Email:        "sergey.busy@edumatch.ru",
			Bio:          "Участвую сразу в нескольких проектах одновременно.",
			HoursPerWeek: 20,
			AvgPeerScore: fPtr(4.2),
			Skills: []userSkillDef{
				{"React", 4, true, "peer_review", ""},
				{"TypeScript", 4, true, "github", ""},
			},
		},
		{
			Username:     "mikhail_backend_lead",
			Email:        "mikhail.go@edumatch.ru",
			Bio:          "Пишу микросервисы на Go, проектирую схемы PostgreSQL и контейнеризацию в Docker.",
			HoursPerWeek: 25,
			AvgPeerScore: fPtr(4.9),
			Skills: []userSkillDef{
				{"Go", 5, true, "github", "https://github.com/mikhail/go-clean-arch"},
				{"PostgreSQL", 4, true, "certificate", "Postgres Professional"},
				{"Docker", 4, true, "github", ""},
				{"Linux", 4, true, "none", ""},
			},
		},
		{
			Username:     "anna_backend_mid",
			Email:        "anna.backend@edumatch.ru",
			Bio:          "Backend разработчик на Go и Python. Люблю оптимизацию SQL запросов.",
			HoursPerWeek: 20,
			AvgPeerScore: fPtr(4.5),
			Skills: []userSkillDef{
				{"Go", 3, true, "github", ""},
				{"PostgreSQL", 3, true, "peer_review", ""},
				{"Docker", 3, false, "none", ""},
				{"Git", 4, true, "github", ""},
			},
		},
		{
			Username:     "sofia_designer_star",
			Email:        "sofia.design@edumatch.ru",
			Bio:          "Product и UI/UX дизайнер. Делаю дизайн-системы в Figma, интерактивные прототипы.",
			HoursPerWeek: 20,
			AvgPeerScore: fPtr(5.0),
			Skills: []userSkillDef{
				{"Figma", 5, true, "portfolio", "https://behance.net/sofiadesign"},
				{"UI/UX", 5, true, "certificate", "British Higher School of Art & Design"},
				{"HTML/CSS", 3, false, "none", ""},
			},
		},
		{
			Username:     "artem_designer_mid",
			Email:        "artem.design@edumatch.ru",
			Bio:          "Дизайнер интерфейсов для мобильных и веб-приложений.",
			HoursPerWeek: 15,
			AvgPeerScore: fPtr(4.4),
			Skills: []userSkillDef{
				{"Figma", 4, true, "portfolio", "https://dribbble.com/artem"},
				{"UI/UX", 3, false, "none", ""},
			},
		},
		{
			Username:     "polina_qa",
			Email:        "polina.qa@edumatch.ru",
			Bio:          "Тестировщик ПО. Автотесты, регресс, составление тест-кейсов и баг-репортов.",
			HoursPerWeek: 20,
			AvgPeerScore: fPtr(4.8),
			Skills: []userSkillDef{
				{"QA Testing", 5, true, "certificate", "ISTQB Certified Tester"},
				{"Git", 4, true, "github", ""},
				{"Linux", 3, true, "none", ""},
			},
		},
		{
			Username:     "daniil_devops",
			Email:        "daniil.devops@edumatch.ru",
			Bio:          "DevOps и системное администрирование. Docker, CI/CD, Linux серверов.",
			HoursPerWeek: 20,
			AvgPeerScore: fPtr(4.6),
			Skills: []userSkillDef{
				{"Docker", 5, true, "github", ""},
				{"Linux", 4, true, "certificate", ""},
				{"Git", 4, true, "none", ""},
				{"Go", 2, false, "none", ""},
			},
		},
		{
			Username:     "nikita_fullstack",
			Email:        "nikita.fullstack@edumatch.ru",
			Bio:          "Fullstack разработчик (React, Node.js, Express, PostgreSQL).",
			HoursPerWeek: 25,
			AvgPeerScore: fPtr(4.5),
			Skills: []userSkillDef{
				{"React", 4, true, "github", ""},
				{"Node.js", 4, true, "github", ""},
				{"PostgreSQL", 3, true, "peer_review", ""},
				{"Express", 4, true, "none", ""},
			},
		},
		{
			Username:     "alina_pm",
			Email:        "alina.pm@edumatch.ru",
			Bio:          "Управление IT-проектами, agile, scrum, координация команд и стейкхолдеров.",
			HoursPerWeek: 15,
			AvgPeerScore: fPtr(4.9),
			Skills: []userSkillDef{
				{"UI/UX", 3, true, "portfolio", ""},
				{"Git", 3, true, "certificate", ""},
			},
		},
		{
			Username:     "egor_python_dev",
			Email:        "egor.py@edumatch.ru",
			Bio:          "Backend разработчик на Python и Django.",
			HoursPerWeek: 20,
			AvgPeerScore: fPtr(4.3),
			Skills: []userSkillDef{
				{"Python", 4, true, "github", ""},
				{"Django", 4, true, "portfolio", ""},
				{"PostgreSQL", 3, false, "none", ""},
			},
		},
		{
			Username:     "anastasia_vue_dev",
			Email:        "anastasia.vue@edumatch.ru",
			Bio:          "Frontend разработчица на Vue.js и Tailwind CSS.",
			HoursPerWeek: 20,
			AvgPeerScore: fPtr(4.4),
			Skills: []userSkillDef{
				{"Vue.js", 4, true, "github", ""},
				{"Tailwind CSS", 4, true, "portfolio", ""},
				{"HTML/CSS", 4, true, "none", ""},
			},
		},
		{
			Username:     "maksim_junior_fe",
			Email:        "maksim.fe@edumatch.ru",
			Bio:          "Начинающий фронтендер. Учу React и CSS верстку.",
			HoursPerWeek: 20,
			AvgPeerScore: nil,
			Skills: []userSkillDef{
				{"React", 2, false, "none", ""},
				{"HTML/CSS", 3, false, "none", ""},
			},
		},
		{
			Username:     "timofey_junior_be",
			Email:        "timofey.be@edumatch.ru",
			Bio:          "Начинающий бэкендер на Go.",
			HoursPerWeek: 15,
			AvgPeerScore: nil,
			Skills: []userSkillDef{
				{"Go", 2, false, "none", ""},
				{"PostgreSQL", 2, false, "none", ""},
			},
		},
		{
			Username:     "ksenia_mobile_ui",
			Email:        "ksenia.ui@edumatch.ru",
			Bio:          "Графический и UI дизайнер интерфейсов.",
			HoursPerWeek: 15,
			AvgPeerScore: fPtr(4.1),
			Skills: []userSkillDef{
				{"Figma", 3, true, "portfolio", ""},
				{"UI/UX", 3, false, "none", ""},
			},
		},
		{
			Username:     "roman_docker_fan",
			Email:        "roman.docker@edumatch.ru",
			Bio:          "Люблю автоматизацию, Docker и bash скрипты.",
			HoursPerWeek: 20,
			AvgPeerScore: fPtr(4.0),
			Skills: []userSkillDef{
				{"Docker", 3, true, "github", ""},
				{"Linux", 3, true, "none", ""},
			},
		},
		{
			Username:     "valeria_tester",
			Email:        "valeria.test@edumatch.ru",
			Bio:          "Ручное и автоматизированное тестирование веб-сервисов.",
			HoursPerWeek: 15,
			AvgPeerScore: fPtr(4.2),
			Skills: []userSkillDef{
				{"QA Testing", 3, true, "none", ""},
				{"Git", 3, false, "none", ""},
			},
		},
		{
			Username:     "denis_node_dev",
			Email:        "denis.node@edumatch.ru",
			Bio:          "Node.js, Express, REST API и базы данных.",
			HoursPerWeek: 25,
			AvgPeerScore: fPtr(4.5),
			Skills: []userSkillDef{
				{"Node.js", 4, true, "github", ""},
				{"Express", 4, true, "github", ""},
				{"PostgreSQL", 3, true, "certificate", ""},
			},
		},
		{
			Username:     "veronika_frontend",
			Email:        "veronika.fe@edumatch.ru",
			Bio:          "Frontend разработчик, аккуратный код и верстка.",
			HoursPerWeek: 20,
			AvgPeerScore: fPtr(4.6),
			Skills: []userSkillDef{
				{"React", 3, true, "github", ""},
				{"HTML/CSS", 4, true, "portfolio", ""},
				{"TypeScript", 3, false, "none", ""},
			},
		},
		{
			Username:     "ilya_go_hacker",
			Email:        "ilya.go@edumatch.ru",
			Bio:          "Люблю Go и сложные алгоритмические задачи.",
			HoursPerWeek: 20,
			AvgPeerScore: fPtr(4.7),
			Skills: []userSkillDef{
				{"Go", 4, true, "github", ""},
				{"PostgreSQL", 3, true, "none", ""},
			},
		},
		{
			Username:     "olesya_figma_pro",
			Email:        "olesya.design@edumatch.ru",
			Bio:          "UI дизайнер, создание презентаций и интерфейсов сайтов.",
			HoursPerWeek: 15,
			AvgPeerScore: fPtr(4.7),
			Skills: []userSkillDef{
				{"Figma", 4, true, "portfolio", ""},
				{"UI/UX", 4, true, "portfolio", ""},
			},
		},
		{
			Username:     "vlad_student",
			Email:        "vlad.student@edumatch.ru",
			Bio:          "Студент 3 курса, изучаю фуллстек разработку.",
			HoursPerWeek: 20,
			AvgPeerScore: fPtr(3.8),
			Skills: []userSkillDef{
				{"React", 3, false, "none", ""},
				{"Node.js", 3, false, "none", ""},
			},
		},
		{
			Username:     "marina_student",
			Email:        "marina.student@edumatch.ru",
			Bio:          "Изучаю тестирование и анализ требований.",
			HoursPerWeek: 15,
			AvgPeerScore: nil,
			Skills: []userSkillDef{
				{"QA Testing", 2, false, "none", ""},
				{"Git", 2, false, "none", ""},
			},
		},
		{
			Username:     "stanislav_student",
			Email:        "stanislav.student@edumatch.ru",
			Bio:          "Интересуюсь системным администрированием и Linux.",
			HoursPerWeek: 10,
			AvgPeerScore: fPtr(4.0),
			Skills: []userSkillDef{
				{"Linux", 3, true, "none", ""},
				{"Docker", 2, false, "none", ""},
			},
		},
	}

	userIDMap := make(map[string]int64)
	now := time.Now()

	for _, s := range students {
		var uid int64
		role := s.Role
		if role == "" {
			role = "student"
		}
		skillNames := make([]string, 0, len(s.Skills))
		for _, sk := range s.Skills {
			skillNames = append(skillNames, sk.SkillName)
		}
		// Create or update user
		err := pool.QueryRow(ctx, `
			INSERT INTO users (username, email, password_hash, role, portfolio_url, skills, bio, avg_peer_score, created_at, updated_at)
			VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10)
			ON CONFLICT (email) DO UPDATE SET
				username = EXCLUDED.username,
				role = EXCLUDED.role,
				portfolio_url = EXCLUDED.portfolio_url,
				skills = EXCLUDED.skills,
				bio = EXCLUDED.bio,
				avg_peer_score = EXCLUDED.avg_peer_score,
				updated_at = EXCLUDED.updated_at
			RETURNING id
		`, s.Username, s.Email, string(hashedPassword), role, s.PortfolioURL, skillNames, s.Bio, s.AvgPeerScore, now, now).Scan(&uid)
		if err != nil {
			log.Fatalf("failed to insert user %s: %v", s.Username, err)
		}
		userIDMap[s.Username] = uid

		// Availability
		_, err = pool.Exec(ctx, `
			INSERT INTO user_availability (user_id, hours_per_week)
			VALUES ($1, $2)
			ON CONFLICT (user_id) DO UPDATE SET hours_per_week = EXCLUDED.hours_per_week
		`, uid, s.HoursPerWeek)
		if err != nil {
			log.Fatalf("failed to insert availability for %s: %v", s.Username, err)
		}

		// Delete existing skills to replace cleanly
		_, _ = pool.Exec(ctx, `DELETE FROM user_skills WHERE user_id = $1`, uid)

		// Insert user_skills
		for _, us := range s.Skills {
			sid, ok := skillIDMap[us.SkillName]
			if !ok {
				continue
			}
			_, err = pool.Exec(ctx, `
				INSERT INTO user_skills (user_id, skill_id, level, verified, evidence_type, evidence_url)
				VALUES ($1, $2, $3, $4, $5, $6)
				ON CONFLICT (user_id, skill_id) DO UPDATE SET
					level = EXCLUDED.level,
					verified = EXCLUDED.verified,
					evidence_type = EXCLUDED.evidence_type,
					evidence_url = EXCLUDED.evidence_url
			`, uid, sid, us.Level, us.Verified, us.EvidenceType, us.EvidenceURL)
			if err != nil {
				log.Fatalf("failed to insert user skill %s for user %s: %v", us.SkillName, s.Username, err)
			}
		}
	}
	fmt.Printf("✓ %d students seeded with availability and verified/unverified skills\n", len(students))

	// 3. Seed 6 Projects with Roles, Teams, Tasks, Invites, and Peer Reviews
	authorID := userIDMap["alex_author"]

	// Clean helper for role requirements
	type reqSpec struct {
		skill    string
		minLevel int
		weight   int
	}
	createRole := func(projectID int64, title string, hours int, reqs ...reqSpec) int64 {
		var rid int64
		if err := pool.QueryRow(ctx, `
			INSERT INTO project_roles (project_id, title, hours_per_week)
			VALUES ($1, $2, $3) RETURNING id
		`, projectID, title, hours).Scan(&rid); err != nil {
			log.Fatalf("failed to create role %s: %v", title, err)
		}
		for _, rq := range reqs {
			insertReq(ctx, pool, rid, skillIDMap[rq.skill], rq.minLevel, rq.weight)
		}
		return rid
	}

	// ---- Project 1: «Сервис аренды» (open, 3 open roles for live Smart Team Builder demo) ----
	start1 := now.AddDate(0, 0, -5)
	deadline1 := now.AddDate(0, 2, 0)
	proj1ID := upsertProject(ctx, pool, authorID,
		"Сервис аренды",
		"Платформа для краткосрочной и долгосрочной аренды студенческого оборудования и инвентаря.",
		[]string{"React", "TypeScript", "Go", "PostgreSQL", "Figma", "UI/UX"},
		"open", true, start1, deadline1,
	)
	resetProjectData(ctx, pool, proj1ID)
	createRole(proj1ID, "Frontend разработчик", 20, reqSpec{"React", 4, 3}, reqSpec{"TypeScript", 3, 2}, reqSpec{"HTML/CSS", 3, 1})
	createRole(proj1ID, "Backend разработчик", 20, reqSpec{"Go", 3, 3}, reqSpec{"PostgreSQL", 3, 2}, reqSpec{"Docker", 2, 1})
	createRole(proj1ID, "UI/UX дизайнер", 15, reqSpec{"Figma", 4, 3}, reqSpec{"UI/UX", 3, 2})
	fmt.Println("✓ Project 1 'Сервис аренды' seeded (3 open roles for matching demo)")

	// ---- Project 2: «Платформа онлайн-курсов» (open, 4 roles, 2 assigned + 2 open + tasks) ----
	start2 := now.AddDate(0, 0, -10)
	deadline2 := now.AddDate(0, 3, 0)
	proj2ID := upsertProject(ctx, pool, authorID,
		"Платформа онлайн-курсов",
		"Интерактивная образовательная система с тестированием, видеолекциями и автопроверкой кода.",
		[]string{"React", "Node.js", "PostgreSQL", "QA Testing", "Docker", "Linux"},
		"open", true, start2, deadline2,
	)
	resetProjectData(ctx, pool, proj2ID)
	p2r1 := createRole(proj2ID, "Fullstack разработчик", 25, reqSpec{"React", 3, 2}, reqSpec{"Node.js", 3, 2}, reqSpec{"PostgreSQL", 3, 1})
	p2r2 := createRole(proj2ID, "QA Инженер", 15, reqSpec{"QA Testing", 3, 3}, reqSpec{"Git", 3, 1})
	p2r3 := createRole(proj2ID, "DevOps специалист", 15, reqSpec{"Docker", 3, 3}, reqSpec{"Linux", 3, 2})
	p2r4 := createRole(proj2ID, "Project Manager", 10, reqSpec{"UI/UX", 2, 2}, reqSpec{"Git", 2, 1})
	assignMember(ctx, pool, proj2ID, p2r1, userIDMap["sergey_busy"], now.AddDate(0, 0, -8))
	assignMember(ctx, pool, proj2ID, p2r3, userIDMap["daniil_devops"], now.AddDate(0, 0, -7))
	createPendingInvite(ctx, pool, p2r2, userIDMap["polina_qa"], now.Add(-6*time.Hour))
	createPendingInvite(ctx, pool, p2r4, userIDMap["alina_pm"], now.Add(-4*time.Hour))
	seedTask(ctx, pool, proj2ID, "Настроить CI/CD и Docker Compose", "Сборка контейнеров для автопроверки кода", "DONE", userIDMap["daniil_devops"], now.AddDate(0, 0, -6))
	seedTask(ctx, pool, proj2ID, "Сверстать каталог курсов и фильтры", "Карточки курсов, прогресс прохождения", "IN_PROGRESS", userIDMap["sergey_busy"], now.AddDate(0, 0, -5))
	seedTask(ctx, pool, proj2ID, "Подготовить тест-план регрессии", "Покрыть ключевые пользовательские сценарии", "TODO", 0, now.AddDate(0, 0, -3))
	fmt.Println("✓ Project 2 'Платформа онлайн-курсов' seeded (2 members, 2 open roles, 3 tasks)")

	// ---- Project 3: «Умное расписание вуза» (open, deadline in 24h + 3 members + stale pending invite for Telegram reminder demo) ----
	start3 := now.AddDate(0, -1, 0)
	deadline3 := now.Add(24 * time.Hour)
	proj3ID := upsertProject(ctx, pool, authorID,
		"Умное расписание вуза",
		"Мобильный и веб-сервис расписания занятий с уведомлениями о заменах аудиторий и свободными слотами для командных встреч.",
		[]string{"React", "Go", "PostgreSQL", "Figma", "QA Testing"},
		"open", true, start3, deadline3,
	)
	resetProjectData(ctx, pool, proj3ID)
	p3r1 := createRole(proj3ID, "Frontend разработчик", 20, reqSpec{"React", 3, 3}, reqSpec{"HTML/CSS", 3, 2})
	p3r2 := createRole(proj3ID, "Backend разработчик", 20, reqSpec{"Go", 4, 3}, reqSpec{"PostgreSQL", 3, 2})
	p3r3 := createRole(proj3ID, "UI/UX дизайнер", 15, reqSpec{"Figma", 4, 3}, reqSpec{"UI/UX", 4, 2})
	p3r4 := createRole(proj3ID, "QA Инженер", 10, reqSpec{"QA Testing", 3, 3}, reqSpec{"Git", 2, 1})
	assignMember(ctx, pool, proj3ID, p3r1, userIDMap["veronika_frontend"], now.AddDate(0, 0, -20))
	assignMember(ctx, pool, proj3ID, p3r2, userIDMap["ilya_go_hacker"], now.AddDate(0, 0, -20))
	assignMember(ctx, pool, proj3ID, p3r3, userIDMap["olesya_figma_pro"], now.AddDate(0, 0, -19))
	// Pending invite older than 24h so scheduled Telegram invite reminder picks it up!
	createPendingInvite(ctx, pool, p3r4, userIDMap["valeria_tester"], now.Add(-30*time.Hour))
	seedTask(ctx, pool, proj3ID, "Парсер расписания факультетов", "Импорт таблиц расписания в PostgreSQL", "DONE", userIDMap["ilya_go_hacker"], now.AddDate(0, 0, -18))
	seedTask(ctx, pool, proj3ID, "Макет мобильной сетки расписания", "Светлая и тёмная тема в Figma", "DONE", userIDMap["olesya_figma_pro"], now.AddDate(0, 0, -17))
	seedTask(ctx, pool, proj3ID, "Календарь замен и фильтры групп", "Отображение актуальных аудиторий", "DONE", userIDMap["veronika_frontend"], now.AddDate(0, 0, -12))
	seedTask(ctx, pool, proj3ID, "Финальное тестирование перед сдачей", "Проверка на мобильных экранах", "IN_PROGRESS", userIDMap["veronika_frontend"], now.AddDate(0, 0, -2))
	fmt.Println("✓ Project 3 'Умное расписание вуза' seeded (3 members, deadline in 24h, stale invite)")

	// ---- Project 4: «Студенческий маркетплейс конспектов» (open & OVERDUE for Curator Dashboard demo!) ----
	start4 := now.AddDate(0, -2, 0)
	deadline4 := now.AddDate(0, 0, -5) // 5 days overdue
	proj4ID := upsertProject(ctx, pool, authorID,
		"Студенческий маркетплейс конспектов",
		"База проверенных конспектов, шпаргалок и лабораторных гайдов с рейтингом качества и поиском по дисциплинам.",
		[]string{"Vue.js", "Python", "Django", "PostgreSQL", "Docker"},
		"open", true, start4, deadline4,
	)
	resetProjectData(ctx, pool, proj4ID)
	p4r1 := createRole(proj4ID, "Frontend разработчик (Vue)", 20, reqSpec{"Vue.js", 4, 3}, reqSpec{"Tailwind CSS", 3, 2})
	p4r2 := createRole(proj4ID, "Backend разработчик (Python)", 20, reqSpec{"Python", 4, 3}, reqSpec{"Django", 4, 2}, reqSpec{"PostgreSQL", 3, 1})
	p4r3 := createRole(proj4ID, "DevOps специалист", 15, reqSpec{"Docker", 3, 3}, reqSpec{"Linux", 3, 2})
	assignMember(ctx, pool, proj4ID, p4r1, userIDMap["anastasia_vue_dev"], now.AddDate(0, -1, -15))
	assignMember(ctx, pool, proj4ID, p4r2, userIDMap["egor_python_dev"], now.AddDate(0, -1, -15))
	assignMember(ctx, pool, proj4ID, p4r3, userIDMap["roman_docker_fan"], now.AddDate(0, -1, -14))
	seedTask(ctx, pool, proj4ID, "Верстка каталога конспектов", "Карточки предметов и теги", "DONE", userIDMap["anastasia_vue_dev"], now.AddDate(0, -1, -10))
	seedTask(ctx, pool, proj4ID, "Страница предпросмотра PDF", "Адаптивный просмотр на телефоне", "DONE", userIDMap["anastasia_vue_dev"], now.AddDate(0, -1, -5))
	seedTask(ctx, pool, proj4ID, "Деплой контейнеров и бэкап БД", "Docker + cron бэкап PostgreSQL", "DONE", userIDMap["roman_docker_fan"], now.AddDate(0, -1, -3))
	seedTask(ctx, pool, proj4ID, "API модерации и рейтинга конспектов", "Эндпоинты жалоб и оценок", "IN_PROGRESS", userIDMap["egor_python_dev"], now.AddDate(0, 0, -14))
	seedTask(ctx, pool, proj4ID, "Полнотекстовый поиск по дисциплинам", "Индексы PostgreSQL + Django ORM", "TODO", userIDMap["egor_python_dev"], now.AddDate(0, 0, -10))
	fmt.Println("✓ Project 4 'Студенческий маркетплейс конспектов' seeded (3 members, overdue for Curator Dashboard)")

	// ---- Project 5: «AI-ассистент для подготовки к экзаменам» (COMPLETED with full Peer Reviews & Track Record!) ----
	start5 := now.AddDate(0, -3, 0)
	deadline5 := now.AddDate(0, 0, -14)
	proj5ID := upsertProject(ctx, pool, authorID,
		"AI-ассистент для подготовки к экзаменам",
		"Интерактивный тренажёр билетов с генерацией карточек повторения, разбором ошибок и статистикой готовности к сессии.",
		[]string{"React", "Node.js", "Express", "PostgreSQL", "Figma"},
		"completed", false, start5, deadline5,
	)
	resetProjectData(ctx, pool, proj5ID)
	p5r1 := createRole(proj5ID, "Fullstack разработчик", 25, reqSpec{"React", 4, 3}, reqSpec{"Node.js", 4, 2})
	p5r2 := createRole(proj5ID, "Backend разработчик (Node.js)", 20, reqSpec{"Node.js", 4, 3}, reqSpec{"Express", 4, 2}, reqSpec{"PostgreSQL", 3, 2})
	p5r3 := createRole(proj5ID, "UI/UX дизайнер", 15, reqSpec{"Figma", 4, 3}, reqSpec{"UI/UX", 3, 2})
	assignMember(ctx, pool, proj5ID, p5r1, userIDMap["nikita_fullstack"], now.AddDate(0, -2, -25))
	assignMember(ctx, pool, proj5ID, p5r2, userIDMap["denis_node_dev"], now.AddDate(0, -2, -25))
	assignMember(ctx, pool, proj5ID, p5r3, userIDMap["artem_designer_mid"], now.AddDate(0, -2, -24))
	seedTask(ctx, pool, proj5ID, "Режим карточек и интервального повторения", "Алгоритм повторения сложных вопросов", "DONE", userIDMap["nikita_fullstack"], now.AddDate(0, -2, -10))
	seedTask(ctx, pool, proj5ID, "REST API банков билетов и статистики", "Express + PostgreSQL миграции", "DONE", userIDMap["denis_node_dev"], now.AddDate(0, -2, -8))
	seedTask(ctx, pool, proj5ID, "Дизайн-система тренажёра", "Компоненты прогресса и карточки", "DONE", userIDMap["artem_designer_mid"], now.AddDate(0, -2, -15))
	seedPeerReview(ctx, pool, proj5ID, userIDMap["nikita_fullstack"], userIDMap["denis_node_dev"], 5, 5, 5, 5, "Отличный чистый API, все задачи закрыты раньше дедлайна!")
	seedPeerReview(ctx, pool, proj5ID, userIDMap["nikita_fullstack"], userIDMap["artem_designer_mid"], 4, 5, 5, 5, "Удобный и понятный интерфейс, быстро вносил правки.")
	seedPeerReview(ctx, pool, proj5ID, userIDMap["denis_node_dev"], userIDMap["nikita_fullstack"], 5, 4, 5, 5, "Сильный fullstack, вытянул интеграцию фронтенда и бэкенда.")
	seedPeerReview(ctx, pool, proj5ID, userIDMap["denis_node_dev"], userIDMap["artem_designer_mid"], 4, 4, 5, 4, "Хорошие прототипы в Figma, комфортная коммуникация.")
	seedPeerReview(ctx, pool, proj5ID, userIDMap["artem_designer_mid"], userIDMap["nikita_fullstack"], 5, 5, 5, 5, "Вёрстка точь-в-точь по макетам, приятно работать в команде.")
	seedPeerReview(ctx, pool, proj5ID, userIDMap["artem_designer_mid"], userIDMap["denis_node_dev"], 5, 5, 4, 5, "Стабильный бэкенд, ни одного падения на демо.")
	fmt.Println("✓ Project 5 'AI-ассистент для подготовки к экзаменам' seeded (completed, 3 members, 6 peer reviews)")

	// ---- Project 6: «Трекер привычек и спорт-челленджей» (open, 2 assigned incl. sergey_busy -> 2 active projects!) ----
	start6 := now.AddDate(0, 0, -4)
	deadline6 := now.AddDate(0, 1, 15)
	proj6ID := upsertProject(ctx, pool, authorID,
		"Трекер привычек и спорт-челленджей",
		"Командные челленджи для студентов: ежедневные отметки, таблица лидеров факультетов и бейджи достижений.",
		[]string{"React", "TypeScript", "Python", "QA Testing", "Figma"},
		"open", true, start6, deadline6,
	)
	resetProjectData(ctx, pool, proj6ID)
	p6r1 := createRole(proj6ID, "Frontend разработчик", 20, reqSpec{"React", 4, 3}, reqSpec{"TypeScript", 3, 2})
	p6r2 := createRole(proj6ID, "Backend разработчик", 20, reqSpec{"Python", 3, 3}, reqSpec{"PostgreSQL", 3, 2})
	p6r3 := createRole(proj6ID, "QA Инженер", 15, reqSpec{"QA Testing", 4, 3}, reqSpec{"Git", 3, 1})
	// sergey_busy is now in 2 active projects (Project 2 + Project 6) -> automatically filtered out in candidate matching!
	assignMember(ctx, pool, proj6ID, p6r1, userIDMap["sergey_busy"], now.AddDate(0, 0, -3))
	assignMember(ctx, pool, proj6ID, p6r3, userIDMap["polina_qa"], now.AddDate(0, 0, -2))
	createPendingInvite(ctx, pool, p6r2, userIDMap["egor_python_dev"], now.Add(-12*time.Hour))
	seedTask(ctx, pool, proj6ID, "Лента челленджей и календарь серий", "Подсчёт streak-дней", "IN_PROGRESS", userIDMap["sergey_busy"], now.AddDate(0, 0, -2))
	seedTask(ctx, pool, proj6ID, "Чек-лист тестирования уведомлений", "Сценарии начисления бейджей", "DONE", userIDMap["polina_qa"], now.AddDate(0, 0, -1))
	fmt.Println("✓ Project 6 'Трекер привычек и спорт-челленджей' seeded (2 members incl. sergey_busy in 2 active projects)")

	fmt.Println("\n🎉 Database successfully seeded with 18 skills, 29 users and 6 projects (teams, tasks, invites, peer reviews)!")
	fmt.Println("👉 Author login:  author@edumatch.ru / password123")
	fmt.Println("👉 Curator login: curator@edumatch.ru / password123")
	fmt.Println("👉 Student login: ivan.react@edumatch.ru / password123")
}

func upsertProject(ctx context.Context, pool *pgxpool.Pool, ownerID int64, title, description string, skills []string, status string, isOpen bool, startDate, deadline time.Time) int64 {
	now := time.Now().UTC()
	var id int64
	err := pool.QueryRow(ctx, `SELECT id FROM projects WHERE title = $1 AND deleted_at IS NULL ORDER BY id ASC LIMIT 1`, title).Scan(&id)
	if err == nil && id > 0 {
		_, err = pool.Exec(ctx, `
			UPDATE projects
			SET owner_id = $1, description = $2, skills_required = $3, status = $4, is_open = $5,
			    start_date = $6, deadline = $7, end_date = $7, updated_at = $8
			WHERE id = $9
		`, ownerID, description, skills, status, isOpen, startDate, deadline, now, id)
		if err != nil {
			log.Fatalf("failed to update project %s: %v", title, err)
		}
		return id
	}

	err = pool.QueryRow(ctx, `
		INSERT INTO projects (owner_id, title, description, skills_required, is_open, status, start_date, deadline, end_date, created_at, updated_at)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $8, $9, $9)
		RETURNING id
	`, ownerID, title, description, skills, isOpen, status, startDate, deadline, now).Scan(&id)
	if err != nil {
		log.Fatalf("failed to insert project %s: %v", title, err)
	}
	return id
}

func resetProjectData(ctx context.Context, pool *pgxpool.Pool, projectID int64) {
	_, _ = pool.Exec(ctx, `DELETE FROM peer_reviews WHERE project_id = $1`, projectID)
	_, _ = pool.Exec(ctx, `DELETE FROM team_members WHERE project_id = $1`, projectID)
	_, _ = pool.Exec(ctx, `DELETE FROM members WHERE project_id = $1`, projectID)
	_, _ = pool.Exec(ctx, `DELETE FROM tasks WHERE project_id = $1`, projectID)
	_, _ = pool.Exec(ctx, `DELETE FROM project_roles WHERE project_id = $1`, projectID)
}

func assignMember(ctx context.Context, pool *pgxpool.Pool, projectID, roleID, userID int64, joinedAt time.Time) {
	if userID == 0 {
		return
	}
	_, err := pool.Exec(ctx, `
		INSERT INTO team_members (project_id, role_id, user_id, joined_at)
		VALUES ($1, $2, $3, $4)
		ON CONFLICT (project_id, role_id) DO UPDATE SET user_id = EXCLUDED.user_id, joined_at = EXCLUDED.joined_at
	`, projectID, roleID, userID, joinedAt)
	if err != nil {
		log.Printf("failed to assign team member uid=%d to proj=%d: %v", userID, projectID, err)
	}
	_, _ = pool.Exec(ctx, `
		INSERT INTO members (project_id, user_id, joined_at)
		SELECT $1, $2, $3
		WHERE NOT EXISTS (SELECT 1 FROM members WHERE project_id = $1 AND user_id = $2 AND deleted_at IS NULL)
	`, projectID, userID, joinedAt)
}

func createPendingInvite(ctx context.Context, pool *pgxpool.Pool, roleID, userID int64, createdAt time.Time) {
	if userID == 0 {
		return
	}
	_, err := pool.Exec(ctx, `
		INSERT INTO invites (role_id, user_id, direction, status, created_at)
		VALUES ($1, $2, 'invite', 'pending', $3)
	`, roleID, userID, createdAt)
	if err != nil {
		log.Printf("failed to seed invite role=%d user=%d: %v", roleID, userID, err)
	}
}

func seedTask(ctx context.Context, pool *pgxpool.Pool, projectID int64, title, description, status string, assignedTo int64, createdAt time.Time) {
	var assigned *int64
	if assignedTo > 0 {
		assigned = &assignedTo
	}
	_, err := pool.Exec(ctx, `
		INSERT INTO tasks (project_id, title, description, status, assigned_to, created_at, updated_at)
		VALUES ($1, $2, $3, $4, $5, $6, $6)
	`, projectID, title, description, status, assigned, createdAt)
	if err != nil {
		log.Printf("failed to seed task %s: %v", title, err)
	}
}

func seedPeerReview(ctx context.Context, pool *pgxpool.Pool, projectID, authorID, targetID int64, contrib, deadlines, comm, quality int, comment string) {
	if authorID == 0 || targetID == 0 || authorID == targetID {
		return
	}
	_, err := pool.Exec(ctx, `
		INSERT INTO peer_reviews (project_id, author_id, target_id, contribution, deadlines, communication, quality, comment, created_at)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, NOW())
		ON CONFLICT (project_id, author_id, target_id) DO NOTHING
	`, projectID, authorID, targetID, contrib, deadlines, comm, quality, comment)
	if err != nil {
		log.Printf("failed to seed peer review: %v", err)
	}
}

func insertReq(ctx context.Context, pool *pgxpool.Pool, roleID, skillID int64, minLevel, weight int) {
	_, err := pool.Exec(ctx, `
		INSERT INTO role_requirements (role_id, skill_id, min_level, weight)
		VALUES ($1, $2, $3, $4)
		ON CONFLICT (role_id, skill_id) DO UPDATE SET
			min_level = EXCLUDED.min_level,
			weight = EXCLUDED.weight
	`, roleID, skillID, minLevel, weight)
	if err != nil {
		log.Printf("failed to insert req for role %d, skill %d: %v", roleID, skillID, err)
	}
}

