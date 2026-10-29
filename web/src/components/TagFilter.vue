<script setup lang="ts">
import { computed, nextTick, onMounted, ref, watch } from 'vue'
import { useAppStore } from '../stores/app'
import { collectTags, visibleTags } from '../utils/tags'

const store = useAppStore()
const expanded = ref(false)
const bar = ref<HTMLElement | null>(null)
/** 默认只露出用量最高的 8 个，其余收进 +N。 */
const limit = 8
const hint = '可多选，显示包含任一标签的书签，并与搜索结果叠加'

const tags = computed(() => {
  const all = collectTags(store.groups)
  const known = new Set(all.map((item) => item.tag))
  for (const tag of store.tagFilter) {
    if (!known.has(tag)) all.push({ tag, count: 0 })
  }
  return all
})

const visible = computed(() => visibleTags(tags.value, store.tagFilter, limit, expanded.value))
const selectedVisible = computed(() => visible.value.filter((item) => store.tagFilter.includes(item.tag)))
const restVisible = computed(() => visible.value.filter((item) => !store.tagFilter.includes(item.tag)))

const hiddenCount = computed(() => Math.max(0, tags.value.length - visible.value.length))

/** 窄屏横滑后，筛选或展开变化会把选中标签重新排到行首，需要回到起点才能看见。 */
function scrollTagbarToStart() {
  const el = bar.value
  if (!el) return
  const reduce = window.matchMedia?.('(prefers-reduced-motion: reduce)')?.matches ?? false
  el.scrollTo({ left: 0, behavior: reduce ? 'auto' : 'smooth' })
}

function revealStart() {
  void nextTick(scrollTagbarToStart)
}

watch(() => store.tagFilter.join('\u0000'), revealStart)
watch(expanded, revealStart)
onMounted(() => {
  if (store.tagFilter.length) revealStart()
})
</script>

<template>
  <div v-if="tags.length" ref="bar" class="tagbar" role="group" aria-label="按标签筛选" :title="hint">
    <button
      v-for="item in selectedVisible"
      :key="item.tag"
      type="button"
      class="tag on"
      :aria-pressed="true"
      @click="store.toggleTagFilter(item.tag)"
    >
      {{ item.tag }}
      <span class="n">{{ item.count }}</span>
    </button>
    <button v-if="selectedVisible.length" type="button" class="clear" @click="store.clearTagFilter()">清除</button>
    <button
      v-for="item in restVisible"
      :key="item.tag"
      type="button"
      class="tag"
      :aria-pressed="false"
      @click="store.toggleTagFilter(item.tag)"
    >
      {{ item.tag }}
      <span class="n">{{ item.count }}</span>
    </button>
    <button v-if="hiddenCount" type="button" class="tag more" :aria-expanded="false" @click="expanded = true">
      +{{ hiddenCount }}
    </button>
    <button v-else-if="expanded && tags.length > limit" type="button" class="tag more" :aria-expanded="true" @click="expanded = false">
      收起
    </button>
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
  scroll-snap-align: start;
}
.tag.on {
  background: var(--primary);
  border-color: transparent;
  color: var(--on-primary);
  font-weight: 600;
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
  flex-shrink: 0;
  height: 24px;
  padding: 0 8px;
  border-color: transparent;
  background: transparent;
  font-size: 12px;
  opacity: 0.9;
}
.clear:hover {
  background: rgba(255, 255, 255, 0.14);
}
.more {
  flex-shrink: 0;
  background: transparent;
}
@media (max-width: 640px) {
  .tagbar {
    flex-wrap: nowrap;
    overflow-x: auto;
    scroll-snap-type: x proximity;
    scrollbar-width: none;
    margin-right: -14px;
    margin-left: -14px;
    padding: 0 14px 2px;
    scroll-padding-inline: 14px;
    -webkit-mask-image: linear-gradient(to right, transparent, #000 12px, #000 calc(100% - 12px), transparent);
    mask-image: linear-gradient(to right, transparent, #000 12px, #000 calc(100% - 12px), transparent);
  }
  .tagbar::-webkit-scrollbar {
    display: none;
  }
  .tag,
  .clear {
    flex-shrink: 0;
  }
}
</style>
