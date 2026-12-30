# Календарь звонков

[![hexlet-check](https://github.com/AigulBel/ai-for-developers-project-387/actions/workflows/hexlet-check.yml/badge.svg)](https://github.com/AigulBel/ai-for-developers-project-387/actions)

Сервис бронирования встреч, развиваемый с помощью ИИ-агентов и автоматизации в GitHub.

Учебный проект Хекслета: https://ru.hexlet.io/programs/ai-for-developers  
Как это должно работать: https://files.hexlet.app/a/2ipc5m

## Демо и запуск

Временный туннель из предыдущего проекта (`trycloudflare.com`) остановлен, поэтому приложение можно запустить локально одной из двух команд ниже.

### Вариант 1. Запуск в Docker (самый быстрый)

Контейнер включает собранный фронтенд, бэкенд и встроенный PostgreSQL:

```bash
docker build -t call-calendar .
docker run --rm -p 8080:8080 call-calendar
```

После запуска приложение доступно по адресу: http://localhost:8080 (админ-панель — http://localhost:8080/admin/event-types).

### Вариант 2. Запуск для разработки через `mise`

Версии инструментов закреплены в `mise.toml` и `mise.lock`:

```bash
mise install
mise run setup
mise daemons start
mise run check
```

После запуска доступны:
- UI: http://localhost:5173
- API: http://localhost:8080/api (healthcheck — `/api/health`)
- PostgreSQL: `127.0.0.1:55432`, база `calendar`

## Стек

- **Backend:** Go, PostgreSQL
- **Frontend:** React, TypeScript, Mantine, Vite
- **API-контракт:** TypeSpec → OpenAPI, TypeScript SDK, Go-интерфейс
- **Инструменты и автоматизация:** `mise`, `hk`, Docker, GitHub Actions, OpenCode

## Установка

```bash
git clone https://github.com/AigulBel/ai-for-developers-project-387.git
cd ai-for-developers-project-387
```

## Использование

<!-- Добавьте примеры запуска и запись asciinema — именно это смотрит работодатель -->

---

<details>
<summary>Автоматические тесты Хекслета</summary>

Тесты запускаются на каждый коммит. За запуск отвечает файл `.github/workflows/hexlet-check.yml` — не удаляйте и не переименовывайте ни его, ни репозиторий.

</details>

## О Хекслете

[Хекслет](https://ru.hexlet.io/) — школа программирования: авторские программы обучения с практикой, поддержкой наставников и реальными проектами, которые остаются в резюме. Этот репозиторий — один из таких проектов.

## О проекте

Сервис бронирования встреч: владелец создаёт типы встреч и видит предстоящие записи, а гость выбирает тип, смотрит свободные слоты на 14 дней вперёд и бронирует удобное время. Бэкенд написан на Go и PostgreSQL, фронтенд — на React и Mantine, контракт описан на TypeSpec и генерирует OpenAPI, TypeScript SDK и Go-интерфейс.

### Быстрый старт

Версии инструментов закреплены в `mise.toml` и `mise.lock`.

```bash
mise install
mise run setup
mise daemons start
mise run check
```

После запуска daemons доступны:

- UI: http://localhost:5173
- API: http://localhost:8080/api (проверка состояния — `/api/health`)
- PostgreSQL: `127.0.0.1:55432`, база `calendar`

Миграции и начальные типы встреч применяются автоматически при старте API; вручную их можно применить командой `mise run db:migrate`.

### Сценарий

1. Владелец открывает http://localhost:5173/admin/event-types и создаёт тип встречи: название, описание и длительность.
2. Гость открывает http://localhost:5173/, видит список типов встреч, выбирает нужный и открывает календарь на 14 дней (время указано по Москве, `Europe/Moscow`).
3. Гость выбирает свободный слот, указывает имя и контакт и нажимает «Забронировать» — появляется подтверждение с деталями записи.
4. Владелец открывает http://localhost:5173/admin/bookings и видит предстоящую встречу в списке всех типов; список обновляется кнопкой «Обновить».
5. Если гость пытается занять пересекающееся время, сервер отвечает ошибкой `409 slot_conflict`, интерфейс показывает понятное сообщение и обновляет доступность слотов.

### Политика записи

- Часовой пояс — `Europe/Moscow` (UTC+3).
- Рабочие часы — ежедневно 09:00–18:00.
- Окно записи — 14 календарных дней начиная с завтрашнего дня (завтра — день 1, сегодня+14 — день 14).
- Шаг стартов равен длительности типа встречи (`durationMinutes` от 15 до 540, кратно 15); старты идут от 09:00, хвост дня не заполняется.
- Интервалы полуоткрытые `[start, end)`: соседние встречи допустимы, пересечения запрещены для всех типов, включая конкурентные запросы, и гарантируются exclusion constraint в PostgreSQL.
- Ошибки API возвращаются в формате RFC 9457 `application/problem+json` с полем `code`.

### Команды и разработка

- `mise run setup` — установка зависимостей frontend, contract, backend и git-хуков.
- `mise run gen` — генерация OpenAPI, TS SDK и Go-интерфейса из `contract/main.tsp`; `mise run gen:check` проверяет актуальность сгенерированных файлов.
- `mise run lint`, `mise run typecheck`, `mise run check:boundaries`, `mise run build`, `mise run test:backend`, `mise run test:frontend`, `mise run smoke` — отдельные проверки и сборка.
- `mise run check` — линтеры, проверка типов, генерация, проверка границ слоёв, сборка, тесты бэкенда и фронтенда и дымовой тест.
- Daemons: `mise daemons start | stop | status | logs` (`postgres`, `api`, `web`).
- Git-хук `hk` запускает `mise run check` перед коммитом и проверяет сообщение коммита; GitHub Actions CI выполняет те же проверки.
- Сообщения коммитов — в формате [Conventional Commits](https://www.conventionalcommits.org/): `<тип>(<область>): <описание>`. Типы: `feat`, `fix`, `docs`, `style`, `refactor`, `perf`, `test`, `build`, `ci`, `chore`, `revert`; области: `backend`, `frontend`, `contract` (для общих изменений область опускается). Пример: `feat(frontend): add owner area for event types and upcoming bookings`.
- Контракт: `contract/main.tsp` → `contract/openapi.yaml` → `frontend/src/api/generated` и `backend/internal/api/api.gen.go` (сгенерированные артефакты коммитятся).

### MCP

Проектная конфигурация MCP для OpenCode — безопасный шаблон `opencode.jsonc.example` без секретов.

1. Скопируйте шаблон в `opencode.jsonc` (локальные копии конфигурации исключены из Git).
2. Выполните `opencode mcp list` и авторизуйте сервер `render` через `/mcps` → `render` → вход в браузере.
3. OAuth-токены хранятся вне репозитория. Реальные ключи в конфигурацию не записывайте — используйте подстановку `{env:ИМЯ_ПЕРЕМЕННОЙ}` для заголовков и переменных окружения локальных серверов.

### Агенты в GitHub Actions

Репозиторий настроен для автоматического запуска OpenCode CLI в GitHub Actions (`.github/workflows/opencode.yml`).

- **Как вызвать:** оставьте комментарий в Issue или Pull Request, начинающийся с `/oc` или `/opencode` (например, `/oc explain this issue`).
- **Модель и авторизация:** используется бесплатный провайдер GitHub Models (`github-models/gpt-4.1`) и fine-grained токен в секрете `AGENT_GITHUB_TOKEN`.
- **Безопасность и ограничения:** запуск разрешён только для `OWNER`, `MEMBER` и `COLLABORATOR` (боты игнорируются), установлен `timeout-minutes: 15` и очередь `concurrency` по номеру задачи.

#### Автотриаж входящих обращений (`.github/workflows/issue-triage.yml`)

- **Триггер:** автоматически срабатывает при создании нового Issue (`issues: [opened]`).
- **Фильтры и пропуск готовых тикетов:** запускается только для авторов со статусом `OWNER`, `MEMBER`, `COLLABORATOR` (игнорируя ботов) и пропускает задачи, у которых уже есть метки или маркеры готовых тикетов из `to-tickets` (`Depends on`, `Blocked by`, `Бэкенд:`, `Фронт:`, `Тесты, генерация`).
- **Права и ограничения:** `contents: read`, `issues: write`, `pull-requests: write`, `timeout-minutes: 15`, очередь `concurrency` по номеру задачи (`cancel-in-progress: false`).
- **Результат работы:** ставит подходящую метку (`enhancement`, `bug` и др.) и оставляет комментарий с первичным анализом и уточняющими вопросами.

#### Авторевью Pull Request (`.github/workflows/pr-review.yml`)

- **Триггер:** запускается при открытии PR, новом коммите и повторном открытии (`pull_request: [opened, synchronize, reopened]`).
- **Критерии:** проверяет изменения по `REVIEW.md` и архитектурным правилам `AGENTS.md`; сначала использует OpenCode, а при ошибке или пустом ответе — GitHub Models без потоковой передачи.
- **Права и ограничения:** минимальные права `contents: read`, `pull-requests: write`, `issues: write`, `models: read`; `timeout-minutes: 15`. Для каждого PR действует отдельная очередь `concurrency`; `cancel-in-progress: true` отменяет устаревшее ревью после нового пуша.
- **Бюджет:** до вызова модели workflow считает опубликованные авторевью по маркеру `<!-- auto-pr-review -->`. По умолчанию допускается 3 отзыва на PR; лимит можно переопределить переменной репозитория `MAX_REVIEWS_PER_PR`. После исчерпания лимита модель не вызывается, а в PR публикуется уведомление.
- **Шаблон PR:** `.github/pull_request_template.md` содержит связанный Issue, описание изменений, выполненные проверки, обоснование риска и план отката.

