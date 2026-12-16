<script setup lang="ts">
import { computed, onBeforeUnmount, onMounted, ref, watch } from 'vue'
import { deleteFile, fetchConfig, fetchFiles, uploadFiles } from './api'
import ApiHelperModal from './components/ApiHelperModal.vue'
import FileIcon from './components/FileIcon.vue'
import PreviewModal from './components/PreviewModal.vue'
import type { AppConfig, FileItem } from './types'
import { formatBytes, formatFullDate, formatRelativeTime, getPreviewKind } from './utils'

const files = ref<FileItem[]>([])
const totalBytes = ref(0)
const allTags = ref<string[]>([])
const loading = ref(true)
const errorMsg = ref('')

const searchQuery = ref('')
const activeTag = ref('')
const liveConnected = ref(false)

const config = ref<AppConfig>({
  publicUrl: window.location.origin,
  maxUploadMB: 512,
  authRequired: false,
})

const previewFile = ref<FileItem | null>(null)
const apiModalOpen = ref(false)

const isDragging = ref(false)
const uploading = ref(false)
const uploadNote = ref('')
const uploadTags = ref('')
const showUploadPanel = ref(false)
const fileInputRef = ref<HTMLInputElement | null>(null)

const deletingId = ref<string | null>(null)
const toast = ref<{ message: string; kind: 'ok' | 'err' } | null>(null)
let toastTimer: number | undefined
let eventSource: EventSource | null = null
let searchDebounce: number | undefined

const displayBaseUrl = computed(() => config.value.publicUrl || window.location.origin)

function showToast(message: string, kind: 'ok' | 'err' = 'ok') {
  toast.value = { message, kind }
  if (toastTimer) window.clearTimeout(toastTimer)
  toastTimer = window.setTimeout(() => {
    toast.value = null
  }, 2600)
}

async function loadFiles(silent = false) {
  if (!silent) loading.value = true
  errorMsg.value = ''
  try {
    const data = await fetchFiles(searchQuery.value, activeTag.value)
    files.value = data.files
    totalBytes.value = data.totalBytes
    if (!searchQuery.value && !activeTag.value) {
      allTags.value = data.tags
    }
  } catch (err) {
    errorMsg.value = err instanceof Error ? err.message : 'Ошибка загрузки списка'
  } finally {
    loading.value = false
  }
}

function connectSSE() {
  if (eventSource) {
    eventSource.close()
  }
  eventSource = new EventSource('/api/events')
  eventSource.addEventListener('connected', () => {
    liveConnected.value = true
  })
  eventSource.addEventListener('files_changed', () => {
    loadFiles(true)
  })
  eventSource.onerror = () => {
    liveConnected.value = false
  }
}

async function handleSelectedFiles(fileList: FileList | File[]) {
  const arr = Array.from(fileList)
  if (!arr.length) return
  uploading.value = true
  try {
    await uploadFiles(arr, uploadNote.value, uploadTags.value)
    uploadNote.value = ''
    uploadTags.value = ''
    showUploadPanel.value = false
    showToast(arr.length === 1 ? `Загружен: ${arr[0].name}` : `Загружено файлов: ${arr.length}`)
    await loadFiles(true)
  } catch (err) {
    showToast(err instanceof Error ? err.message : 'Ошибка загрузки', 'err')
  } finally {
    uploading.value = false
    if (fileInputRef.value) fileInputRef.value.value = ''
  }
}

function onFileInputChange(e: Event) {
  const target = e.target as HTMLInputElement
  if (target.files?.length) {
    handleSelectedFiles(target.files)
  }
}

function onDrop(e: DragEvent) {
  isDragging.value = false
  if (e.dataTransfer?.files?.length) {
    handleSelectedFiles(e.dataTransfer.files)
  }
}

async function handleCopyLink(file: FileItem) {
  const url = `${window.location.origin}/api/files/${file.id}/download`
  try {
    await navigator.clipboard.writeText(url)
    showToast('Ссылка на скачивание скопирована')
  } catch {
    showToast('Не удалось скопировать ссылку', 'err')
  }
}

async function handleDelete(file: FileItem) {
  if (!window.confirm(`Удалить файл «${file.name}»?`)) return
  deletingId.value = file.id
  try {
    await deleteFile(file.id)
    showToast(`Удалён: ${file.name}`)
    await loadFiles(true)
  } catch (err) {
    showToast(err instanceof Error ? err.message : 'Ошибка удаления', 'err')
  } finally {
    deletingId.value = null
  }
}

function toggleTag(tag: string) {
  activeTag.value = activeTag.value === tag ? '' : tag
}

watch(searchQuery, () => {
  if (searchDebounce) window.clearTimeout(searchDebounce)
  searchDebounce = window.setTimeout(() => loadFiles(true), 200)
})

