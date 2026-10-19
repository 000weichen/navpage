<script setup lang="ts">
import { computed } from 'vue'
import { Copy, ExternalLink, FolderInput, Pencil, Trash2 } from 'lucide-vue-next'
import type { Bookmark, Group } from '../types'
import { useAppStore } from '../stores/app'
import { errMsg, useUiStore, type MenuItem } from '../stores/ui'
import BookmarkIcon from './BookmarkIcon.vue'

const props = defineProps<{ bookmark: Bookmark; group: Group }>()
const store = useAppStore()
const ui = useUiStore()

const href = computed(() => store.hrefOf(props.bookmark))
const layout = computed(() => store.settings.theme.cardLayout)
const showDesc = computed(() => store.settings.theme.showDesc && layout.value === 'row' && !!props.bookmark.description)
const status = computed(() => (store.admin && props.bookmark.statusCheck ? store.status[props.bookmark.id] : undefined))
const statusLabel = computed(() => {
  const s = status.value
  if (!s) return ''
  return s.online ? `在线（HTTP ${s.code}，${s.latency}ms）` : `离线：${s.error || '无法访问'}`
})
const tooltip = computed(() => {
  const b = props.bookmark
  return [b.title, b.description, href.value, statusLabel.value].filter(Boolean).join('\n')
})

function onClick(e: MouseEvent) {
  if (store.editMode) {
    e.preventDefault()
    ui.editBookmark(props.bookmark, props.group.id)
  }
}

async function copyLink() {
  try {
    await navigator.clipboard.writeText(href.value)
    ui.toast('链接已复制', 'success')
  } catch {
    ui.toast('复制失败，浏览器不允许访问剪贴板', 'error')
  }
}

async function remove() {
  if (!(await ui.confirm(`确定删除书签「${props.bookmark.title}」吗？`, { danger: true, confirmText: '删除' }))) return
  try {
    await store.deleteBookmark(props.bookmark.id)
    ui.toast('已删除', 'success')
  } catch (e) {
    ui.toast(errMsg(e), 'error')
  }
}

async function moveTo(g: Group) {
  try {
    await store.moveBookmark(props.bookmark, g.id)
    ui.toast(`已移动到「${g.name}」`, 'success')
  } catch (e) {
    ui.toast(errMsg(e), 'error')
  }
}

function onContextMenu(e: MouseEvent) {
  e.preventDefault()
  const items: MenuItem[] = [
    { label: '在新标签页打开', icon: ExternalLink, action: () => window.open(href.value, '_blank', 'noopener,noreferrer') },
    { label: '复制链接', icon: Copy, action: copyLink },
  ]
  if (store.admin) {
    items.push({ divider: true, label: '' }, { label: '编辑', icon: Pencil, action: () => ui.editBookmark(props.bookmark, props.group.id) })
    const others = store.groups.filter((g) => g.id !== props.group.id)
    if (others.length) {
      items.push({ label: '移动到', icon: FolderInput, header: true })
      others.forEach((g) => items.push({ label: g.name, action: () => moveTo(g) }))
    }
    items.push({ divider: true, label: '' }, { label: '删除', icon: Trash2, danger: true, action: remove })
  }
  ui.openMenu(e, items)
}
</script>

<template>
  <a
    class="card"
    :class="[layout, { editing: store.editMode }]"
    :href="href"
    :target="bookmark.newTab ? '_blank' : undefined"
    rel="noopener noreferrer"
    :title="tooltip"
    :aria-label="bookmark.title + (statusLabel ? '，' + statusLabel : '')"
    @click="onClick"
    @contextmenu="onContextMenu"
  >
    <span class="icon-wrap">
      <BookmarkIcon :icon="bookmark.icon" :title="bookmark.title" />
      <span v-if="status" class="dot" :class="status.online ? 'on' : 'off'" />
    </span>
    <span class="text">
      <span class="title">{{ bookmark.title }}</span>
      <span v-if="showDesc" class="desc">{{ bookmark.description }}</span>
    </span>
    <span v-if="bookmark.private && store.admin" class="badge" title="私密：访客不可见">私</span>
  </a>
</template>

<style scoped>
.card {
  position: relative;
  display: flex;
  align-items: center;
  gap: 12px;
  min-width: 0;
  padding: 12px 14px;
  border-radius: var(--radius);
  background: var(--card-bg);
  -webkit-backdrop-filter: blur(var(--card-blur)) saturate(1.4);
  backdrop-filter: blur(var(--card-blur)) saturate(1.4);
  border: 1px solid var(--card-border);
  box-shadow: var(--card-shadow);
  color: var(--fg);
  text-decoration: none;
  text-shadow: var(--card-text-shadow);
  transition: transform 0.15s, background 0.15s;
  cursor: pointer;
  user-select: none;
}
.card:hover {
  background: var(--card-hover);
  transform: translateY(-2px);
}
.card.tile {
  flex-direction: column;
  justify-content: center;
  gap: 8px;
  padding: 14px 8px 10px;
  text-align: center;
}
.card.editing {
  cursor: grab;
}
.card.editing::after {
  content: '';
  position: absolute;
  inset: -1px;
  border-radius: inherit;
  border: 1px dashed rgba(var(--primary-rgb), 0.8);
  pointer-events: none;
}
.icon-wrap {
  position: relative;
  display: inline-flex;
}
.dot {
  position: absolute;
  right: -3px;
  bottom: -3px;
  width: 11px;
  height: 11px;
  border-radius: 50%;
  border: 2px solid rgba(255, 255, 255, 0.9);
}
.dot.on {
  background: var(--success);
}
.dot.off {
  background: var(--danger);
}
.text {
  display: flex;
  flex-direction: column;
  min-width: 0;
  flex: 1;
}
.tile .text {
  width: 100%;
}
.title {
  font-size: 14px;
  font-weight: 500;
  white-space: nowrap;
  overflow: hidden;
  text-overflow: ellipsis;
}
.tile .title {
  font-size: 13px;
}
.desc {
  margin-top: 2px;
  font-size: 12px;
  color: var(--fg-muted);
  white-space: nowrap;
  overflow: hidden;
  text-overflow: ellipsis;
}
.badge {
  position: absolute;
  top: 6px;
  right: 8px;
  font-size: 10px;
  padding: 0 4px;
  border-radius: 4px;
  background: rgba(var(--primary-rgb), 0.85);
  color: var(--on-primary);
  text-shadow: none;
}
</style>
