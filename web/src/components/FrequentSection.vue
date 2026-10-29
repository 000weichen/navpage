<script setup lang="ts">
import { computed, onBeforeUnmount, onMounted, ref } from 'vue'
import { History } from 'lucide-vue-next'
import { useAppStore } from '../stores/app'
import { matchesTags } from '../utils/tags'
import { topBookmarks, usage, type UsageEntry } from '../utils/usage'
import BookmarkCard from './BookmarkCard.vue'

// 根据本设备的点击记录自动生成的“常用”。
// 排序用打开页面时的快照：点击后卡片不会在鼠标下面重新排列，切回这个标签页时才刷新。
const store = useAppStore()
const snapshot = ref<Record<string, UsageEntry>>({ ...usage.value })
// 移除某个书签（右键“从常用中移除”）需要立即生效，所以只按快照排序、按实时数据过滤
const items = computed(() =>
  topBookmarks(store.groups, snapshot.value).filter((x) => usage.value[x.bookmark.id] && matchesTags(x.bookmark, store.tagFilter)),
)

function onVisible() {
  if (document.visibilityState === 'visible') snapshot.value = { ...usage.value }
}
onMounted(() => document.addEventListener('visibilitychange', onVisible))
onBeforeUnmount(() => document.removeEventListener('visibilitychange', onVisible))
</script>

<template>
  <section v-if="items.length >= 3" class="frequent" aria-labelledby="frequent-title">
    <h2 id="frequent-title" class="title">
      <History :size="18" />
      <span>最近常用</span>
      <span class="hint">根据本设备的访问记录</span>
    </h2>
    <div class="grid">
      <BookmarkCard v-for="x in items" :key="x.bookmark.id" :bookmark="x.bookmark" :group="x.group" in-frequent />
    </div>
  </section>
</template>

<style scoped>
.frequent {
  margin-bottom: 30px;
}
.title {
  display: flex;
  flex-wrap: nowrap;
  align-items: center;
  gap: 8px;
  min-width: 0;
  margin: 0 0 14px;
  font-size: 20px;
  font-weight: 650;
  letter-spacing: -0.01em;
  color: var(--bg-text);
  text-shadow: var(--bg-text-shadow);
}
.title > span:not(.hint) {
  flex-shrink: 0;
  white-space: nowrap;
}
.hint {
  min-width: 0;
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
  font-size: 12px;
  font-weight: 400;
  opacity: 0.65;
}
.grid {
  display: grid;
  grid-template-columns: var(--grid-cols);
  gap: var(--grid-gap);
}
</style>
