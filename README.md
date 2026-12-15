# EduMatch

**EduMatch** — платформа для поиска студентов в учебные и стартап-проекты, интеллектуального подбора кандидатов, автоматической сборки сбалансированных команд, взаимного подтверждения навыков (`peer review`) и управления приглашениями через **Telegram-бота**.

---

## Архитектура и основные модули

### 1. Базовый функционал (MVP)
- **Аутентификация и роли (RBAC):** JWT (access + refresh токены), роли `student` (студент), `author` (автор проекта), `curator` / `admin` (куратор / администратор).
- **Профиль студента:** биография, аватар, ссылка на портфолио/GitHub, часы доступности в неделю, навыки с уровнями 1–5 и подтверждением (`none`, `github`, `portfolio`, `certificate`, `peer_review`), трек-рекорд завершённых проектов.
- **Проекты (CRUD + поиск и фильтры):** создание, редактирование, удаление, поиск по названию/описанию, фильтр по навыкам и статусу (`open` / `completed`).
- **Командное пространство:** Kanban-доска задач, документы проекта, чат в реальном времени (WebSocket), внутрисайтовые уведомления.
- **Кабинет куратора (`/curator`):** мониторинг всех проектов, просроченных дедлайнов и задач, неактивных участников, полноты peer review и общего журнала доставки Telegram.
- **Адаптивный интерфейс:** мобильное меню в `Header` и адаптивная сетка для смартфонов и десктопов.

### 2. Лабораторный модуль — «Умный подбор и сборка команд»
- **Алгоритм оценки кандидата (`scoreCandidate`):**
  $$\text{score} = w_{\text{skills}} \cdot S_{\text{skills}} + w_{\text{time}} \cdot S_{\text{time}} + w_{\text{rel}} \cdot S_{\text{reliability}}$$
  - По умолчанию веса `0.6 / 0.2 / 0.2` (настраиваются в конфиге и прямо в UI через пресеты и слайдеры).
  - Подтверждённый навык (`verified = true`) весит `1.0`, неподтверждённый — `0.6`.
  - Новичок без отзывов получает `S_reliability = 0.6`.
  - Отсечение кандидатов с `score < 40` или с `>= 2` активными проектами.
  - Подробный список причин оценки (`+` зелёным, `~` жёлтым, `−` красным).
- **Сборщик вариантов команды (`buildTeams`):**
  - Топ-4 кандидата на каждую роль, перебор без дублирования одного студента на разных ролях.
  - Оценка команды со штрафом за слабое звено: `teamScore = 0.7 * avg(score) + 0.3 * min(score)`.
  - До 3 лучших вариантов; если для роли нет кандидатов — понятное сообщение `Роль «X» не закрыта`.
- **Peer Review и автоподтверждение навыков:**
  - Защита от самооценки, оценки чужих команд и повторных отзывов (проверка в коде + `CHECK` / `UNIQUE` в PostgreSQL).
  - При средней оценке качества `>= 4.0` требуемые навыки роли автоматически получают `verified = true`, `evidence_type = 'peer_review'`, а уровень растёт на `+1` (до требуемого), что сразу повышает `score` кандидата в новых подборах.

### 3. Индивидуальный модуль — «Telegram-бот приглашений и уведомлений»
- **Одноразовая ссылка привязки:** `POST /api/telegram/link` генерирует криптостойкий одноразовый токен (`TTL` настраивается, по умолчанию 15 мин) и ссылку `https://t.me/<BOT>?start=<token>`. Повторное использование и просроченные токены блокируются.
- **Приглашения с inline-кнопками:** при отправке приглашения студент получает сообщение в Telegram с кнопками **`✅ Принять`** / **`❌ Отказаться`**. Нажатие меняет статус приглашения на сайте и зачисляет студента в `team_members`.
- **Уведомление автора:** при ответе студента (в Telegram или на сайте) автор проекта получает уведомление в Telegram и на сайте.
- **Команды бота:** `/projects`, `/invites`, `/on`, `/off`, `/start <token>`, `/help`.
- **Планировщик напоминаний:** фоновый воркер проверяет приближающиеся дедлайны проектов и приглашения без ответа (с дедупликацией по `event_key`).
- **Журнал доставки и ретраи:** все отправки фиксируются в таблице `telegram_notification_logs` (`pending`, `sent`, `failed`, `skipped`, количество попыток, текст ошибки); неудавшиеся отправки автоматически повторяются с экспоненциальной задержкой, а также могут быть повторены вручную кнопкой в UI.

