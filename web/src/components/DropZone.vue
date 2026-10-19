<script setup lang="ts">
import { ref } from 'vue'
import { useDropZone } from '../composables/useSortable'

defineProps<{ groupId: string; active: boolean }>()
const el = ref<HTMLElement | null>(null)
useDropZone(el, 'bookmarks')
</script>

<template>
  <div ref="el" class="drop-zone" :class="{ active }" :data-group-id="groupId" aria-hidden="true" />
</template>

<style scoped>
.drop-zone {
  position: absolute;
  inset: 0;
  border-radius: 10px;
  pointer-events: none;
}
.drop-zone.active {
  pointer-events: auto;
  outline: 2px dashed rgba(var(--primary-rgb), 0.7);
  outline-offset: -2px;
}
/* 拖入的卡片只是临时放在这里，松手后会被移回原处 */
.drop-zone > :deep(*) {
  display: none !important;
}
</style>
