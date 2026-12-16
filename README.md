# Agent Uploader

Лёгкое Docker-приложение (**Go + Fiber** + **Vue 3**) для передачи файлов от AI-агента пользователю по **Tailscale**.

Когда интерфейс агента (например, T3 Code, CLI-агенты или удалённые сессии) не умеет отдавать сгенерированные файлы (презентации `.pptx`, PDF, отчёты, архивы, картинки), агент просто загружает их по локальному HTTP API, а вы открываете веб-интерфейс по Tailscale-ссылке, смотрите превью и скачиваете файлы.

## Возможности

- **Простая HTTP-загрузка для агентов:** `POST /api/files` (multipart с описанием и тегами) и `PUT /api/upload/:filename` (`curl -T`).
- **Веб-интерфейс на Vue 3:** список всех файлов, поиск, фильтрация по тегам, drag-and-drop загрузка.
- **Live-обновление (SSE):** новые файлы от агента появляются в браузере мгновенно без перезагрузки страницы.
- **Предпросмотр в браузере:** PDF, изображения, текст/код/Markdown, видео и аудио.
- **Готовые Tailscale-ссылки:** при указании `PUBLIC_URL` API сразу возвращает прямые ссылки `downloadUrl`, `previewUrl` и `uiUrl`.
- **Один лёгкий Docker-контейнер:** multi-stage сборка (~15–20 МБ), хранение файлов в Docker volume без внешних БД.
- **Опциональная авторизация:** переменная `API_TOKEN` защищает загрузку и удаление (`X-API-Key` / `Bearer`).

---

## Быстрый старт

```bash
git clone https://github.com/infybtw/agent-uploader.git
cd agent-uploader
cp .env.example .env
```

Пропишите ваш Tailscale IP (узнать командой `tailscale ip -4`) в `.env`:

```env
PORT=8080
PUBLIC_URL=http://<ваш-tailscale-ip>:8080
# Опционально: слушать только на Tailscale-интерфейсе (без локальной сети)
# HOST_BIND=<ваш-tailscale-ip>
```

Запустите контейнер:

```bash
docker compose up -d --build
```

Откройте веб-интерфейс через Tailscale: `http://<ваш-tailscale-ip>:8080`.

> Для HTTPS по Tailscale MagicDNS можно использовать `tailscale serve --bg 8080` и указать `PUBLIC_URL=https://<machine>.<tailnet>.ts.net` в `.env`.

---

## Как подключить в другие проекты (для AI-агентов)

### Вариант 1: Один общий инстанс на машине (рекомендуется)

Запустите `agent-uploader` один раз (он поднимется с `restart: unless-stopped`), а в любой другой проект добавьте инструкцию в `AGENTS.md` / `CLAUDE.md` (или в системный промпт агента):

```markdown
## Передача файлов пользователю (Agent Uploader)

Если нужно передать пользователю файл (презентацию, PDF, архив, изображение, отчёт):

1. Проверь, запущен ли сервис:
   `curl -sf http://127.0.0.1:8080/api/health`
   Если нет — подними его:
   `docker compose -f ~/Code/agent-uploader/docker-compose.yml up -d`

2. Загрузи файл по HTTP:
   ```bash
   curl -sS -X POST http://127.0.0.1:8080/api/files \
     -F "file=@/путь/к/файлу.pptx" \
     -F "note=Краткое описание файла" \
     -F "tags=presentation,project-name"
   ```

3. Возьми из JSON-ответа поля `file.downloadUrl` и `file.uiUrl` и отправь их пользователю.
```

### Вариант 2: Добавить сервис в `docker-compose.yml` другого проекта

Вы можете добавить `agent-uploader` прямо в `docker-compose.yml` нужного проекта (сборка напрямую из GitHub-репозитория):

```yaml
services:
  agent-uploader:
    build: https://github.com/infybtw/agent-uploader.git
    container_name: agent-uploader
    restart: unless-stopped
    ports:
      - "0.0.0.0:8080:8080"
    environment:
      PUBLIC_URL: "http://<ваш-tailscale-ip>:8080"
      MAX_UPLOAD_MB: "512"
    volumes:
      - agent_uploader_data:/data

volumes:
  agent_uploader_data:
```

---

## Примеры загрузки файлов

### Multipart (с описанием и тегами)

```bash
curl -X POST http://127.0.0.1:8080/api/files \
  -F "file=@./presentation.pptx" \
  -F "note=Финальная презентация Q4" \
  -F "tags=presentation,work"
```

Пример ответа:

```json
{
  "file": {
    "id": "0f0df74ff6f3",
    "name": "presentation.pptx",
    "size": 1420384,
    "contentType": "application/vnd.openxmlformats-officedocument.presentationml.presentation",
    "note": "Финальная презентация Q4",
    "tags": ["presentation", "work"],
    "createdAt": "2026-12-16T08:28:30Z",
    "downloadUrl": "http://100.x.y.z:8080/api/files/0f0df74ff6f3/download",
    "previewUrl": "http://100.x.y.z:8080/api/files/0f0df74ff6f3/preview",
    "uiUrl": "http://100.x.y.z:8080/"
  }
}
```

### Быстрая загрузка через `PUT`

```bash
curl -T ./presentation.pptx "http://127.0.0.1:8080/api/upload/presentation.pptx?note=Draft&tags=deck"
```

### Через helper-скрипт

```bash
./scripts/upload.sh ./presentation.pptx "Финальная презентация" "presentation,work"
```

Если включён `API_TOKEN`, добавляйте заголовок `-H "X-API-Key: <TOKEN>"` (или `API_TOKEN=<TOKEN> ./scripts/upload.sh ...`).

---

## HTTP API

| Метод | Эндпоинт | Описание |
|---|---|---|
| `GET` | `/api/health` | Проверка состояния сервиса |
| `GET` | `/api/config` | Текущая конфигурация (`publicUrl`, `maxUploadMB`, `authRequired`) |
| `GET` | `/api/files` | Список файлов (поддерживает `?q=` и `?tag=`) |
| `POST` | `/api/files` | Загрузка одного или нескольких файлов (`multipart/form-data`: `file`, `note`, `tags`) |
| `PUT` | `/api/upload/:filename` | Загрузка файла сырым телом запроса (`?note=`, `?tags=`) |
| `GET` | `/api/files/:id` | Метаданные конкретного файла |
| `GET` | `/api/files/:id/download` | Скачивание файла (`Content-Disposition: attachment`) |
| `GET` | `/api/files/:id/preview` | Предпросмотр (`Content-Disposition: inline`) |
| `DELETE` | `/api/files/:id` | Удаление файла |
| `GET` | `/api/events` | SSE-поток событий (`files_changed`) для live-обновления UI |

---

## Переменные окружения

| Переменная | По умолчанию | Описание |
|---|---|---|
| `PORT` | `8080` | Порт на хосте |
| `HOST_BIND` | `0.0.0.0` | Адрес биндинга (`0.0.0.0` или ваш Tailscale IP) |
| `PUBLIC_URL` | *(пусто)* | Базовый Tailscale URL для генерации ссылок в ответах API |
| `API_TOKEN` | *(пусто)* | Если задан, `POST`/`PUT`/`DELETE` требуют `X-API-Key` или `Authorization: Bearer` |
| `MAX_UPLOAD_MB` | `512` | Максимальный размер загрузки в МБ |

---

## Локальная разработка

```bash
# Backend (Go + Fiber)
cd backend
go run .

# Frontend (Vue 3 + Vite, с прокси /api -> :8080)
cd frontend
npm install
npm run dev
```