---

## Технологический стек

| Слой | Технологии |
|---|---|
| **Backend** | Go 1.25, Gin, pgx/v5 (PostgreSQL), go-redis (опционально), JWT (`golang-jwt/jwt/v5`), WebSockets, Swagger |
| **Frontend** | React 18, TypeScript, Vite, Tailwind CSS, React Router, TanStack React Query, Axios, Lucide Icons |
| **База данных** | PostgreSQL (миграции `001`–`006` + `cmd/migrate` + `cmd/seed`) |
| **Тестирование** | Node.js `node:test` (`matching/*.test.js`) + Go `testing` (`backend/internal/service/*_test.go`) |
| **Развёртывание** | Linux VPS (`systemd` / `pm2` + `nginx`), Docker, Render + Vercel |

---

## Структура слоёв (Clean Architecture + SOLID)

```text
EduMatch/
├── backend/
│   ├── cmd/
│   │   ├── api/main.go               # Точка входа HTTP/WS сервера и воркеров Telegram
│   │   ├── migrate/main.go           # Применение SQL-миграций (001–006)
│   │   └── seed/main.go              # Загрузка тестовых данных (18 навыков, 29 юзеров, 2 проекта)
│   ├── config/config.go              # Конфигурация из .env (без магических чисел)
│   └── internal/
│       ├── domain/                   # Модели и DTO
│       ├── repository/               # Интерфейсы и PostgreSQL-реализации
│       ├── service/                  # Бизнес-логика (SmartMatchingService, TelegramService, UserService...)
│       ├── delivery/                 # HTTP-хэндлеры, RBAC middleware, WebSockets
│       ├── infra/                    # Postgres, Redis, HTTPTelegramClient (интерфейс TelegramBotClient)
│       └── migrations/               # SQL-миграции up/down (001–006)
├── matching/                         # JS-реализация и unit-тесты scoreCandidate и buildTeams
├── frontend/src/                     # React SPA (pages, components, api, context)
├── deploy/                           # Конфиги для Linux VPS (systemd, pm2, nginx)
├── .env.example                      # Шаблон переменных окружения (секреты не хранятся в git)
└── LAB.md                            # Отчёт по лабораторной работе
```

---

## Установка и запуск (локально)

### 1. Настройка переменных окружения
Скопируйте шаблон и укажите свои доступы к PostgreSQL, JWT-секреты и токен Telegram-бота (от `@BotFather`):
```bash
cp .env.example backend/.env
```

Основные переменные окружения (полный список — в [`.env.example`](.env.example)):

