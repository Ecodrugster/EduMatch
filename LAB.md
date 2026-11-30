# Лабораторная работа: Smart Team Builder (EduMatch)

Модуль интеллектуального подбора кандидатов, сборки сбалансированных команд и взаимной оценки участников (`peer review`) с автоматическим подтверждением навыков для платформы **EduMatch**.

**Стек проекта:** Go (Gin) + PostgreSQL (`pgxpool`) + React 18 / TypeScript / Tailwind CSS / React Query + Node.js (`node:test`) для модульных тестов алгоритмов.

---

## Что сделано

### Задание 1. Модель данных и Seed-данные
- **Миграция:** `backend/internal/migrations/005_smart_team_builder.up.sql` (и откат `005_smart_team_builder.down.sql`).
- Созданы таблицы: `skills`, `user_skills` (с `level`, `evidence_type`, `evidence_url`, `verified`), `user_availability`, `project_roles`, `role_requirements`, `invites`, `team_members`, `peer_reviews`, а также поля `projects.status`, `projects.deadline`, `users.avg_peer_score`.
- Ограничения целостности на уровне БД: `CHECK (author_id <> target_id)`, `UNIQUE(project_id, author_id, target_id)`, `UNIQUE(project_id, role_id)`, `UNIQUE(project_id, user_id)`.
- **Seed-скрипт:** `backend/cmd/seed/main.go` (запуск одной командой `npm run seed`):
  - 18 навыков (`React`, `TypeScript`, `Go`, `PostgreSQL`, `Figma`, `UI/UX`, `Docker`, `QA Testing` и др.);
  - 28 студентов + демо-автор (`author@edumatch.ru` / `password123`) с разными уровнями, часами доступности, подтверждёнными и неподтверждёнными навыками (включая пару для сравнения: `ivan_frontend_star` с подтверждённым React 5/5 и `daria_unverified_pro` с неподтверждённым React 5/5);
  - 2 проекта с ролями и требованиями: **«Сервис аренды»** (3 роли: Frontend, Backend, UI/UX) и **«Платформа онлайн-курсов»** (4 роли: Fullstack, QA, DevOps, PM).

### Задание 2. Алгоритм оценки кандидата (`scoreCandidate`)
- Реализован в `matching/scoreCandidate.js` и на Go в `backend/internal/service/smart_matching_service.go`.
- Формула:
  $$\text{score} = 0.6 \cdot S_{\text{skills}} + 0.2 \cdot S_{\text{time}} + 0.2 \cdot S_{\text{reliability}}$$
  - Подтверждённый навык (`verified = true`) учитывается с коэффициентом `1.0`, неподтверждённый — `0.6`.
  - Новичок без отзывов получает `S_reliability = 0.6`.
  - Отсекаются кандидаты со `score < 40` и студенты, уже участвующие в 2+ активных проектах.
  - Возвращает процент (`score`), разбивку по трём компонентам (`parts`) и список причин (`+`, `~`, `−`).

### Задание 3. Сборщик вариантов команды (`buildTeams`)
- Реализован в `matching/buildTeams.js` и в `SmartMatchingService.BuildTeamVariants`.
- Берёт топ-4 кандидатов на каждую роль, перебирает комбинации без повторения одного студента на двух ролях.
- Формула оценки команды со штрафом за «слабое звено»:
  $$\text{teamScore} = 0.7 \cdot \text{avg}(\text{score}) + 0.3 \cdot \min(\text{score})$$
- Возвращает до 3 лучших вариантов. Если для роли нет подходящих кандидатов, возвращает понятное сообщение: `Роль «X» не закрыта`.

### Задание 4. REST API
Реализовано в `backend/internal/delivery/smart_matching_handler.go` и зарегистрировано под `/api`:
- `POST /api/projects` — создание проекта с ролями и требованиями к навыкам
- `GET /api/roles/:id/candidates` — рейтинг кандидатов с `score`, `parts` и `reasons` (поддерживает кастомные веса `?wSkills=&wTime=&wRel=`)
- `GET /api/projects/:id/team-variants` — 3 варианта команды с `teamScore`
- `POST /api/roles/:id/invites` — приглашение (`invite`) или отклик (`apply`)
- `POST /api/invites/:id/accept` — принятие приглашения, запись в `team_members`, закрытие остальных pending-приглашений на роль
- `GET /api/invites/my` — список входящих приглашений текущего студента
- `POST /api/projects/:id/complete` — завершение проекта и открытие этапа peer review
- `POST /api/projects/:id/peer-reviews` — сохранение оценки (защищено от самооценки, чужих команд и дублей)
- `GET /api/users/:id/profile` — профиль студента: навыки с подтверждением, трек-рекорд проектов, средний рейтинг

### Задание 5. Peer Review и автоматическое подтверждение навыков
Реализовано в `backend/internal/repository/postgres_smart_matching_repo.go` (`CreatePeerReview`, `RecalculatePeerReviews`):
- Проверка принадлежности обоих пользователей к `team_members` проекта и запрет самооценки.
- Пересчёт `users.avg_peer_score` по всем оценкам пользователя.
- Если средняя оценка по критерию `quality >= 4.0`, все требуемые навыки его роли получают `verified = true` и `evidence_type = 'peer_review'`.
- Если требуемый уровень роли выше текущего уровня навыка студента, уровень повышается на `+1` (не выше требуемого).
- В профиле автоматически формируется трек-рекорд завершённых проектов (`project_title`, `role_title`, `avg_quality`, `review_count`).

