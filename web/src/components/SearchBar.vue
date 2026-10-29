<script setup lang="ts">
import { computed, ref, useId, watch } from 'vue'
import { ChevronDown, Search } from 'lucide-vue-next'
import { useAppStore } from '../stores/app'
import { searchBookmarks, type SearchHit } from '../utils/fuzzy'
import { readLocal, writeLocal } from '../utils/local'
import { hostOf } from '../utils/network'
import { loadPinyin, pinyinReady } from '../utils/pinyin'
import { recordVisit } from '../utils/usage'
import { looksLikeUrl } from '../utils/validate'
import BookmarkIcon from './BookmarkIcon.vue'

const store = useAppStore()
const input = ref<HTMLInputElement | null>(null)
// 触屏设备没有键盘快捷键，占位文字里不提示「按 / 聚焦」
const hasKeyboard = typeof matchMedia === 'function' && matchMedia('(pointer: fine)').matches
const query = ref('')
const focused = ref(false)
const active = ref(-1)
const enginesOpen = ref(false)
const listId = useId()

const search = computed(() => store.settings.search)
// 访客选择的引擎只记在本设备（管理员的选择会保存为所有人的默认引擎）
const localEngine = ref(readLocal('np.engine'))
const engine = computed(() => {
  const list = search.value.engines
  const id = !store.admin && localEngine.value ? localEngine.value : search.value.engine
  return list.find((e) => e.id === id) ?? list.find((e) => e.id === search.value.engine) ?? list[0]
})
const hits = computed<SearchHit[]>(() => {
  void pinyinReady.value // 拼音库加载完成后重新计算
  return searchBookmarks(store.groups, query.value, 6, store.tagFilter)
})
const showList = computed(() => focused.value && hits.value.length > 0)

watch(query, () => (active.value = -1))

function open(url: string, newTab: boolean) {
  if (newTab) window.open(url, '_blank', 'noopener,noreferrer')
  else location.href = url
}

function openHit(h: SearchHit) {
  recordVisit(h.bookmark.id)
  open(store.hrefOf(h.bookmark), h.bookmark.newTab)
  query.value = ''
}