| Переменная | Назначение | Значение по умолчанию |
|---|---|---|
| `PORT` / `SERVER_PORT` | Порт HTTP-сервера | `8080` |
| `DATABASE_URL` / `POSTGRES_DSN` | Строка подключения PostgreSQL | `postgres://...` |
| `JWT_SECRET` / `REFRESH_SECRET` | Секреты подписи JWT-токенов | *(задаётся в `.env`)* |
| `APP_PUBLIC_URL` | Публичный URL фронтенда (для ссылок в Telegram) | `http://localhost:5173` |
| `MATCH_WEIGHT_SKILLS` / `TIME` / `RELIABILITY` | Веса формулы подбора | `0.6` / `0.2` / `0.2` |
| `MATCH_MIN_SCORE_CUTOFF` / `MATCH_MAX_ACTIVE_PROJECTS` | Порог отсечения кандидатов | `40` / `2` |
| `TELEGRAM_BOT_TOKEN` | Токен бота от `@BotFather` | *(пусто = режим симулятора)* |
| `TELEGRAM_BOT_USERNAME` | Username бота без `@` | `EduMatchNotifyBot` |
| `TELEGRAM_WEBHOOK_SECRET` | Секрет заголовка webhook | *(опционально)* |
| `TELEGRAM_REMINDER_INTERVAL_MINUTES` | Интервал планировщика напоминаний | `15` |
| `TELEGRAM_DEADLINE_REMINDER_HOURS` | За сколько часов напоминать о дедлайне | `48` |
| `TELEGRAM_INVITE_REMINDER_HOURS` | Через сколько часов напоминать об инвайте без ответа | `24` |
| `TELEGRAM_MAX_RETRY_ATTEMPTS` | Макс. число повторов при ошибке доставки | `3` |

### 2. Миграции и загрузка seed-данных
```bash
npm run migrate
npm run seed
```
Тестовые аккаунты (пароль у всех — **`password123`**):
- **Автор проекта (`author`):** `author@edumatch.ru`
- **Куратор (`curator`):** `curator@edumatch.ru`
- **Студент с подтверждёнными навыками (`student`):** `ivan.react@edumatch.ru`
- **Студент с неподтверждёнными навыками (`student`):** `daria.dev@edumatch.ru`
- **Backend Lead (`student`):** `mikhail.go@edumatch.ru`
- **UI/UX Дизайнер (`student`):** `sofia.design@edumatch.ru`

### 3. Запуск приложения
```bash
# Вариант 1 (Linux — одной командой):
chmod +x start.sh && ./start.sh

# Вариант 2 (в двух терминалах):
cd backend && go run ./cmd/api/main.go
cd frontend && npm install && npm run dev
```

### 4. Запуск автотестов (20 модульных тестов одной командой)
```bash
npm test
```
Запускает 9 тестов алгоритмов на Node.js (`matching/*.test.js`) и 11 Go-тестов бизнес-логики (`SmartMatchingService`, `TelegramService`, `ProjectService`).

---

## Описание API

Интерактивная документация Swagger также доступна на работающем бэкенде по адресу `/swagger/index.html`.

### Аутентификация и профиль
| Метод | Путь | Описание | Доступ |
|---|---|---|---|
| `POST` | `/auth/signup` | Регистрация (`username`, `email`, `password`, `role`, `portfolio_url`) | Публичный |
| `POST` | `/auth/login` | Вход, выдача `access_token` и `refresh_token` | Публичный |
| `POST` | `/auth/refresh` | Обновление `access_token` | Публичный |
| `GET` | `/protected/profile` | Текущий профиль пользователя | Авторизованный |
| `PATCH` | `/protected/profile` | Обновление `bio`, `skills`, `portfolio_url` | Авторизованный |
| `POST` | `/protected/profile/avatar` | Загрузка аватара | Авторизованный |
| `GET` | `/api/users/:id/profile` | Расширенный профиль: навыки (1–5, подтверждение), часы, трек-рекорд | Публичный / Авторизованный |
| `POST` | `/api/users/me/skills` | Добавить/обновить структурированный навык (уровень 1–5 + evidence) | Авторизованный |
| `DELETE` | `/api/users/me/skills/:skillId` | Удалить навык из профиля | Авторизованный |
| `PATCH` | `/api/users/me/availability` | Обновить доступность (`hours_per_week`) и `portfolio_url` | Авторизованный |

