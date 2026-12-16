# Agent Uploader

A lightweight Dockerized file dropbox (**Go + Fiber** + **Vue 3**) designed for AI agents to upload files over HTTP so you can browse, preview, and download them over **Tailscale**.

When your agent interface (e.g., T3 Code, CLI agents, or remote sessions) cannot send generated files directly (`.pptx` decks, PDFs, reports, archives, images), the agent uploads them to `agent-uploader` via HTTP, and you open the Tailscale web UI to view or download them instantly.

## Features

- **Simple HTTP upload for agents:** `POST /api/files` (multipart with optional `note` and `tags`) and `PUT /api/upload/:filename` (`curl -T`).
- **Modern Vue 3 UI:** file list with type badges, instant search, tag filters, and drag-and-drop upload.
- **Live updates (SSE):** files uploaded by an agent appear in the browser immediately without refreshing.
- **Built-in preview:** inline preview for PDFs, images, text/code/Markdown, video, and audio.
- **Ready-to-share Tailscale links:** when `PUBLIC_URL` is configured, upload responses return direct `downloadUrl`, `previewUrl`, and `uiUrl`.
- **Single lightweight Docker container:** multi-stage build (~15–20 MB), persistent Docker volume, zero external database dependencies.
- **Optional write protection:** set `API_TOKEN` to protect `POST`/`PUT`/`DELETE` endpoints with `X-API-Key` or `Authorization: Bearer`.

---

## Quick Start

### Option 1: Download Compose file and run standalone (no `git clone` needed)

```bash
curl -fsSL https://raw.githubusercontent.com/infybtw/agent-uploader/main/compose.standalone.yml -o compose.agent-uploader.yml
PUBLIC_URL="http://$(tailscale ip -4):8080" docker compose -f compose.agent-uploader.yml up -d
```

Open the web UI over Tailscale at `http://<your-tailscale-ip>:8080`.

> Optional: to expose the service **only** on your Tailscale interface (not on LAN), add `HOST_BIND="$(tailscale ip -4)"` before `docker compose`.
> For HTTPS via Tailscale MagicDNS, run `tailscale serve --bg 8080` and set `PUBLIC_URL="https://<machine>.<tailnet>.ts.net"`.

### Option 2: Add to an existing `docker-compose.yml`

Add the `agent-uploader` service directly to your project's `docker-compose.yml`:

```yaml
services:
  agent-uploader:
    build: https://github.com/infybtw/agent-uploader.git
    container_name: agent-uploader
    restart: unless-stopped
    ports:
      - "${HOST_BIND:-0.0.0.0}:${PORT:-8080}:8080"
    environment:
      PUBLIC_URL: "${PUBLIC_URL:-http://<your-tailscale-ip>:8080}"
      MAX_UPLOAD_MB: "${MAX_UPLOAD_MB:-512}"
      API_TOKEN: "${API_TOKEN:-}"
    volumes:
      - agent_uploader_data:/data

volumes:
  agent_uploader_data:
```

Then start it:

```bash
docker compose up -d agent-uploader
```

---

## AI Agent Instructions (`AGENTS.md` / `CLAUDE.md`)

Add this snippet to `AGENTS.md`, `CLAUDE.md`, or your agent's instructions in any project so it can ensure the uploader is running, upload files, and send you direct Tailscale links:

````markdown
## Sharing Files with the User (Agent Uploader)

Whenever you generate a file for the user (presentations, PDFs, archives, reports, images):

1. Check if `agent-uploader` is running:
   ```bash
   curl -sf http://127.0.0.1:8080/api/health
   ```
   If it is not running, start it via Docker Compose:
   - If `agent-uploader` is in this project's `docker-compose.yml`:
     ```bash
     docker compose up -d agent-uploader
     ```
   - Otherwise, download the standalone compose file and start it:
     ```bash
     curl -fsSL https://raw.githubusercontent.com/infybtw/agent-uploader/main/compose.standalone.yml -o compose.agent-uploader.yml
     PUBLIC_URL="http://$(tailscale ip -4):8080" docker compose -f compose.agent-uploader.yml up -d
     ```