### Задание 6. Пользовательский интерфейс
- **Создание проекта с ролями:** `frontend/src/components/ProjectModal.tsx`
- **Рейтинг кандидатов + настройка весов:** `frontend/src/components/RoleCandidatesTab.tsx`
- **3 варианта команды + «Пригласить всех»:** `frontend/src/components/TeamVariantsTab.tsx`
- **Профиль, подтверждённые навыки, трек-рекорд и входящие приглашения:** `frontend/src/pages/ProfilePage.tsx`
- **Форма Peer Review (4 шкалы) и завершение проекта:** `frontend/src/components/PeerReviewTab.tsx`

### Дополнительное задание (выполнено)
- **Настройка весов формулы автором проекта:** в `RoleCandidatesTab.tsx`, `smart_matching_handler.go`, `smart_matching_service.go` и `matching/scoreCandidate.js` добавлены пресеты («Стандарт 60/20/20», «Дедлайн 20/60/20», «Надёжность 40/20/40») и слайдеры весов с пересчётом рейтинга на лету.

---

## Как запустить

### 1. Применить миграции БД
Убедитесь, что PostgreSQL запущен и в `backend/.env` указан `POSTGRES_DSN`, затем выполните:
```bash
cd backend
go run ./cmd/migrate/main.go
```
*(или примените SQL-скрипт `backend/internal/migrations/005_smart_team_builder.up.sql` напрямую через `psql`)*

### 2. Загрузить seed-данные одной командой
Из корня репозитория:
```bash
npm run seed
```
Команда создаст 18 навыков, 28 студентов, автора `author@edumatch.ru` (пароль `password123`) и 2 проекта с ролями.

### 3. Запустить бэкенд и фронтенд
**Бэкенд (Go):**
```bash
cd backend
go run ./cmd/api/main.go
```
**Фронтенд (Vite + React):**
```bash
cd frontend
npm install
npm run dev
```

### 4. Запустить автотесты алгоритмов
```bash
npm test
```
Запускает 9 unit-тестов (`matching/scoreCandidate.test.js` — 5 тестов, `matching/buildTeams.test.js` — 4 теста).

---

## Демо-сценарий по шагам

1. **Вход автора и создание проекта:**
   - Войдите под автором: `author@edumatch.ru` / `password123`.
   - Нажмите **«Создать проект»**, задайте название **«Сервис аренды»** и роли: `Frontend разработчик` (React 4/5, TypeScript 3/5), `Backend разработчик` (Go 3/5, PostgreSQL 3/5), `UI/UX дизайнер` (Figma 4/5, UI/UX 3/5). *(Либо откройте уже предзагруженный seed-проект «Сервис аренды»).*
2. **Рейтинг кандидатов и объяснение причин:**
   - Откройте вкладку **«Кандидаты на роли»** → роль `Frontend разработчик`.
   - Сравните 1-го и 2-го кандидатов (`ivan_frontend_star` vs `daria_unverified_pro`): у обоих React 5/5 и 25 ч/нед, но у Ивана навыки подтверждены (`+ React 5/5, подтверждён`, зелёный бейдж), а у Дарьи — нет (`~ React 5/5, не подтверждён`, жёлтый бейдж, коэффициент `0.6`).
   - *(Доп. задание)* Переключите пресет весов на **«Дедлайн (20/60/20)»** и покажите, как меняется порядок кандидатов в пользу студентов с большим количеством свободных часов (`elena_newbie` 35 ч/нед).
3. **Сбалансированные варианты команды:**
   - Откройте вкладку **«Сборка команды (3 варианта)»**.
   - Покажите 3 карточки вариантов с `teamScore`, `Средний` и `Слабое звено` (`0.7 * avg + 0.3 * min`). Убедитесь, что ни один студент не повторяется на двух ролях.
4. **Приглашение, принятие и завершение проекта:**
   - Нажмите **«Пригласить всех в проект»** на варианте #1 (или пригласите конкретного студента, например `daria.dev@edumatch.ru` на роль Frontend, и второго участника на Backend).
   - Войдите под приглашёнными студентами (пароль `password123`), откройте **«Мой Профиль»** → блок **«Приглашения и отклики на роли»** → нажмите **«Принять приглашение»**.
   - Вернитесь под автором на страницу проекта → вкладка **«Peer Review»** → нажмите **«Завершить проект и открыть Peer Review»**.
5. **Взаимная оценка (Peer Review):**
   - Под участником команды откройте вкладку **«Peer Review»**, выберите коллегу по команде (себя оценить нельзя) и выставьте оценки по 4 шкалам (с `Качество >= 4`).
6. **Подтверждение навыков и рост `score`:**
   - Откройте профиль оценённого студента (`GET /api/users/:id/profile` или страница **«Мой Профиль»**): навыки роли получили значок **«✓ Peer Review»** (`verified = true`), а внизу появился трек-рекорд завершённого проекта.
   - Откройте подбор кандидатов в новом проекте с той же ролью — `score` студента вырос благодаря подтверждённым навыкам и обновлённому `avgPeerScore`.

---

## Критерии приёмки

- [x] Seed-данные загружаются одной командой (`npm run seed`)
- [x] Оценка кандидата возвращает процент и объяснение (`score`, `parts`, `reasons`)
- [x] Подтверждённый навык даёт больший `score`, чем такой же неподтверждённый
- [x] Варианты команды не содержат повторяющихся студентов, незакрытая роль обрабатывается (`Роль «X» не закрыта`)
- [x] Peer review защищён от самооценки и оценки чужих команд
- [x] После peer review навыки подтверждаются, и это меняет результат подбора
- [x] Написаны тесты на `scoreCandidate` и `buildTeams` (5 + 4 = 9 тестов, все проходят)
- [x] Дополнительное задание: настройка весов формулы автором проекта
