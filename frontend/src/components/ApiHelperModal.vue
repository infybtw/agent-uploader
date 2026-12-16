<script setup lang="ts">
import { computed, ref, watch } from 'vue'
import { getSavedToken, saveToken } from '../api'

const props = defineProps<{
  open: boolean
  baseUrl: string
  authRequired: boolean
}>()

const emit = defineEmits<{
  close: []
  copied: [label: string]
}>()

const tokenInput = ref(getSavedToken())

watch(
  () => props.open,
  (isOpen) => {
    if (isOpen) {
      tokenInput.value = getSavedToken()
    }
  }
)

const authFlag = computed(() =>
  props.authRequired ? ` \\\n  -H "X-API-Key: <YOUR_TOKEN>"` : ''
)

const multipartCmd = computed(
  () =>
    `curl -X POST "${props.baseUrl}/api/files"${authFlag.value} \\\n  -F "file=@./presentation.pptx" \\\n  -F "note=Финальная презентация" \\\n  -F "tags=presentation,work"`
)

const rawPutCmd = computed(
  () =>
    `curl -T ./presentation.pptx "${props.baseUrl}/api/upload/presentation.pptx?note=Draft&tags=deck"${authFlag.value}`
)

async function copyText(text: string, label: string) {
  await navigator.clipboard.writeText(text)
  emit('copied', label)
}

function handleSaveToken() {
  saveToken(tokenInput.value)
  emit('copied', 'Токен сохранён')
}
</script>

<template>
  <div v-if="open" class="modal-backdrop" @click.self="emit('close')">
    <div class="modal-panel helper-panel">
      <div class="modal-header">
        <div>
          <h3 class="modal-title">Загрузка через HTTP API</h3>
          <span class="modal-sub">Команды для агента или скриптов</span>
        </div>
        <button class="btn btn-ghost btn-sm" @click="emit('close')">Закрыть</button>
      </div>

      <div class="helper-body">
        <div v-if="authRequired" class="token-box">
          <label class="field-label">API Token (для загрузки и удаления из браузера)</label>
          <div class="token-row">
            <input
              v-model="tokenInput"
              type="password"
              class="input"
              placeholder="Введите API_TOKEN..."
            />
            <button class="btn btn-primary btn-sm" @click="handleSaveToken">Сохранить</button>
          </div>
        </div>

        <div class="cmd-block">
          <div class="cmd-head">
            <span>Multipart (с описанием и тегами)</span>
            <button class="btn btn-ghost btn-xs" @click="copyText(multipartCmd, 'Команда скопирована')">
              Копировать
            </button>
          </div>
          <pre class="cmd-code">{{ multipartCmd }}</pre>
        </div>

        <div class="cmd-block">
          <div class="cmd-head">
            <span>Быстрая загрузка (PUT)</span>
            <button class="btn btn-ghost btn-xs" @click="copyText(rawPutCmd, 'Команда скопирована')">
              Копировать
            </button>
          </div>
          <pre class="cmd-code">{{ rawPutCmd }}</pre>
        </div>
      </div>
    </div>
  </div>
</template>

<style scoped>
.helper-panel {
  width: min(680px, 94vw);
}

.modal-title {
  margin: 0;
  font-size: 16px;
  font-weight: 600;
}

.modal-sub {
  font-size: 12px;
  color: var(--text-muted);
}

.helper-body {
  padding: 16px 20px 20px;
  display: flex;
  flex-direction: column;
  gap: 16px;
}

.token-box {
  padding: 12px;
  border-radius: 10px;
  background: rgba(56, 189, 248, 0.08);
  border: 1px solid rgba(56, 189, 248, 0.25);
  display: flex;
  flex-direction: column;
  gap: 8px;
}

.token-row {
  display: flex;
  gap: 8px;
}

.field-label {
  font-size: 12px;
  color: var(--text-muted);
}

.cmd-block {
  display: flex;
  flex-direction: column;
  gap: 6px;
}

.cmd-head {
  display: flex;
  align-items: center;
  justify-content: space-between;
  font-size: 13px;
  color: var(--text-muted);
}

.cmd-code {
  margin: 0;
  padding: 12px 14px;
  border-radius: 8px;
  background: #0b0f17;
  border: 1px solid var(--border);
  font-family: ui-monospace, SFMono-Regular, Menlo, Monaco, Consolas, monospace;
  font-size: 12.5px;
  line-height: 1.5;
  overflow-x: auto;
  color: #e2e8f0;
}
</style>
