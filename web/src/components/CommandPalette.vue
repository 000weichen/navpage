<script setup lang="ts">
import { computed, nextTick, ref, useId, watch } from 'vue'
import { CornerDownLeft, Folder } from 'lucide-vue-next'
import { useAppStore } from '../stores/app'
import { useUiStore } from '../stores/ui'
import type { Bookmark, Group } from '../types'
import { groupScore, searchBookmarks } from '../utils/fuzzy'
import { matchesTags } from '../utils/tags'
import { hostOf } from '../utils/network'
import { loadPinyin, pinyinReady } from '../utils/pinyin'
import { recordVisit, scoreOf, usage } from '../utils/usage'
import BookmarkIcon from './BookmarkIcon.vue'
import GroupIcon from './GroupIcon.vue'

const store = useAppStore()
const ui = useUiStore()
const query = ref('')
const active = ref(0)
const input = ref<HTMLInputElement | null>(null)
const listEl = ref<HTMLElement | null>(null)
const listId = useId()

type Item = { kind: 'group'; group: Group } | { kind: 'bookmark'; bookmark: Bookmark; group: Group }

const items = computed<Item[]>(() => {
  const q = query.value.trim()
  if (!q) {
    // 没有输入时按本设备的使用频率排序，常用的排在最前面
    const now = Date.now()
    const all = store.groups.flatMap((g) => g.bookmarks.map((b) => ({ kind: 'bookmark' as const, bookmark: b, group: g })))
      .filter((x) => matchesTags(x.bookmark, store.tagFilter))
    return all
      .map((x, i) => ({ x, i, s: scoreOf(usage.value[x.bookmark.id], now) }))
      .sort((a, b) => b.s - a.s || a.i - b.i)
      .slice(0, 40)
      .map((y) => y.x)
  }
  void pinyinReady.value
  const groups = store.groups
    .map((g) => ({ g, s: groupScore(q, g.name) }))
    .filter((x) => x.s > 0)
    .sort((a, b) => b.s - a.s)
    .slice(0, 3)
    .map((x) => ({ kind: 'group' as const, group: x.g }))
  const bookmarks = searchBookmarks(store.groups, q, 30, store.tagFilter).map((h) => ({ kind: 'bookmark' as const, bookmark: h.bookmark, group: h.group }))
  return [...bookmarks, ...groups]
})

watch(query, () => (active.value = 0))
watch(
  () => ui.paletteOpen,
  async (open) => {
    if (!open) return
    void loadPinyin()
    query.value = ''
    active.value = 0
    await nextTick()
    input.value?.focus()
  },
)

function close() {
  ui.paletteOpen = false
}

function run(item: Item | undefined, newTab = false) {
  if (!item) return
  close()
  if (item.kind === 'group') {
    store.selectGroup(item.group.id)
    return
  }
  const url = store.hrefOf(item.bookmark)
  recordVisit(item.bookmark.id)
  if (newTab || item.bookmark.newTab) window.open(url, '_blank', 'noopener,noreferrer')
  else location.href = url
}

async function scrollActive() {
  await nextTick()
  listEl.value?.querySelector<HTMLElement>('[aria-selected="true"]')?.scrollIntoView({ block: 'nearest' })
}

function onKeydown(e: KeyboardEvent) {
  const n = items.value.length
  if (e.key === 'ArrowDown') {
    e.preventDefault()
    if (n) active.value = (active.value + 1) % n
    void scrollActive()
  } else if (e.key === 'ArrowUp') {
    e.preventDefault()
    if (n) active.value = (active.value - 1 + n) % n
    void scrollActive()
  } else if (e.key === 'Enter') {
    e.preventDefault()
    run(items.value[active.value], e.ctrlKey || e.metaKey)
  } else if (e.key === 'Escape') {
    e.preventDefault()
    close()
  }
}
</script>

