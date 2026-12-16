export interface FileItem {
  id: string
  name: string
  size: number
  contentType: string
  sha256: string
  note?: string
  tags?: string[]
  createdAt: string
  downloadUrl: string
  previewUrl: string
  uiUrl: string
}

export interface FileListResponse {
  files: FileItem[]
  total: number
  totalBytes: number
  tags: string[]
}

export interface AppConfig {
  publicUrl: string
  maxUploadMB: number
  authRequired: boolean
}