### Проекты, роли, подбор и Peer Review
| Метод | Путь | Описание | Доступ |
|---|---|---|---|
| `GET` | `/protected/projects` | Список проектов с поиском `?title=`, фильтром `?skills=` и `?status=` | Авторизованный |
| `GET` | `/protected/projects/my` | Проекты, где пользователь автор или участник | Авторизованный |
| `POST` | `/api/projects` | Создать проект с ролями и требованиями к навыкам | Авторизованный |
| `GET` | `/protected/projects/:id` | Получить проект по ID | Авторизованный |
| `PATCH` | `/protected/projects/:id` | Редактировать проект | Автор / Куратор |
| `DELETE` | `/protected/projects/:id` | Удалить проект (soft delete) | Автор / Куратор |
| `GET` | `/api/skills` | Справочник всех навыков | Публичный |
| `GET` | `/api/projects/:id/roles` | Роли проекта и требования | Авторизованный |
| `GET` | `/api/roles/:id/candidates` | Рейтинг кандидатов с `score`, `parts`, `reasons` (`?wSkills=&wTime=&wRel=`) | Авторизованный |
| `GET` | `/api/projects/:id/team-variants` | 3 варианта сбалансированной команды с `teamScore` | Авторизованный |
| `POST` | `/api/roles/:id/invites` | Пригласить студента (`invite`) или подать отклик (`apply`) + отправка в Telegram | Авторизованный |
| `GET` | `/api/invites/my` | Входящие приглашения текущего студента | Авторизованный |
| `POST` | `/api/invites/:id/accept` | Принять приглашение (добавить в `team_members`, уведомить автора) | Авторизованный |
| `POST` | `/api/invites/:id/reject` | Отклонить приглашение (уведомить автора) | Авторизованный |
| `POST` | `/api/projects/:id/complete` | Завершить проект и открыть Peer Review | Автор |
| `POST` | `/api/projects/:id/peer-reviews` | Оставить оценку участнику команды (4 шкалы 1–5 + автоподтверждение навыков) | Участник команды |
| `GET` | `/api/curator/dashboard` | Аналитика команд, просрочек и неактивных участников | `curator` / `admin` |

### Telegram-бот приглашений и уведомлений
| Метод | Путь | Описание | Доступ |
|---|---|---|---|
| `GET` | `/api/telegram/status` | Статус привязки Telegram и настроек уведомлений | Авторизованный |
| `POST` | `/api/telegram/link` | Генерация одноразовой ссылки `https://t.me/<bot>?start=<token>` | Авторизованный |
| `DELETE` | `/api/telegram/unlink` | Отвязать Telegram от профиля | Авторизованный |
| `PATCH` | `/api/telegram/preferences` | Включить/отключить уведомления (`{ enabled: bool }`) | Авторизованный |
| `GET` | `/api/telegram/logs` | Журнал доставки уведомлений (`?all=true` для куратора) | Авторизованный |
| `POST` | `/api/telegram/logs/:id/retry` | Повторить отправку неудавшегося уведомления | Владелец / Куратор |
| `POST` | `/api/telegram/reminders/run` | Запустить проверку напоминаний (дедлайны, инвайты без ответа) и ретраев | Автор / Куратор |
| `POST` | `/api/telegram/webhook` | Webhook для входящих обновлений Telegram Bot API | Telegram (secret header) |
| `POST` | `/api/telegram/simulate` | Локальная/демо-проверка команд (`/projects`, `/invites`, `/on`, `/off`) и кнопок | Авторизованный |

---

## Сквозной демо-сценарий (5–7 минут)

