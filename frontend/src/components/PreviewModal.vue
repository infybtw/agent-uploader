<script setup lang="ts">
import { computed, onBeforeUnmount, onMounted, ref, watch } from 'vue'
import type { FileItem } from '../types'
import { formatBytes, getPreviewKind } from '../utils'

const props = defineProps<{ file: FileItem | null }>()
const emit = defineEmits<{ close: [] }>()

const textContent = ref('')
const textLoading = ref(false)
const textError = ref('')

const kind = computed(() => (props.file ? getPreviewKind(props.file) : 'none'))
const previewSrc = computed(() => (props.file ? `/api/files/${props.file.id}/preview` : ''))
const downloadSrc = computed(() => (props.file ? `/api/files/${props.file.id}/download` : ''))

watch(
  () => props.file,
  async (file) => {
    textContent.value = ''
    textError.value = ''
    if (!file || getPreviewKind(file) !== 'text') return
    if (file.size > 2 * 1024 * 1024) {
      textError.value = 'File is too large for inline text preview (> 2 MB). Please download it.'
      return
    }
    textLoading.value = true
    try {
      const res = await fetch(`/api/files/${file.id}/preview`)
      if (!res.ok) throw new Error('Failed to load file content')
      textContent.value = await res.text()
    } catch (err) {
      textError.value = err instanceof Error ? err.message : 'Failed to load file'
    } finally {
      textLoading.value = false
    }
  },
  { immediate: true }
)

function onKeydown(e: KeyboardEvent) {
  if (e.key === 'Escape' && props.file) {
    emit('close')
  }
}

onMounted(() => window.addEventListener('keydown', onKeydown))
onBeforeUnmount(() => window.removeEventListener('keydown', onKeydown))
</script>

<template>
  <div v-if="file" class="modal-backdrop" @click.self="emit('close')">
    <div class="modal-panel preview-panel">
      <div class="modal-header">
        <div class="modal-title-wrap">
          <h3 class="modal-title">{{ file.name }}</h3>
          <span class="modal-sub">{{ formatBytes(file.size) }} · {{ file.contentType }}</span>
        </div>
        <div class="modal-actions">
          <a :href="downloadSrc" class="btn btn-primary btn-sm" download>Download</a>
          <button class="btn btn-ghost btn-sm" @click="emit('close')">Close</button>
        </div>
      </div>

      <div class="preview-body">
        <img v-if="kind === 'image'" :src="previewSrc" :alt="file.name" class="preview-image" />

        <iframe
          v-else-if="kind === 'pdf'"
          :src="previewSrc"
          class="preview-pdf"
          title="PDF Preview"
        />

        <video v-else-if="kind === 'video'" :src="previewSrc" controls class="preview-video" />

        <audio v-else-if="kind === 'audio'" :src="previewSrc" controls class="preview-audio" />

        <div v-else-if="kind === 'text'" class="preview-text-wrap">
          <p v-if="textLoading" class="muted">Loading...</p>
          <p v-else-if="textError" class="error-text">{{ textError }}</p>
          <pre v-else class="preview-code">{{ textContent }}</pre>
        </div>

        <div v-else class="preview-fallback">
          <p class="muted">Preview is not available for this file type.</p>
          <a :href="downloadSrc" class="btn btn-primary" download>Download File</a>
        </div>
      </div>
    </div>
  </div>
</template>

<style scoped>
.preview-panel {
  width: min(980px, 94vw);
  max-height: 90vh;
  display: flex;
  flex-direction: column;
}

.modal-title-wrap {
  min-width: 0;
}

.modal-title {
  margin: 0;
  font-size: 16px;
  font-weight: 600;
  white-space: nowrap;
  overflow: hidden;
  text-overflow: ellipsis;
}

.modal-sub {
  font-size: 12px;
  color: var(--text-muted);
}

.modal-actions {
  display: flex;
  gap: 8px;
  flex-shrink: 0;
}

.preview-body {
  padding: 16px;
  overflow: auto;
  flex: 1;
  display: flex;
  align-items: center;
  justify-content: center;
  background: rgba(0, 0, 0, 0.25);
}

.preview-image {
  max-width: 100%;
  max-height: 74vh;
  border-radius: 8px;
  object-fit: contain;
}

.preview-pdf {
  width: 100%;
  height: 74vh;
  border: none;
  border-radius: 8px;
  background: #fff;
}

.preview-video {
  max-width: 100%;
  max-height: 74vh;
  border-radius: 8px;
}

.preview-audio {
  width: 100%;
  max-width: 520px;
}

.preview-text-wrap {
  width: 100%;
  align-self: stretch;
}

.preview-code {
  margin: 0;
  padding: 16px;
  background: #0b0f17;
  border: 1px solid var(--border);
  border-radius: 8px;
  font-family: ui-monospace, SFMono-Regular, Menlo, Monaco, Consolas, monospace;
  font-size: 13px;
  line-height: 1.5;
  overflow: auto;
  max-height: 72vh;
  white-space: pre-wrap;
  word-break: break-word;
}

.preview-fallback {
  display: flex;
  flex-direction: column;
  align-items: center;
  gap: 12px;
  padding: 40px 16px;
}

.error-text {
  color: #f87171;
}
</style>