2. Upload the file over HTTP:
   ```bash
   curl -sS -X POST http://127.0.0.1:8080/api/files \
     -F "file=@/path/to/file.pptx" \
     -F "note=Short description of the file" \
     -F "tags=presentation,project-name"
   ```

3. Return `file.downloadUrl` and `file.uiUrl` from the JSON response to the user.
````

---

## Upload Examples

### Multipart upload (with note and tags)

```bash
curl -X POST http://127.0.0.1:8080/api/files \
  -F "file=@./presentation.pptx" \
  -F "note=Final Q4 pitch deck" \
  -F "tags=presentation,work"
```

Example response:

```json
{
  "file": {
    "id": "0f0df74ff6f3",
    "name": "presentation.pptx",
    "size": 1420384,
    "contentType": "application/vnd.openxmlformats-officedocument.presentationml.presentation",
    "note": "Final Q4 pitch deck",
    "tags": ["presentation", "work"],
    "createdAt": "2026-12-16T08:28:30Z",
    "downloadUrl": "http://100.x.y.z:8080/api/files/0f0df74ff6f3/download",
    "previewUrl": "http://100.x.y.z:8080/api/files/0f0df74ff6f3/preview",
    "uiUrl": "http://100.x.y.z:8080/"
  }
}
```

### Quick raw upload (`PUT`)

```bash
curl -T ./presentation.pptx "http://127.0.0.1:8080/api/upload/presentation.pptx?note=Draft&tags=deck"
```

### Helper script (when cloned locally)

```bash
./scripts/upload.sh ./presentation.pptx "Final Q4 pitch deck" "presentation,work"
```

If `API_TOKEN` is enabled, pass `-H "X-API-Key: <TOKEN>"` (or `API_TOKEN=<TOKEN> ./scripts/upload.sh ...`).

---

## HTTP API

| Method | Endpoint | Description |
|---|---|---|
| `GET` | `/api/health` | Health check |
| `GET` | `/api/config` | Public configuration (`publicUrl`, `maxUploadMB`, `authRequired`) |
| `GET` | `/api/files` | List files (supports `?q=` search and `?tag=` filter) |
| `POST` | `/api/files` | Upload one or more files (`multipart/form-data`: `file`, `note`, `tags`) |
| `PUT` | `/api/upload/:filename` | Upload a single file via raw request body (`?note=`, `?tags=`) |
| `GET` | `/api/files/:id` | Get file metadata |
| `GET` | `/api/files/:id/download` | Download file (`Content-Disposition: attachment`) |
| `GET` | `/api/files/:id/preview` | Inline preview (`Content-Disposition: inline`) |
| `DELETE` | `/api/files/:id` | Delete file |
| `GET` | `/api/events` | Server-Sent Events (`files_changed`) for live UI updates |

---

## Environment Variables

| Variable | Default | Description |
|---|---|---|
| `PORT` | `8080` | Host port to expose |
| `HOST_BIND` | `0.0.0.0` | Host bind address (`0.0.0.0` or your Tailscale IP) |
| `PUBLIC_URL` | *(empty)* | Base Tailscale URL used to generate links in API responses |
| `API_TOKEN` | *(empty)* | If set, `POST`/`PUT`/`DELETE` require `X-API-Key` or `Authorization: Bearer` |
| `MAX_UPLOAD_MB` | `512` | Max upload size in MB |

---

## Local Development

```bash
git clone https://github.com/infybtw/agent-uploader.git
cd agent-uploader

# Backend (Go + Fiber)
cd backend
go run .

# Frontend (Vue 3 + Vite with /api proxy -> :8080)
cd frontend
npm install
npm run dev
```
