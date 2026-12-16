import type { FileItem } from './types'

export function formatBytes(bytes: number): string {
  if (bytes === 0) return '0 B'
  const units = ['B', 'KB', 'MB', 'GB', 'TB']
  const i = Math.min(Math.floor(Math.log(bytes) / Math.log(1024)), units.length - 1)
  const val = bytes / Math.pow(1024, i)
  return `${val >= 10 || i === 0 ? val.toFixed(0) : val.toFixed(1)} ${units[i]}`
}

export function formatRelativeTime(iso: string): string {
  const date = new Date(iso)
  const diffSec = Math.floor((Date.now() - date.getTime()) / 1000)

  if (diffSec < 15) return 'только что'
  if (diffSec < 60) return `${diffSec} сек назад`
  const diffMin = Math.floor(diffSec / 60)
  if (diffMin < 60) return `${diffMin} мин назад`
  const diffHours = Math.floor(diffMin / 60)
  if (diffHours < 24) return `${diffHours} ч назад`
  const diffDays = Math.floor(diffHours / 24)
  if (diffDays < 7) return `${diffDays} дн назад`

  return date.toLocaleDateString('ru-RU', {
    day: '2-digit',
    month: 'short',
    year: 'numeric',
  })
}

export function formatFullDate(iso: string): string {
  return new Date(iso).toLocaleString('ru-RU', {
    day: '2-digit',
    month: '2-digit',
    year: 'numeric',
    hour: '2-digit',
    minute: '2-digit',
    second: '2-digit',
  })
}

export type PreviewKind = 'image' | 'pdf' | 'text' | 'video' | 'audio' | 'none'

export function getPreviewKind(file: FileItem): PreviewKind {
  const ct = (file.contentType || '').toLowerCase()
  const ext = file.name.split('.').pop()?.toLowerCase() || ''

  if (ct.startsWith('image/')) return 'image'
  if (ct === 'application/pdf' || ext === 'pdf') return 'pdf'
  if (ct.startsWith('video/')) return 'video'
  if (ct.startsWith('audio/')) return 'audio'
  if (
    ct.startsWith('text/') ||
    ct.includes('json') ||
    ct.includes('xml') ||
    ct.includes('yaml') ||
    ['md', 'txt', 'json', 'yaml', 'yml', 'csv', 'log', 'sh', 'go', 'ts', 'js', 'py', 'html', 'css', 'sql'].includes(ext)
  ) {
    return 'text'
  }
  return 'none'
}

export type FileCategory = 'slides' | 'pdf' | 'image' | 'archive' | 'code' | 'media' | 'doc' | 'other'

export function getFileCategory(file: FileItem): FileCategory {
  const ct = (file.contentType || '').toLowerCase()
  const ext = file.name.split('.').pop()?.toLowerCase() || ''

  if (['pptx', 'ppt', 'key', 'odp'].includes(ext) || ct.includes('presentation')) return 'slides'
  if (ext === 'pdf' || ct === 'application/pdf') return 'pdf'
  if (ct.startsWith('image/') || ['png', 'jpg', 'jpeg', 'gif', 'webp', 'svg'].includes(ext)) return 'image'
  if (['zip', 'tar', 'gz', 'tgz', '7z', 'rar', 'xz'].includes(ext)) return 'archive'
  if (ct.startsWith('video/') || ct.startsWith('audio/') || ['mp4', 'mov', 'webm', 'mp3', 'wav', 'ogg'].includes(ext)) return 'media'
  if (['doc', 'docx', 'odt', 'rtf', 'xlsx', 'xls', 'csv'].includes(ext)) return 'doc'
  if (
    ct.startsWith('text/') ||
    ['md', 'txt', 'json', 'yaml', 'yml', 'go', 'ts', 'js', 'py', 'sh', 'html', 'css', 'sql'].includes(ext)
  ) {
    return 'code'
  }
  return 'other'
}
