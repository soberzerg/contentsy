# Contentsy v1 — Social Media Content Management

**Version:** 1.0.0
**Language:** Russian (основной), English (technical)

---

## Резюме

Contentsy — персональная система управления контентом в социальных сетях. Позволяет планировать, создавать и публиковать посты разных типов (текст, изображение, видео, опрос, история, карусель) в нескольких социальных сетях через единый интерфейс-календарь.

**Текущая фаза:** v1 — Backend + Web frontend (MVP). Telegram mini app, мобильное приложение, аналитика и AI-функции — в будущих фазах.

---

## Стек

| Компонент | Технология |
|-----------|-----------|
| Backend | Go 1.23, Fiber v2, GORM, PostgreSQL, JWT (golang-jwt/jwt/v5) |
| Frontend | React 19, Vite 6, Tailwind 3.4, shadcn/ui, Radix UI, Axios |
| Infra | Docker Compose, PostgreSQL |

---

## Доменная модель

### Сущности

**User** — пользователь системы
- `id`, `email`, `password` (bcrypt), `name`
- `role` (admin | user)
- `access_status` (active | trialing | expired | revoked)
- `access_source` (bootstrap | manual | trial)
- `trial_ends_at` (nullable, для 14-дневного триала)
- Владение: все сущности принадлежат пользователю через `owner_id`

**Post** — публикация
- `title`, `content` (основной текст/тексты)
- `type` — enum: `text`, `image`, `video`, `poll`, `story`, `carousel`
- `status` — enum: `draft`, `scheduled`, `published`, `failed`
- `metadata` — JSON: poll options, carousel image URLs, story settings и т.д.
- Вложения: Many-to-One → Attachment

**Attachment** — вложение (медиафайл)
- `file_url` — URL загруженного файла
- `type` — enum: `image`, `video`, `audio`, `document`
- `mime_type`, `size`
- Привязка: Many-to-One → Post

**Platform** — социальная платформа
- `name` (Instagram, Telegram, Twitter/X, VK, TikTok, YouTube и т.д.)
- `icon_url`, `config` (JSON: специфичные настройки API)
- `is_active`

**PlatformAccount** — аккаунт пользователя на платформе
- `platform_id` → Platform
- `account_name`, `account_url` (например, хэндл или ссылка на профиль)
- `credentials` (JSON: access_token, refresh_token, expires_at — зашифровано)
- `is_active`, `last_sync_at`

**Publication** — запланированная или опубликованная запись
- `post_id` → Post
- `platform_id` → Platform
- `platform_account_id` → PlatformAccount
- `scheduled_at` (nullable) — время публикации по расписанию
- `published_at` (nullable) — фактическое время публикации
- `status` — enum: `pending`, `scheduled`, `published`, `failed`
- `external_post_id` — ID поста на внешней платформе (после публикации)
- `error_message` — текст ошибки при неудаче

---

## Функциональность v1

### F1: Авторизация и управление доступом

- Регистрация по email + пароль
- Логин с получением JWT-токена (30 дней)
- First registered user становится admin
- Access status: `trialing` (14 дней с trial_ends_at) → `active` (оплата/продление) или `expired`
- Refresh token не реализован в v1 (одноразовый вход)

**API:** `POST /api/v1/auth/register`, `POST /api/v1/auth/login`, `GET /api/v1/auth/setup-status`

### F2: CRUD постов

- Создание поста (черновик или сразу scheduled)
- Редактирование поста
- Удаление поста (soft delete)
- Список постов с фильтрацией по status, type, platform
- Пагинация (limit/offset)

**API:** `GET/POST /api/v1/posts`, `GET/PUT/DELETE /api/v1/posts/:id`

### F3: Вложения

- Привязка файлов к посту (URL, без загрузки в v1 — предполагается что файлы уже где-то загружены)
- List attachments by post
- Delete attachment

**API:** `GET/POST/DELETE /api/v1/posts/:id/attachments`

### F4: Платформы и аккаунты

- Список доступных платформ (справочник)
- Добавление аккаунта пользователя на платформе
- Редактирование/удаление аккаунта
- Список аккаунтов пользователя с группировкой по платформам

**API:** `GET /api/v1/platforms`, `GET/POST /api/v1/platform-accounts`, `PUT/DELETE /api/v1/platform-accounts/:id`

### F5: Публикация и календарь

- Schedule: привязка поста к платформе + аккаунту + времени → создание Publication
- Publish Now: мгновенная публикация (в v1 — только создание записи в БД, реальная отправка в API платформ не реализована — future phase)
- Calendar: GET `/api/v1/calendar?start=YYYY-MM-DD&end=YYYY-MM-DD` — возвращает все scheduled publications в диапазоне
- Лист публикаций с фильтрами

**API:** `POST /api/v1/publications`, `POST /api/v1/publications/:id/publish`, `GET /api/v1/calendar`, `GET /api/v1/publications`

### F6: Frontend — Календарь

- Неделя/месяц переключение
- Отображение постов по дням (grid)
- Клик на день → показ постов + кнопка создать
- Кнопка "сегодня", навигация prev/next

### F7: Frontend — Посты

- Таблица постов (title, type badge, status badge, platform, scheduled_at)
- Фильтры (status, type, platform)
- Создание поста: форма (title, content, type, platform selector, status, scheduled_at)
- Редактирование поста: prefill формы
- Удаление поста с подтверждением

