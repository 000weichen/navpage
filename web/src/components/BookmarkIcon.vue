<script setup lang="ts">
import { computed, ref, watch } from 'vue'
import type { BookmarkIcon } from '../types'
import { letterColor } from '../utils/theme'

const props = defineProps<{ icon: BookmarkIcon; title: string; size?: number }>()

const failed = ref(false)
watch(() => props.icon.value, () => (failed.value = false))

const src = computed(() => {
  const { type, value } = props.icon
  if (type === 'letter' || !value) return ''
  return value
})

const letter = computed(() => {
  if (props.icon.type === 'letter' && props.icon.value) return props.icon.value
  const t = props.title.trim()
  return t ? [...t][0].toUpperCase() : '?'
})

const style = computed(() => (props.size ? { width: `${props.size}px`, height: `${props.size}px` } : {}))
</script>

<template>
  <span class="bicon" :style="style" aria-hidden="true">
    <img v-if="src && !failed" :src="src" alt="" loading="lazy" referrerpolicy="no-referrer" draggable="false" @error="failed = true" />
    <span v-else class="letter" :style="{ background: letterColor(title || letter), fontSize: letter.length > 2 ? '0.32em' : '0.45em' }">
      {{ letter }}
    </span>
  </span>
</template>

<style scoped>
.bicon {
  width: var(--icon-size);
  height: var(--icon-size);
  flex-shrink: 0;
  display: inline-flex;
  align-items: center;
  justify-content: center;
  border-radius: var(--radius-sm);
  overflow: hidden;
  font-size: var(--icon-size);
}
img {
  width: 100%;
  height: 100%;
  object-fit: contain;
}
.letter {
  width: 100%;
  height: 100%;
  display: flex;
  align-items: center;
  justify-content: center;
  color: #fff;
  font-weight: 600;
  line-height: 1;
  user-select: none;
}
</style>
