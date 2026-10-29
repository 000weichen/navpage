<script setup lang="ts">
import { computed } from 'vue'
import { X } from 'lucide-vue-next'
import { useAppStore } from '../stores/app'
import { collectTags } from '../utils/tags'

const store = useAppStore()

const tags = computed(() => {
  const all = collectTags(store.groups)
  const known = new Set(all.map((item) => item.tag))
  for (const tag of store.tagFilter) {
    if (!known.has(tag)) all.push({ tag, count: 0 })
  }
  return all
})
</script>

<template>
  <div v-if="tags.length" class="tagbar" role="group" aria-label="按标签筛选">
    <button
      v-for="item in tags"
      :key="item.tag"
      type="button"
      class="tag"
      :class="{ on: store.tagFilter.includes(item.tag) }"
      :aria-pressed="store.tagFilter.includes(item.tag)"
      @click="store.toggleTagFilter(item.tag)"
    >
      {{ item.tag }}
      <span class="n">{{ item.count }}</span>
    </button>
    <button v-if="store.tagFilter.length" type="button" class="clear" @click="store.clearTagFilter()">
      <X :size="13" /> 清除
    </button>
    <p class="hint">可多选，显示包含任一标签的书签，并与搜索结果叠加</p>
  </div>
</template>

<style scoped>
.tagbar {
  display: flex;
  flex-wrap: wrap;
  align-items: center;
  gap: 6px;
  margin: 0 0 16px;
}
.tag,
.clear {
  display: inline-flex;
  align-items: center;
  gap: 4px;
  max-width: 100%;
  height: 28px;
  padding: 0 10px;
  border-radius: 999px;
  border: 1px solid rgba(255, 255, 255, 0.22);
  background: rgba(255, 255, 255, 0.14);
  color: var(--bg-text);
  text-shadow: var(--bg-text-shadow);
  cursor: pointer;
  font-size: 12px;
}
.tag.on {
  background: var(--primary);
  border-color: transparent;
  color: var(--on-primary);
  text-shadow: none;
}
.n {
  font-variant-numeric: tabular-nums;
  opacity: 0.75;
}
.tag.on .n {
  opacity: 0.9;
}
.clear {
  background: transparent;
}
.hint {
  flex-basis: 100%;
  margin: 0;
  font-size: 12px;
  color: var(--bg-text);
  text-shadow: var(--bg-text-shadow);
  opacity: 0.75;
}
@media (max-width: 640px) {
  .hint {
    display: none;
  }
}
</style>