1. **Привязка Telegram:** войдите под студентом (`daria.dev@edumatch.ru` / `password123`), откройте **«Мой Профиль»** → **«Привязать Telegram»** → перейдите по одноразовой ссылке (или нажмите «Подтвердить (демо)»). Покажите работу команд `/projects`, `/invites`, `/off`, `/on`.
2. **Создание проекта и подбор:** войдите под автором (`author@edumatch.ru` / `password123`), создайте проект с ролями Frontend, Backend и UI/UX. Откройте вкладку **«Кандидаты на роли»** и объясните рейтинг по причинам (`+` подтверждённый навык vs `~` неподтверждённый), переключите веса формулы («Дедлайн 20/60/20»).
3. **Сборка команды:** откройте **«Сборка команды (3 варианта)»** — покажите 3 сбалансированных состава без повторов студентов и формулу `0.7*avg + 0.3*min`.
4. **Приглашение и ответ в Telegram:** отправьте приглашения студентам. Студент получает приглашение в Telegram с кнопками **«Принять / Отказаться»**, нажимает **«Принять»** — статус на сайте обновляется, студент попадает в состав команды, а автор проекта получает уведомление об ответе.
5. **Завершение и Peer Review:** автор завершает проект (**«Завершить проект и открыть Peer Review»**), участники оценивают друг друга по 4 критериям (покажите защиту от самооценки).
6. **Подтверждение навыков и рост оценки:** откройте профиль оценённого студента — навык получил статус **✓ Peer Review**, в профиле появился трек-рекорд, а при повторном подборе в новый проект его `score` вырос.
7. **Кабинет куратора и журнал доставки:** войдите под `curator@edumatch.ru` / `password123`, откройте `/curator`, покажите контроль проектов/сроков, запуск напоминаний и журнал доставки с повтором при ошибке.

---

## Развёртывание на Linux VPS (systemd / PM2)

Готовые конфиги находятся в папке [`deploy/`](deploy/):

### Сборка на сервере
```bash
git clone https://github.com/Ecodrugster/EduMatch.git /opt/edumatch
cd /opt/edumatch
cp .env.example backend/.env   # заполните реальные секреты и DATABASE_URL
cd backend && go build -o app ./cmd/api/main.go
go run ./cmd/migrate/main.go
go run ./cmd/seed/main.go
cd ../frontend && npm ci && npm run build
```

### Вариант A — запуск через `systemd` (рекомендуется)
```bash
sudo cp /opt/edumatch/deploy/edumatch-backend.service /etc/systemd/system/
sudo systemctl daemon-reload
sudo systemctl enable --now edumatch-backend
sudo systemctl status edumatch-backend
```
Сервис автоматически перезапускается после падения (`Restart=always`) и после перезагрузки VPS (`WantedBy=multi-user.target`).

### Вариант B — запуск через `pm2`
```bash
pm2 start /opt/edumatch/deploy/ecosystem.config.cjs
pm2 save
pm2 startup
```

### Настройка Nginx
Скопируйте [`deploy/nginx.conf`](deploy/nginx.conf) в `/etc/nginx/sites-available/edumatch`, включите сайт и перезапустите `nginx`.

---

## Roadmap

### Выполнено
- [x] Базовый MVP: JWT-аутентификация, CRUD проектов, заявки, WebSocket-чат, Kanban-доска, документы
- [x] Ролевая модель (RBAC): `student`, `author`, `curator` / `admin` + Кабинет куратора
- [x] Профиль студента: навыки 1–5 с подтверждением, портфолио, часы/нед, трек-рекорд
- [x] Поиск и фильтрация проектов по названию, навыкам и статусу, адаптивный UI
- [x] Модуль **Smart Team Builder**: `scoreCandidate` с причинами и настройкой весов, `buildTeams` (3 варианта, защита от дублей и незакрытых ролей), Peer Review с автоподтверждением навыков
- [x] Индивидуальный модуль **Telegram-бот**: одноразовая привязка, inline-кнопки Принять/Отказаться, уведомление автора, команды `/projects`, `/invites`, `/on`, `/off`, планировщик напоминаний, журнал доставки с ретраями
- [x] 20 модульных тестов (Node.js + Go), миграции `001`–`006`, seed-скрипт, конфиги VPS (`systemd`, `pm2`, `nginx`)

### Планируется дальше
- [ ] Автоматический импорт подтверждений навыков из GitHub API по языкам публичных репозиториев
- [ ] OAuth-авторизация через GitHub и университетский SSO
- [ ] Экспорт отчётов куратора по проектной деятельности в CSV/PDF
- [ ] E2E-тесты сквозного сценария в Playwright и CI/CD pipeline (GitHub Actions)