function submit() {
  const q = query.value.trim()
  if (!q) return
  if (active.value >= 0 && hits.value[active.value]) return openHit(hits.value[active.value])
  if (looksLikeUrl(q)) {
    open(/^https?:\/\//i.test(q) ? q : `https://${q}`, search.value.newTab)
  } else if (engine.value) {
    open(engine.value.url.replace(/%s/g, encodeURIComponent(q)), search.value.newTab)
  }
  query.value = ''
}

function onKeydown(e: KeyboardEvent) {
  const n = hits.value.length
  if (e.key === 'ArrowDown' && n) {
    e.preventDefault()
    active.value = (active.value + 1) % n
  } else if (e.key === 'ArrowUp' && n) {
    e.preventDefault()
    active.value = active.value <= 0 ? n - 1 : active.value - 1
  } else if (e.key === 'Escape') {
    if (query.value) query.value = ''
    else input.value?.blur()
  } else if (e.key === 'Tab' && e.shiftKey === false && search.value.engines.length > 1 && !query.value) {
    // 空输入时按 Tab 切换搜索引擎
    e.preventDefault()
    const list = search.value.engines
    const i = list.findIndex((x) => x.id === engine.value?.id)
    selectEngine(list[(i + 1) % list.length].id)
  }
}

// 管理员切换会保存为默认引擎；访客切换记在本设备，刷新后仍然有效
function selectEngine(id: string) {
  enginesOpen.value = false
  if (store.admin) {
    search.value.engine = id
  } else {
    localEngine.value = id
    writeLocal('np.engine', id)
  }
}

function onBlur() {
  // 延迟以便点击候选项
  setTimeout(() => (focused.value = false), 150)
}

defineExpose({ focus: () => input.value?.focus() })
</script>

<template>
  <form v-if="search.enabled" class="search" role="search" @submit.prevent="submit">
    <div class="box glass">
      <div class="engine">
        <button
          type="button"
          class="engine-btn"
          :aria-expanded="enginesOpen"
          aria-haspopup="listbox"
          :aria-label="`搜索引擎：${engine?.name}，点击切换`"
          @click="enginesOpen = !enginesOpen"
        >
          <span>{{ engine?.name }}</span>
          <ChevronDown :size="14" />
        </button>
        <ul v-if="enginesOpen" class="engine-list" role="listbox" aria-label="选择搜索引擎">
          <li v-for="e in search.engines" :key="e.id">
            <button type="button" role="option" :aria-selected="e.id === engine?.id" @click="selectEngine(e.id)">
              {{ e.name }}
            </button>
          </li>
        </ul>
      </div>
      <input
        ref="input"
        v-model="query"
        class="q"
        type="search"
        :placeholder="`搜索书签或使用 ${engine?.name ?? ''} 搜索${hasKeyboard ? '，按 / 聚焦' : ''}`"
        aria-label="搜索"
        autocomplete="off"
        role="combobox"
        :aria-expanded="showList"
        :aria-controls="listId"
        :aria-activedescendant="active >= 0 ? `${listId}-${active}` : undefined"
        @focus="focused = true; loadPinyin()"
        @blur="onBlur"
        @keydown="onKeydown"
      />
      <button type="submit" class="go" aria-label="搜索">
        <Search :size="18" />
      </button>
    </div>
    <ul v-if="showList" :id="listId" class="hits" role="listbox" aria-label="匹配的书签">
      <li
        v-for="(h, i) in hits"
        :id="`${listId}-${i}`"
        :key="h.bookmark.id"
        role="option"
        :aria-selected="i === active"
        :class="{ active: i === active }"
        @mousedown.prevent="openHit(h)"
        @mouseenter="active = i"
      >
        <BookmarkIcon :icon="h.bookmark.icon" :title="h.bookmark.title" :size="24" />
        <span class="t">{{ h.bookmark.title }}</span>
        <span class="u">{{ hostOf(store.hrefOf(h.bookmark)) }}</span>
        <span class="g">{{ h.group.name }}</span>
      </li>
    </ul>
  </form>
</template>

<style scoped>
.search {
  position: relative;
  max-width: 640px;
  margin: 0 auto 14px;
  z-index: 15;
}
.box {
  display: flex;
  align-items: center;
  height: 50px;
  border-radius: 25px;
  padding: 0 6px 0 6px;
  color: var(--fg);
}
:global([data-card='transparent']) .box {
  background: rgba(255, 255, 255, 0.2);
  border-color: rgba(255, 255, 255, 0.3);
}
.engine {
  position: relative;
}
.engine-btn {
  display: flex;
  align-items: center;
  gap: 4px;
  height: 38px;
  padding: 0 10px 0 14px;
  border: none;
  border-radius: 19px;
  background: transparent;
  color: inherit;
  cursor: pointer;
  font-size: 13px;
  white-space: nowrap;
}
.engine-btn:hover {
  background: var(--hover-bg);
}
.engine-list {
  position: absolute;
  top: calc(100% + 8px);
  left: 0;
  min-width: 140px;
  list-style: none;
  margin: 0;
  padding: 6px;
  border-radius: var(--radius);
  background: var(--panel-bg);
  color: var(--panel-fg);
  border: 1px solid var(--panel-border);
  box-shadow: var(--elev-3);
}
.engine-list button {
  width: 100%;
  padding: 8px 10px;
  border: none;
  border-radius: 8px;
  background: transparent;
  text-align: left;
  cursor: pointer;
}
.engine-list button:hover,
.engine-list button[aria-selected='true'] {
  background: var(--hover-bg);
}
.q {
  flex: 1;
  min-width: 0;
  height: 100%;
  border: none;
  background: transparent;
  outline: none;
  padding: 0 8px;
  font-size: 15px;
}
.q::placeholder {
  color: var(--fg-muted);
}
@media (max-width: 640px) {
  /* 小于 16px 时 iOS Safari 聚焦会自动放大页面 */
  .q {
    font-size: 16px;
  }
}
.q::-webkit-search-cancel-button {
  display: none;
}
.go {
  width: 38px;
  height: 38px;
  border: none;
  border-radius: 50%;
  background: var(--primary);
  color: var(--on-primary);
  display: flex;
  align-items: center;
  justify-content: center;
  cursor: pointer;
}
.hits {
  position: absolute;
  top: calc(100% + 8px);
  left: 0;
  right: 0;
  list-style: none;
  margin: 0;
  padding: 6px;
  border-radius: var(--radius);
  background: var(--panel-bg);
  color: var(--panel-fg);
  border: 1px solid var(--panel-border);
  box-shadow: var(--elev-3);
}
.hits li {
  display: flex;
  align-items: center;
  gap: 10px;
  padding: 8px 10px;
  border-radius: 10px;
  cursor: pointer;
}
.hits li.active {
  background: var(--hover-bg);
}
.t {
  font-weight: 500;
  white-space: nowrap;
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
  white-space: nowrap;
}
</style>
