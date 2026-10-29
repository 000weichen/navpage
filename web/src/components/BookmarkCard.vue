<script setup lang="ts">
import { computed } from 'vue'
import { Check, Copy, ExternalLink, FolderInput, Lock, Pencil, SquareCheck, StarOff, Trash2 } from 'lucide-vue-next'
import type { Bookmark, Group } from '../types'
import { useAppStore } from '../stores/app'
import { errMsg, useUiStore, type MenuItem } from '../stores/ui'
import { forgetVisit, recordVisit } from '../utils/usage'
import BookmarkIcon from './BookmarkIcon.vue'

// inFrequent：显示在“常用”区域（不参与拖拽和批量选择）
const props = defineProps<{ bookmark: Bookmark; group: Group; inFrequent?: boolean }>()
const store = useAppStore()
const ui = useUiStore()

const href = computed(() => store.hrefOf(props.bookmark))
const layout = computed(() => store.settings.theme.cardLayout)
const showDesc = computed(() => store.settings.theme.showDesc && layout.value === 'row' && !!props.bookmark.description)
const status = computed(() => (store.admin && props.bookmark.statusCheck ? store.status[props.bookmark.id] : undefined))
const offline = computed(() => status.value?.online === false)
const statusLabel = computed(() => {
  const s = status.value
  if (!s) return ''
  return s.online ? `在线（HTTP ${s.code}，${s.latency}ms）` : `离线：${s.error || '无法访问'}`
})
const tooltip = computed(() => {
  const b = props.bookmark
  return [b.title, b.description, href.value, statusLabel.value].filter(Boolean).join('\n')
})

const selectable = computed(() => store.admin && store.editMode && !props.inFrequent)
const isSelected = computed(() => selectable.value && store.selected.has(props.bookmark.id))

function onClick(e: MouseEvent) {
  if (store.editMode && store.admin) {
    e.preventDefault()
    ui.editBookmark(props.bookmark, props.group.id)
    return
  }
  recordVisit(props.bookmark.id)
}

// 中键在新标签页打开，同样计入使用频率
function onAuxClick(e: MouseEvent) {
  if (e.button === 1 && !store.editMode) recordVisit(props.bookmark.id)
}

// 编辑模式下空格切换勾选（回车仍是打开编辑）
function onKeydown(e: KeyboardEvent) {
  if (selectable.value && e.key === ' ') {
    e.preventDefault()
    store.toggleSelected(props.bookmark.id)
  }
}

function openNewTab() {
  recordVisit(props.bookmark.id)
  window.open(href.value, '_blank', 'noopener,noreferrer')
}

function selectThis() {
  store.editMode = true
  store.toggleSelected(props.bookmark.id, true)
}

async function copyLink() {
  try {
    await navigator.clipboard.writeText(href.value)
    ui.toast('链接已复制', 'success')
  } catch {
    ui.toast('复制失败，浏览器不允许访问剪贴板', 'error')
  }
}