### F8: Frontend — Настройки

- Список платформ
- Добавление аккаунта (platform select + account_name + credentials)
- Удаление аккаунта

---

## Архитектура Backend

```
handler → usecase → repository → GORM/DB
```

**Dependency injection:** конструкторы, провода вручную в `main.go`. Никаких фреймворков DI.

**Конфиг:** переменные окружения (DB_*, JWT_SECRET, PORT).

**Миграции:** GORM AutoMigrate при старте. ALTER TABLE / расширения через `db.Exec()`.

**Soft deletes:** `gorm.DeletedAt` на всех моделях.

**Аутентификация:** JWT Bearer token. Middleware `AuthRequired` и `AdminRequired`.

**Ошибки:** пакетные переменные `ErrNotFound`, `ErrInvalidInput`, `ErrUnauthorized`, `ErrConflict`, `ErrAccessExpired`.

---

## API Endpoints

### Public
```
POST   /api/v1/auth/register
POST   /api/v1/auth/login
GET    /api/v1/auth/setup-status
```

### Protected (JWT required)
```
GET    /api/v1/posts
POST   /api/v1/posts
GET    /api/v1/posts/:id
PUT    /api/v1/posts/:id
DELETE /api/v1/posts/:id
GET    /api/v1/posts/:id/attachments
POST   /api/v1/posts/:id/attachments
DELETE /api/v1/posts/:id/attachments/:attachmentId
GET    /api/v1/platforms
GET    /api/v1/platform-accounts
POST   /api/v1/platform-accounts
PUT    /api/v1/platform-accounts/:id
DELETE /api/v1/platform-accounts/:id
POST   /api/v1/publications
GET    /api/v1/publications
GET    /api/v1/publications/:id
POST   /api/v1/publications/:id/publish
GET    /api/v1/calendar?start=YYYY-MM-DD&end=YYYY-MM-DD
```

### Admin
```
GET    /api/v1/admin/users
PUT    /api/v1/admin/users/:id
DELETE /api/v1/admin/users/:id
```

---

## Будущие фазы

### Фаза 2: Telegram Mini App
- Создание и редактирование постов из Telegram
- Просмотр календаря
- Push-уведомления о запланированных публикациях
- Интеграция с ботом для быстрого репоста

### Фаза 3: Интеграция с API платформ
- Instagram Graph API (постинг изображений, Reels)
- Telegram Bot API (отправка сообщений)
- VK API
- Twitter/X API v2
- Реальная публикация вместо заглушки

### Фаза 4: Аналитика
- Статистика постов (просмотры, лайки, комментарии — сбор через API платформ)
- Лучшее время для публикации
- Engagement rate
- Дашборд с графиками

### Фаза 5: AI-функции
- Генерация текстов постов (LLM integration)
- Подбор хэштегов
- Автоматическое планирование по оптимальному времени
- Рерайтинг под разные платформы

### Фаза 6: Команды и роли
- Приглашение пользователей
- Роли: owner, editor, viewer
- Approval workflow для публикаций
- Комментарии к постам внутри команды

### Фаза 7: Мобильное приложение
- React Native
- Push-уведомления
- Offline режим ( синхронизация)
- Quick publish из галереи

### Фаза 8: Автоматизации (n8n)
- Webhook-интеграция
- Автопостинг по триггерам (новый контент на сайте, RSS, etc.)
- Автоматический кросспостинг
- Отложенный постинг по условиям

---

## User Stories

### US-1: Создание и планирование поста
> Как пользователь, я хочу создать пост типа "карусель" для Instagram, добавить изображения, выбрать аккаунт и запланировать на завтра на 10:00, чтобы он автоматически появился в ленте.

### US-2: Управление календарём
> Как пользователь, я хочу видеть все запланированные посты на неделю/месяц, чтобы понимать контент-план и не забыть про важные даты.

### US-3: Мультиплатформенность
> Как пользователь, я хочу один и тот же контент опубликовать в Instagram и Telegram, но с адаптацией под каждую платформу.

### US-4: Черновики и редактирование
> Как пользователь, я хочу сохранять посты как черновики и редактировать их перед публикацией.

### US-5: Управление аккаунтами
> Как пользователь, я хочу подключить несколько аккаунтов на разных платформах и переключаться между ними.

---

## Non-Goals (v1)

- Загрузка файлов (только URL-ссылки)
- Реальная публикация в социальные сети (заглушка)
- Мобильное приложение
- Аналитика
- AI-генерация контента
- Команды и совместная работа
- Подписки и биллинг

---

## Тестирование

- Табличные интеграционные тесты для handlers (реальная БД, `testutil.SetupTestDB`)
- Покрытие ключевых usecases: SchedulePublication, PublishNow, GetCalendar
- Frontend: `npm run build` должен проходить без ошибок
- End-to-end: ручное тестирование через браузер (Playwright в будущем)

---

## Деплой

Docker Compose:
- `postgres` service (официальный образ)
- Backend: Go binary, читает env vars
- Frontend: Nginx serving статику из `dist/`, проксирование `/api/*` на backend

Nginx конфиг для production:
- HTTPS only (Let's Encrypt)
- `/` → frontend static
- `/api/` → backend Fiber
- `/api/v1/auth/*` → без прокси (public)