<template>
  <Teleport to="body">
    <div v-if="ui.paletteOpen" class="overlay" @mousedown.self="close">
      <div class="palette" role="dialog" aria-modal="true" aria-label="快速跳转">
        <input
          ref="input"
          v-model="query"
          class="q"
          placeholder="输入书签或分组名称…"
          role="combobox"
          aria-expanded="true"
          :aria-controls="listId"
          :aria-activedescendant="items.length ? `${listId}-${active}` : undefined"
          autocomplete="off"
          @keydown="onKeydown"
        />
        <ul :id="listId" ref="listEl" class="list" role="listbox">
          <li
            v-for="(it, i) in items"
            :id="`${listId}-${i}`"
            :key="it.kind + (it.kind === 'group' ? it.group.id : it.bookmark.id)"
            role="option"
            :aria-selected="i === active"
            :class="{ active: i === active }"
            @mousemove="active = i"
            @click="run(it)"
          >
            <template v-if="it.kind === 'bookmark'">
              <span class="fav"><BookmarkIcon :icon="it.bookmark.icon" :title="it.bookmark.title" :size="26" /></span>
              <span class="t">{{ it.bookmark.title }}</span>
              <span class="u">{{ hostOf(store.hrefOf(it.bookmark)) }}</span>
              <span class="g">{{ it.group.name }}</span>
            </template>
            <template v-else>
              <span class="gi"><GroupIcon :icon="it.group.icon" :size="18" /></span>
              <span class="t">切换到分组：{{ it.group.name }}</span>
              <Folder class="u" :size="14" />
            </template>
          </li>
          <li v-if="!items.length" class="empty">没有匹配的结果</li>
        </ul>
        <footer class="foot">
          <span>↑↓ 选择</span>
          <span><CornerDownLeft :size="12" /> 打开</span>
          <span>Ctrl+Enter 新标签页</span>
          <span>Esc 关闭</span>
        </footer>
      </div>
    </div>
  </Teleport>
</template>

<style scoped>
.overlay {
  position: fixed;
  inset: 0;
  z-index: 120;
  display: flex;
  justify-content: center;
  align-items: flex-start;
  padding: 12vh 16px 16px;
  background: rgba(0, 0, 0, 0.35);
}
.palette {
  width: min(620px, 100%);
  max-height: 70vh;
  display: flex;
  flex-direction: column;
  border-radius: var(--radius-lg);
  background: var(--panel-bg);
  color: var(--panel-fg);
  border: 1px solid var(--panel-border);
  box-shadow: var(--elev-4);
  overflow: hidden;
}
.q {
  flex-shrink: 0;
  height: 54px;
  padding: 0 20px;
  border: none;
  border-bottom: 1px solid var(--panel-border);
  background: transparent;
  outline: none;
  font-size: 16px;
}
.list {
  list-style: none;
  margin: 0;
  padding: 6px;
  overflow-y: auto;
  min-height: 0;
}
.fav {
  display: inline-flex;
  flex-shrink: 0;
  align-items: center;
  justify-content: center;
  width: 26px;
  height: 26px;
  border-radius: 7px;
  background: #fff;
  box-shadow: inset 0 0 0 0.5px rgba(0, 0, 0, 0.08);
  overflow: hidden;
}
.fav :deep(.bicon) {
  width: 26px;
  height: 26px;
  border-radius: 7px;
  background: transparent;
}
.fav :deep(img) {
  width: 66%;
  height: 66%;
}
.list li {
  display: flex;
  align-items: center;
  gap: 10px;
  padding: 8px 12px;
  border-radius: 10px;
  cursor: pointer;
}
.list li.active {
  background: rgba(var(--primary-rgb), 0.14);
}
.gi {
  width: 26px;
  display: flex;
  justify-content: center;
}
.t {
  font-weight: 500;
  white-space: nowrap;
  overflow: hidden;
  text-overflow: ellipsis;
}
.u {
  flex: 1;
  min-width: 0;
  color: var(--panel-muted);
  font-size: 12px;
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
}
.g {
  font-size: 12px;
  padding: 1px 8px;
  border-radius: 6px;
  background: var(--input-bg);
  color: var(--panel-muted);
}
.empty {
  justify-content: center;
  color: var(--panel-muted);
  cursor: default;
}
.foot {
  display: flex;
  flex-shrink: 0;
  gap: 16px;
  padding: 8px 16px;
  border-top: 1px solid var(--panel-border);
  font-size: 12px;
  color: var(--panel-muted);
}
.foot span {
  display: inline-flex;
  align-items: center;
  gap: 4px;
}
@media (max-width: 640px) {
  .foot {
    display: none;
  }
}
</style>