watch(activeTag, () => {
  loadFiles(true)
})

onMounted(async () => {
  try {
    config.value = await fetchConfig()
  } catch {
    // fallback to defaults
  }
  await loadFiles()
  connectSSE()
})

onBeforeUnmount(() => {
  if (eventSource) eventSource.close()
  if (toastTimer) window.clearTimeout(toastTimer)
  if (searchDebounce) window.clearTimeout(searchDebounce)
})
</script>

<template>
  <div
    class="page"
    @dragover.prevent="isDragging = true"
    @dragleave.self="isDragging = false"
    @drop.prevent="onDrop"
  >
    <div v-if="isDragging" class="drop-overlay">
      <div class="drop-box">
        <div class="drop-title">Отпустите файлы для загрузки</div>
        <div class="muted">Максимум {{ config.maxUploadMB }} MB за запрос</div>
      </div>
    </div>

    <header class="header">
      <div class="header-left">
        <div class="logo-mark">AU</div>
        <div>
          <div class="brand-row">
            <h1 class="brand">Agent Uploader</h1>
            <span class="live-pill" :class="{ online: liveConnected }">
              <span class="live-dot" />
              {{ liveConnected ? 'Live' : 'Offline' }}
            </span>
          </div>
          <p class="subtitle">
            {{ files.length }} {{ files.length === 1 ? 'файл' : 'файлов' }} · {{ formatBytes(totalBytes) }}
          </p>
        </div>
      </div>

      <div class="header-actions">
        <button class="btn btn-secondary" @click="apiModalOpen = true">API / cURL</button>
        <button class="btn btn-primary" @click="showUploadPanel = !showUploadPanel">
          {{ showUploadPanel ? 'Скрыть загрузку' : '+ Загрузить' }}
        </button>
      </div>
    </header>

    <main class="container">
      <section v-if="showUploadPanel" class="upload-card">
        <div class="upload-inputs">
          <input
            v-model="uploadNote"
            type="text"
            class="input"
            placeholder="Комментарий к файлу (необязательно)"
          />
          <input
            v-model="uploadTags"
            type="text"
            class="input"
            placeholder="Теги через запятую, например: presentation, pdf"
          />
        </div>
        <div class="upload-dropzone" @click="fileInputRef?.click()">
          <input
            ref="fileInputRef"
            type="file"
            multiple
            class="hidden-input"
            @change="onFileInputChange"
          />
          <div class="dropzone-main">
            {{ uploading ? 'Загрузка...' : 'Нажмите чтобы выбрать файлы или перетащите их сюда' }}
          </div>
          <div class="dropzone-sub">Любые форматы · до {{ config.maxUploadMB }} MB</div>
        </div>
      </section>

      <section class="toolbar">
        <div class="search-wrap">
          <input
            v-model="searchQuery"
            type="search"
            class="input search-input"
            placeholder="Поиск по имени, описанию или тегам..."
          />
        </div>
        <button class="btn btn-ghost" :disabled="loading" @click="loadFiles()">Обновить</button>
      </section>

      <section v-if="allTags.length" class="tag-bar">
        <button
          class="tag-pill"
          :class="{ active: activeTag === '' }"
          @click="activeTag = ''"
        >
          Все
        </button>
        <button
          v-for="tag in allTags"
          :key="tag"
          class="tag-pill"
          :class="{ active: activeTag === tag }"
          @click="toggleTag(tag)"
        >
          #{{ tag }}
        </button>
      </section>

      <div v-if="errorMsg" class="alert-error">{{ errorMsg }}</div>

      <section v-if="loading && !files.length" class="empty-state">
        <p class="muted">Загрузка списка файлов...</p>
      </section>

      <section v-else-if="!files.length" class="empty-state">
        <div class="empty-icon">📂</div>
        <h2 class="empty-title">Пока нет файлов</h2>
        <p class="muted">
          Агент может загрузить файл через HTTP API, или вы можете перетащить файл прямо в это окно.
        </p>
        <button class="btn btn-secondary" @click="apiModalOpen = true">Показать команду cURL</button>
      </section>

      <section v-else class="file-list">
        <article v-for="file in files" :key="file.id" class="file-card">
          <div class="file-main">
            <FileIcon :file="file" />
            <div class="file-info">
              <div class="file-name-row">
                <a
                  :href="`/api/files/${file.id}/download`"
                  class="file-name"
                  :title="file.name"
                  download
                >
                  {{ file.name }}
                </a>
              </div>
              <p v-if="file.note" class="file-note">{{ file.note }}</p>
              <div class="file-meta">
                <span>{{ formatBytes(file.size) }}</span>
                <span>·</span>
                <span :title="formatFullDate(file.createdAt)">
                  {{ formatRelativeTime(file.createdAt) }}
                </span>
                <template v-if="file.tags?.length">
                  <span>·</span>
                  <span class="file-tags">
                    <button
                      v-for="tag in file.tags"
                      :key="tag"
                      class="mini-tag"
                      @click="toggleTag(tag)"
                    >
                      #{{ tag }}
                    </button>
                  </span>
                </template>
              </div>
            </div>
          </div>

          <div class="file-actions">
            <button
              v-if="getPreviewKind(file) !== 'none'"
              class="btn btn-ghost btn-sm"
              @click="previewFile = file"
            >
              Просмотр
            </button>
            <button class="btn btn-ghost btn-sm" @click="handleCopyLink(file)">
              Ссылка
            </button>
            <a :href="`/api/files/${file.id}/download`" class="btn btn-primary btn-sm" download>
              Скачать
            </a>
            <button
              class="btn btn-danger btn-sm"
              :disabled="deletingId === file.id"
              @click="handleDelete(file)"
            >
              Удалить
            </button>
          </div>
        </article>
      </section>
    </main>

    <PreviewModal :file="previewFile" @close="previewFile = null" />
    <ApiHelperModal
      :open="apiModalOpen"
      :base-url="displayBaseUrl"
      :auth-required="config.authRequired"
      @close="apiModalOpen = false"
      @copied="(msg) => showToast(msg)"
    />

    <Transition name="toast">
      <div v-if="toast" class="toast" :class="`toast-${toast.kind}`">
        {{ toast.message }}
      </div>
    </Transition>
  </div>
