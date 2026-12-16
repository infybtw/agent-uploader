<script setup lang="ts">
import { computed } from 'vue'
import type { FileItem } from '../types'
import { getFileCategory } from '../utils'

const props = defineProps<{ file: FileItem }>()

const category = computed(() => getFileCategory(props.file))

const labelMap: Record<string, string> = {
  slides: 'SLIDE',
  pdf: 'PDF',
  image: 'IMG',
  archive: 'ZIP',
  code: 'TXT',
  media: 'MEDIA',
  doc: 'DOC',
  other: 'FILE',
}

const badgeText = computed(() => {
  const ext = props.file.name.split('.').pop()?.toUpperCase()
  if (ext && ext.length <= 4 && ext !== props.file.name.toUpperCase()) {
    return ext
  }
  return labelMap[category.value] || 'FILE'
})
</script>

<template>
  <div class="file-icon" :class="`cat-${category}`" :title="file.contentType">
    <span>{{ badgeText }}</span>
  </div>
</template>

<style scoped>
.file-icon {
  width: 44px;
  height: 44px;
  border-radius: 10px;
  display: flex;
  align-items: center;
  justify-content: center;
  font-size: 11px;
  font-weight: 700;
  letter-spacing: 0.04em;
  flex-shrink: 0;
  border: 1px solid transparent;
}

.cat-slides {
  background: rgba(249, 115, 22, 0.14);
  color: #fb923c;
  border-color: rgba(249, 115, 22, 0.28);
}

.cat-pdf {
  background: rgba(239, 68, 68, 0.14);
  color: #f87171;
  border-color: rgba(239, 68, 68, 0.28);
}

.cat-image {
  background: rgba(168, 85, 247, 0.14);
  color: #c084fc;
  border-color: rgba(168, 85, 247, 0.28);
}

.cat-archive {
  background: rgba(234, 179, 8, 0.14);
  color: #facc15;
  border-color: rgba(234, 179, 8, 0.28);
}

.cat-code {
  background: rgba(56, 189, 248, 0.14);
  color: #38bdf8;
  border-color: rgba(56, 189, 248, 0.28);
}

.cat-media {
  background: rgba(236, 72, 153, 0.14);
  color: #f472b6;
  border-color: rgba(236, 72, 153, 0.28);
}

.cat-doc {
  background: rgba(59, 130, 246, 0.14);
  color: #60a5fa;
  border-color: rgba(59, 130, 246, 0.28);
}

.cat-other {
  background: rgba(148, 163, 184, 0.14);
  color: #94a3b8;
  border-color: rgba(148, 163, 184, 0.28);
}
</style>