// 直接删除，提示里可以撤销
function remove() {
  store.removeBookmarks([props.bookmark.id])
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
    { label: '在新标签页打开', icon: ExternalLink, action: openNewTab },
    { label: '复制链接', icon: Copy, action: copyLink },
  ]
  if (props.inFrequent) items.push({ label: '从常用中移除', icon: StarOff, action: () => forgetVisit(props.bookmark.id) })
  if (store.admin) {
    items.push(
      { divider: true, label: '' },
      { label: '编辑', icon: Pencil, action: () => ui.editBookmark(props.bookmark, props.group.id) },
      { label: '选择（批量操作）', icon: SquareCheck, action: selectThis },
    )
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
  <div class="card-wrap" :class="{ selected: isSelected }" :data-id="bookmark.id">
    <a
      class="card"
      :class="[layout, { editing: store.editMode && store.admin, offline }]"
      :href="href"
      :target="bookmark.newTab ? '_blank' : undefined"
      rel="noopener noreferrer"
      :title="tooltip"
      :aria-label="bookmark.title + (statusLabel ? '，' + statusLabel : '')"
      @click="onClick"
      @auxclick="onAuxClick"
      @keydown="onKeydown"
      @contextmenu="onContextMenu"
    >
      <span class="icon-wrap" :class="{ letter: bookmark.icon.type === 'letter' || !bookmark.icon.value }">
        <BookmarkIcon :icon="bookmark.icon" :title="bookmark.title" />
        <span v-if="status" class="status-dot dot" :class="status.online ? 'on' : 'off'" />
      </span>
      <span class="text">
        <span class="title">{{ bookmark.title }}</span>
        <span v-if="showDesc" class="desc">{{ bookmark.description }}</span>
        <span v-if="layout === 'row' && bookmark.tags?.length" class="tags">
          <span v-for="tag in bookmark.tags.slice(0, 3)" :key="tag" class="tag">{{ tag }}</span>
        </span>
      </span>
      <span v-if="bookmark.private && store.admin" class="lock private-badge" title="私密：访客不可见"><Lock :size="12" /></span>
    </a>
    <button
      v-if="selectable"
      type="button"
      class="sel"
      :aria-pressed="isSelected"
      :aria-label="(isSelected ? '取消选择 ' : '选择 ') + bookmark.title"
      @click="store.toggleSelected(bookmark.id)"
    >
      <Check v-if="isSelected" :size="12" :stroke-width="3" />
    </button>
  </div>
</template>

<style scoped>
.card-wrap {
  position: relative;
  display: flex;
  min-width: 0;
}
.card-wrap > .card {
  flex: 1;
}
/* 参考 Apple 的材质卡片：高饱和毛玻璃、发丝描边、低对比柔和阴影，悬停轻微放大、按下回弹 */
.card {
  --spring: cubic-bezier(0.25, 1, 0.5, 1);
  position: relative;
  display: flex;
  align-items: center;
  gap: calc(var(--grid-gap) - 2px);
  min-width: 0;
  padding: calc(var(--grid-gap) - 2px) var(--grid-gap);
  border-radius: var(--radius);
  background-color: var(--card-bg);
  -webkit-backdrop-filter: var(--card-filter);
  backdrop-filter: var(--card-filter);
  border: 1px solid var(--card-border);
  box-shadow: var(--card-inset), var(--card-shadow);
  color: var(--fg);
  text-decoration: none;
  text-shadow: var(--card-text-shadow);
  transition:
    transform 0.3s var(--spring),
    box-shadow 0.3s var(--spring),
    background-color 0.2s;
  cursor: pointer;
  user-select: none;
}
/* 悬停效果只给鼠标设备：触屏点击后 :hover 会一直保留，卡片停在放大状态 */
@media (hover: hover) {
  .card:hover {
    background-color: var(--card-hover);
    box-shadow: var(--card-inset), var(--card-shadow-hover);
    transform: scale(1.02);
  }
}
.card:active {
  transform: scale(0.97);
  transition-duration: 0.12s;
}
.card.tile {
  flex-direction: column;
  justify-content: center;
  gap: 8px;
  padding: 16px 8px 12px;
  text-align: center;
}
.card.editing {
  cursor: grab;
}
/* 编辑模式：选中的加主题色描边，左上角是勾选圆点 */
.selected .card {
  box-shadow:
    var(--card-inset),
    0 0 0 2px var(--primary),
    var(--card-shadow);
}
.sel {
  position: absolute;
  top: -6px;
  left: -6px;
  z-index: 2;
  display: inline-flex;
  align-items: center;
  justify-content: center;
  width: 22px;
  height: 22px;
  padding: 0;
  border-radius: 50%;
  border: 1.5px solid rgba(255, 255, 255, 0.9);
  background: rgba(0, 0, 0, 0.3);
  color: #fff;
  box-shadow: 0 1px 3px rgba(0, 0, 0, 0.25);
  cursor: pointer;
  transition: background 0.15s, border-color 0.15s;
}
/* 加大触控区域，手机上更容易点中 */
.sel::before {
  content: '';
  position: absolute;
  inset: -8px;
}
.sel:hover {
  background: rgba(0, 0, 0, 0.45);
}
.selected .sel {
  border-color: var(--primary);
  background: var(--primary);
  color: var(--on-primary);
}
/* 离线：图标和文字变灰（状态点保持红色），不只依赖颜色区分 */
.card.offline .icon-wrap :deep(.bicon),
.card.offline .text {
  filter: grayscale(1);
  opacity: var(--offline-opacity);
}
.card.editing::after {
  content: '';
  position: absolute;
  inset: -1px;
  border-radius: inherit;
  border: 1px dashed rgba(var(--primary-rgb), 0.8);
  pointer-events: none;
}
/* App 图标式的圆角方块（约 22.5% 圆角）：favicon 放在白底上，像 Safari 个人收藏 */
.icon-wrap {
  position: relative;
  display: inline-flex;
  flex-shrink: 0;
  width: var(--icon-size);
  height: var(--icon-size);
  align-items: center;
  justify-content: center;
  border-radius: var(--icon-radius);
  background: #fff;
  box-shadow:
    inset 0 0 0 0.5px rgba(0, 0, 0, 0.08),
    0 1px 3px rgba(0, 0, 0, 0.1);
}
.icon-wrap :deep(.bicon) {
  width: 66%;
  height: 66%;
  border-radius: 18%;
}
/* 字母头像自带底色，铺满整个方块，并加一层自上而下的柔光 */
.icon-wrap.letter :deep(.bicon) {
  width: 100%;
  height: 100%;
  border-radius: inherit;
}
.icon-wrap.letter::after {
  content: '';
  position: absolute;
  inset: 0;
  border-radius: inherit;
  background: linear-gradient(180deg, rgba(255, 255, 255, 0.18), rgba(255, 255, 255, 0) 60%);
  pointer-events: none;
}
.icon-wrap > .dot {
  position: absolute;
  right: -2px;
  bottom: -2px;
  width: 12px;
  height: 12px;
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
  font-size: 15px;
  font-weight: 600;
  letter-spacing: -0.01em;
  line-height: 1.3;
  white-space: nowrap;
  overflow: hidden;
  text-overflow: ellipsis;
}
.tile .title {
  font-size: 12px;
  font-weight: 500;
  letter-spacing: 0;
}
.desc {
  margin-top: 2px;
  font-size: 13px;
  line-height: 1.3;
  color: var(--fg-muted);
  white-space: nowrap;
  overflow: hidden;
  text-overflow: ellipsis;
}
.tags {
  display: flex;
  gap: 4px;
  margin-top: 4px;
  min-width: 0;
  overflow: hidden;
}
.tag {
  flex-shrink: 1;
  min-width: 0;
  max-width: 7em;
  padding: 0 8px;
  border-radius: 999px;
  background: rgba(var(--primary-rgb), 0.12);
  color: var(--tag-fg);
  font-size: 12px;
  line-height: 20px;
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
}
@media (max-width: 400px) {
  .card {
    padding: 10px;
  }
  .icon-wrap {
    width: 38px;
    height: 38px;
  }
  .icon-wrap :deep(.bicon) {
    font-size: 38px;
  }
  .tags {
    display: none;
  }
}
.lock {
  position: absolute;
  top: 8px;
  right: 8px;
}
</style>
