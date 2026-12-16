import type { AppConfig, FileItem, FileListResponse } from './types'

const TOKEN_STORAGE_KEY = 'agent_uploader_api_token'

export function getSavedToken(): string {
  return localStorage.getItem(TOKEN_STORAGE_KEY) || ''
}

export function saveToken(token: string): void {
  if (token.trim()) {
    localStorage.setItem(TOKEN_STORAGE_KEY, token.trim())
  } else {
    localStorage.removeItem(TOKEN_STORAGE_KEY)
  }
}

function authHeaders(): Record<string, string> {
  const token = getSavedToken()
  return token ? { 'X-API-Key': token } : {}
}

export async function fetchConfig(): Promise<AppConfig> {
  const res = await fetch('/api/config')
  if (!res.ok) throw new Error('Не удалось загрузить конфигурацию')
  return res.json()
}

export async function fetchFiles(query = '', tag = ''): Promise<FileListResponse> {
  const params = new URLSearchParams()
  if (query.trim()) params.set('q', query.trim())
  if (tag.trim()) params.set('tag', tag.trim())
  const qs = params.toString()
  const res = await fetch(`/api/files${qs ? `?${qs}` : ''}`)
  if (!res.ok) throw new Error('Не удалось получить список файлов')
  return res.json()
}

export async function uploadFiles(
  files: File[],
  note: string,
  tags: string
): Promise<{ files: FileItem[] }> {
  const form = new FormData()
  for (const file of files) {
    form.append('file', file)
  }
  if (note.trim()) form.append('note', note.trim())
  if (tags.trim()) form.append('tags', tags.trim())

  const res = await fetch('/api/files', {
    method: 'POST',
    headers: authHeaders(),
    body: form,
  })
  if (!res.ok) {
    const body = await res.json().catch(() => ({}))
    throw new Error(body.error || `Ошибка загрузки (${res.status})`)
  }
  return res.json()
}

export async function deleteFile(id: string): Promise<void> {
  const res = await fetch(`/api/files/${encodeURIComponent(id)}`, {
    method: 'DELETE',
    headers: authHeaders(),
  })
  if (!res.ok) {
    const body = await res.json().catch(() => ({}))
    throw new Error(body.error || `Ошибка удаления (${res.status})`)
  }
}