</template>

<style scoped>
.page {
  min-height: 100vh;
  display: flex;
  flex-direction: column;
}

.header {
  max-width: 1040px;
  width: 100%;
  margin: 0 auto;
  padding: 24px 20px 16px;
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 16px;
  flex-wrap: wrap;
}

.header-left {
  display: flex;
  align-items: center;
  gap: 14px;
}

.logo-mark {
  width: 42px;
  height: 42px;
  border-radius: 11px;
  background: linear-gradient(135deg, #0ea5e9, #6366f1);
  display: flex;
  align-items: center;
  justify-content: center;
  font-weight: 800;
  font-size: 15px;
  letter-spacing: 0.04em;
  color: #fff;
  box-shadow: 0 8px 24px rgba(14, 165, 233, 0.25);
}

.brand-row {
  display: flex;
  align-items: center;
  gap: 10px;
}

.brand {
  margin: 0;
  font-size: 20px;
  font-weight: 700;
  letter-spacing: -0.02em;
}

.subtitle {
  margin: 2px 0 0;
  font-size: 13px;
  color: var(--text-muted);
}

.live-pill {
  display: inline-flex;
  align-items: center;
  gap: 6px;
  font-size: 11.5px;
  padding: 2px 8px;
  border-radius: 999px;
  background: rgba(148, 163, 184, 0.12);
  color: var(--text-muted);
  border: 1px solid var(--border);
}

.live-pill.online {
  background: rgba(34, 197, 94, 0.12);
  color: #4ade80;
  border-color: rgba(34, 197, 94, 0.28);
}

.live-dot {
  width: 7px;
  height: 7px;
  border-radius: 50%;
  background: currentColor;
}

.header-actions {
  display: flex;
  align-items: center;
  gap: 8px;
}

.container {
  max-width: 1040px;
  width: 100%;
  margin: 0 auto;
  padding: 0 20px 48px;
  display: flex;
  flex-direction: column;
  gap: 14px;
}

.upload-card {
  background: var(--surface);
  border: 1px solid var(--border);
  border-radius: var(--radius);
  padding: 16px;
  display: flex;
  flex-direction: column;
  gap: 12px;
}

.upload-inputs {
  display: grid;
  grid-template-columns: 1fr 1fr;
  gap: 10px;
}

@media (max-width: 640px) {
  .upload-inputs {
    grid-template-columns: 1fr;
  }
}

.upload-dropzone {
  border: 1.5px dashed var(--border-strong);
  border-radius: 10px;
  padding: 24px 16px;
  text-align: center;
  cursor: pointer;
  background: rgba(14, 165, 233, 0.04);
  transition: border-color 0.15s ease, background 0.15s ease;
}

.upload-dropzone:hover {
  border-color: var(--accent);
  background: rgba(14, 165, 233, 0.09);
}

.dropzone-main {
  font-size: 14px;
  font-weight: 500;
}

.dropzone-sub {
  margin-top: 4px;
  font-size: 12px;
  color: var(--text-muted);
}

.hidden-input {
  display: none;
}

.toolbar {
  display: flex;
  gap: 10px;
  align-items: center;
}

.search-wrap {
  flex: 1;
}

.tag-bar {
  display: flex;
  flex-wrap: wrap;
  gap: 8px;
}

.tag-pill {
  background: var(--surface);
  border: 1px solid var(--border);
  color: var(--text-muted);
  border-radius: 999px;
  padding: 5px 12px;
  font-size: 12.5px;
  cursor: pointer;
  transition: all 0.15s ease;
}

.tag-pill:hover {
  color: var(--text);
  border-color: var(--border-strong);
}

.tag-pill.active {
  background: rgba(56, 189, 248, 0.16);
  color: var(--accent);
  border-color: rgba(56, 189, 248, 0.4);
}

.alert-error {
  padding: 12px 14px;
  border-radius: 10px;
  background: rgba(239, 68, 68, 0.12);
  border: 1px solid rgba(239, 68, 68, 0.3);
  color: #fca5a5;
  font-size: 13.5px;
}

.empty-state {
  background: var(--surface);
  border: 1px solid var(--border);
  border-radius: var(--radius);
  padding: 56px 24px;
  text-align: center;
  display: flex;
  flex-direction: column;
  align-items: center;
  gap: 10px;
}

.empty-icon {
  font-size: 36px;
}

.empty-title {
  margin: 0;
  font-size: 17px;
  font-weight: 600;
}

.file-list {
  display: flex;
  flex-direction: column;
  gap: 10px;
}

.file-card {
  background: var(--surface);
  border: 1px solid var(--border);
  border-radius: var(--radius);
  padding: 14px 16px;
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 16px;
  transition: border-color 0.15s ease, background 0.15s ease;
}

.file-card:hover {
  border-color: var(--border-strong);
  background: var(--surface-hover);
}

.file-main {
  display: flex;
  align-items: center;
  gap: 14px;
  min-width: 0;
  flex: 1;
}

.file-info {
  min-width: 0;
  flex: 1;
}

.file-name-row {
  display: flex;
  align-items: center;
  gap: 8px;
}

.file-name {
  font-size: 15px;
  font-weight: 600;
  color: var(--text);
  white-space: nowrap;
  overflow: hidden;
  text-overflow: ellipsis;
}

.file-name:hover {
  color: var(--accent);
}

.file-note {
  margin: 3px 0 0;
  font-size: 13px;
  color: #cbd5e1;
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
}

.file-meta {
  margin-top: 5px;
  display: flex;
  align-items: center;
  flex-wrap: wrap;
  gap: 6px;
  font-size: 12px;
  color: var(--text-muted);
}

.file-tags {
  display: inline-flex;
  flex-wrap: wrap;
  gap: 5px;
}

.mini-tag {
  background: rgba(56, 189, 248, 0.12);
  color: #7dd3fc;
  border: none;
  border-radius: 6px;
  padding: 1px 6px;
  font-size: 11.5px;
  cursor: pointer;
}

.mini-tag:hover {
  background: rgba(56, 189, 248, 0.24);
}

.file-actions {
  display: flex;
  align-items: center;
  gap: 8px;
  flex-shrink: 0;
  flex-wrap: wrap;
}

@media (max-width: 720px) {
  .file-card {
    flex-direction: column;
    align-items: stretch;
  }

  .file-actions {
    justify-content: flex-end;
    padding-top: 8px;
    border-top: 1px solid var(--border);
  }
}

.drop-overlay {
  position: fixed;
  inset: 0;
  background: rgba(2, 6, 23, 0.8);
  z-index: 200;
  display: flex;
  align-items: center;
  justify-content: center;
  padding: 24px;
  pointer-events: none;
}

.drop-box {
  border: 2px dashed var(--accent);
  background: var(--surface);
  border-radius: 16px;
  padding: 40px 56px;
  text-align: center;
}

.drop-title {
  font-size: 18px;
  font-weight: 600;
  margin-bottom: 6px;
}

.toast {
  position: fixed;
  right: 20px;
  bottom: 20px;
  padding: 10px 16px;
  border-radius: 10px;
  font-size: 13.5px;
  font-weight: 500;
  z-index: 300;
  box-shadow: 0 12px 32px rgba(0, 0, 0, 0.4);
}

.toast-ok {
  background: #0f172a;
  color: #4ade80;
  border: 1px solid rgba(34, 197, 94, 0.35);
}

.toast-err {
  background: #0f172a;
  color: #f87171;
  border: 1px solid rgba(239, 68, 68, 0.35);
}

.toast-enter-active,
.toast-leave-active {
  transition: all 0.2s ease;
}

.toast-enter-from,
.toast-leave-to {
  opacity: 0;
  transform: translateY(10px);
}
</style>
