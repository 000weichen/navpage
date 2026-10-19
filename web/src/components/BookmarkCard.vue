<script setup lang="ts">
import { computed } from 'vue'
import { Check, Copy, ExternalLink, FolderInput, Lock, Pencil, Trash2 } from 'lucide-vue-next'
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

const isSelected = computed(() => store.selectMode && store.selected.has(props.bookmark.id))

function onClick(e: MouseEvent) {
  if (store.selectMode) {
    e.preventDefault()
    store.toggleSelected(props.bookmark.id)
  } else if (store.editMode) {
    e.preventDefault()
    ui.editBookmark(props.bookmark, props.group.id)
  }
}

// 选择模式下卡片作为复选框：空格切换（回车由链接的 click 处理）
function onKeydown(e: KeyboardEvent) {
  if (store.selectMode && e.key === ' ') {
    e.preventDefault()
    store.toggleSelected(props.bookmark.id)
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
    :class="[layout, { editing: store.editMode, selecting: store.selectMode, selected: isSelected }]"
    :href="href"
    :target="bookmark.newTab ? '_blank' : undefined"
    rel="noopener noreferrer"
    :title="tooltip"
    :aria-label="bookmark.title + (statusLabel ? '，' + statusLabel : '')"
    :role="store.selectMode ? 'checkbox' : undefined"
    :aria-checked="store.selectMode ? isSelected : undefined"
    @click="onClick"
    @keydown="onKeydown"
    @contextmenu="onContextMenu"
  >
    <span v-if="store.selectMode" class="sel" aria-hidden="true"><Check v-if="isSelected" :size="12" :stroke-width="3" /></span>
    <span class="icon-wrap" :class="{ letter: bookmark.icon.type === 'letter' || !bookmark.icon.value }">
      <BookmarkIcon :icon="bookmark.icon" :title="bookmark.title" />
      <span v-if="status" class="dot" :class="status.online ? 'on' : 'off'" />
    </span>
    <span class="text">
      <span class="title">{{ bookmark.title }}</span>
      <span v-if="showDesc" class="desc">{{ bookmark.description }}</span>
    </span>
    <span v-if="bookmark.private && store.admin" class="lock" title="私密：访客不可见"><Lock :size="12" /></span>
  </a>
</template>

<style scoped>
/* 参考 Apple 的材质卡片：高饱和毛玻璃、发丝描边、低对比柔和阴影，悬停轻微放大、按下回弹 */
.card {
  --spring: cubic-bezier(0.25, 1, 0.5, 1);
  position: relative;
  display: flex;
  align-items: center;
  gap: 12px;
  min-width: 0;
  padding: 12px 14px;
  border-radius: var(--radius);
  background-color: var(--card-bg);
  -webkit-backdrop-filter: blur(var(--card-blur)) saturate(1.8);
  backdrop-filter: blur(var(--card-blur)) saturate(1.8);
  border: 0.5px solid var(--card-border);
  box-shadow: var(--card-shadow);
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
    box-shadow: var(--card-shadow-hover);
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
/* 选择模式：未选中的稍微变淡，选中的加主题色描边，左上角是勾选圆点 */
.card.selecting:not(.selected) {
  opacity: 0.75;
}
.card.selected {
  box-shadow:
    0 0 0 2px var(--primary),
    var(--card-shadow);
}
.sel {
  position: absolute;
  top: -6px;
  left: -6px;
  z-index: 1;
  display: inline-flex;
  align-items: center;
  justify-content: center;
  width: 20px;
  height: 20px;
  border-radius: 50%;
  border: 1.5px solid rgba(255, 255, 255, 0.9);
  background: rgba(0, 0, 0, 0.25);
  color: #fff;
  box-shadow: 0 1px 3px rgba(0, 0, 0, 0.25);
  transition: background 0.15s, border-color 0.15s;
}
.selected .sel {
  border-color: var(--primary);
  background: var(--primary);
  color: var(--on-primary);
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
  border-radius: calc(var(--icon-size) * 0.225);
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
.dot {
  position: absolute;
  right: -2px;
  bottom: -2px;
  width: 10px;
  height: 10px;
  border-radius: 50%;
  border: 1.5px solid #fff;
}
.dot.on {
  background: #34c759;
}
.dot.off {
  background: #ff3b30;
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
.lock {
  position: absolute;
  top: 8px;
  right: 10px;
  display: inline-flex;
  color: var(--fg-muted);
}
</style>
