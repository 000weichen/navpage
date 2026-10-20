<script setup lang="ts">
import { computed, ref } from 'vue'
import { ActivitySquare, CircleCheck, Copy, LoaderCircle, Pencil, Tag, Trash2, Wand2, WifiOff } from 'lucide-vue-next'
import { api } from '../api'
import { useAppStore } from '../stores/app'
import { errMsg, useUiStore } from '../stores/ui'
import type { Bookmark } from '../types'
import { checkHealth, isJunkTitle, type DuplicateCluster } from '../utils/health'
import { hostOf } from '../utils/network'
import BookmarkIcon from './BookmarkIcon.vue'
import Modal from './ui/Modal.vue'

// 书签体检：找出标题异常、重复和离线的书签，就地修复
const store = useAppStore()
const ui = useUiStore()
const report = computed(() => checkHealth(store.groups, store.status))
const busy = ref(new Set<string>())
const fixingAll = ref(false)

const addr = (b: Bookmark) => hostOf(b.url || b.internalUrl) + portOf(b.url || b.internalUrl)
function portOf(u: string) {
  try {
    const p = new URL(u).port
    return p ? ':' + p : ''
  } catch {
    return ''
  }
}

function edit(b: Bookmark) {
  const g = store.groupOf(b.id)
  if (g) ui.editBookmark(b, g.id)
}

/** 从网站重新获取标题；获取到的仍然没有意义时返回 false。 */
async function refetchTitle(b: Bookmark): Promise<boolean> {
  busy.value.add(b.id)
  try {
    const m = await api.meta(b.url || b.internalUrl)
    const title = m.title.trim().slice(0, 60)
    if (!title || isJunkTitle(title)) return false
    const { id, ...input } = b
    await store.updateBookmark(id, { ...input, title })
    return true
  } catch {
    return false
  } finally {
    busy.value.delete(b.id)
  }
}

async function fixOne(b: Bookmark) {
  if (await refetchTitle(b)) ui.toast('标题已更新', 'success')
  else ui.toast('没有获取到有意义的标题，请手动修改', 'error')
}

async function fixAll() {
  fixingAll.value = true
  let ok = 0
  const list = report.value.junk.map((x) => x.bookmark)
  for (const b of list) if (await refetchTitle(b)) ok++
  fixingAll.value = false
  const left = list.length - ok
  ui.toast(left ? `已修复 ${ok} 个，${left} 个需要手动修改` : `已修复 ${ok} 个标题`, left ? 'info' : 'success', 4500)
}

/** 地址相同的重复：保留第一个，删除其余（可撤销）。 */
function keepFirst(c: DuplicateCluster) {
  store.removeBookmarks(c.items.slice(1).map((x) => x.bookmark.id))
}

function removeAllUrlDuplicates() {
  const ids = report.value.duplicates.filter((c) => c.reason === 'url').flatMap((c) => c.items.slice(1).map((x) => x.bookmark.id))
  store.removeBookmarks([...new Set(ids)])
}
const urlDupCount = computed(() => report.value.duplicates.filter((c) => c.reason === 'url').length)

async function stopChecking(b: Bookmark) {
  try {
    await store.patchBookmarks([b.id], { statusCheck: false })
    ui.toast(`已关闭「${b.title}」的在线检测`, 'success')
  } catch (e) {
    ui.toast(errMsg(e), 'error')
  }
}

async function recheck() {
  try {
    await api.refreshStatus()
    ui.toast('已开始重新检测，稍后自动刷新', 'info')
    setTimeout(() => void store.refreshStatus(), 10000)
  } catch (e) {
    ui.toast(errMsg(e), 'error')
  }
}
</script>

<template>
  <Modal v-model:open="ui.healthOpen" title="书签体检" width="720px">
    <p class="summary" :class="{ ok: !report.total }">
      <CircleCheck v-if="!report.total" :size="18" />
      {{ report.total ? `发现 ${report.total} 项可以整理的内容` : '没有发现问题，书签很整洁' }}
    </p>

    <section class="sec">
      <header>
        <h3><Tag :size="15" /> 标题需要整理 <span class="n">{{ report.junk.length }}</span></h3>
        <button v-if="report.junk.length" type="button" class="btn btn-sm" :disabled="fixingAll" @click="fixAll">
          <LoaderCircle v-if="fixingAll" class="spin" :size="14" /><Wand2 v-else :size="14" /> 全部重新获取
        </button>
      </header>
      <p class="field-hint">标题是 HTTP 状态、报错信息、容器 ID 或纯地址，在页面上不好辨认。可以从网站重新获取，获取不到再手动修改。</p>
      <ul v-if="report.junk.length" class="rows">
        <li v-for="x in report.junk" :key="x.bookmark.id">
          <BookmarkIcon :icon="x.bookmark.icon" :title="x.bookmark.title" :size="24" />
          <span class="t">{{ x.bookmark.title }}</span>
          <span class="u">{{ addr(x.bookmark) }}</span>
          <span class="g">{{ x.group.name }}</span>
          <button type="button" class="btn btn-sm btn-icon" :disabled="busy.has(x.bookmark.id)" :aria-label="'重新获取标题 ' + x.bookmark.title" title="重新获取标题" @click="fixOne(x.bookmark)">
            <LoaderCircle v-if="busy.has(x.bookmark.id)" class="spin" :size="14" /><Wand2 v-else :size="14" />
          </button>
          <button type="button" class="btn btn-sm btn-icon" :aria-label="'编辑 ' + x.bookmark.title" title="编辑" @click="edit(x.bookmark)"><Pencil :size="14" /></button>
          <button type="button" class="btn btn-sm btn-icon danger" :aria-label="'删除 ' + x.bookmark.title" title="删除（可撤销）" @click="store.removeBookmarks([x.bookmark.id])"><Trash2 :size="14" /></button>
        </li>
      </ul>
    </section>

    <section class="sec">
      <header>
        <h3><Copy :size="15" /> 重复书签 <span class="n">{{ report.duplicates.length }}</span></h3>
        <button v-if="urlDupCount" type="button" class="btn btn-sm" @click="removeAllUrlDuplicates">
          <Trash2 :size="14" /> 删除所有同地址重复（{{ urlDupCount }} 组）
        </button>
      </header>
      <p class="field-hint">地址相同的可以放心只保留一个；名称相同但地址不同的可能是不同设备或端口，请逐个确认。</p>
      <div v-for="c in report.duplicates" :key="c.reason + c.key" class="cluster">
        <div class="cluster-head">
          <span class="badge" :class="c.reason">{{ c.reason === 'url' ? '地址相同' : '名称相同' }}</span>
          <span class="muted small">{{ c.reason === 'url' ? c.key : c.items[0].bookmark.title }}</span>
          <button v-if="c.reason === 'url'" type="button" class="btn btn-sm" @click="keepFirst(c)">只保留第一个</button>
        </div>
        <ul class="rows">
          <li v-for="x in c.items" :key="x.bookmark.id">
            <BookmarkIcon :icon="x.bookmark.icon" :title="x.bookmark.title" :size="24" />
            <span class="t">{{ x.bookmark.title }}</span>
            <span class="u">{{ addr(x.bookmark) }}</span>
            <span class="g">{{ x.group.name }}</span>
            <button type="button" class="btn btn-sm btn-icon" :aria-label="'编辑 ' + x.bookmark.title" title="编辑" @click="edit(x.bookmark)"><Pencil :size="14" /></button>
            <button type="button" class="btn btn-sm btn-icon danger" :aria-label="'删除 ' + x.bookmark.title" title="删除（可撤销）" @click="store.removeBookmarks([x.bookmark.id])"><Trash2 :size="14" /></button>
          </li>
        </ul>
      </div>
    </section>

    <section class="sec">
      <header>
        <h3><WifiOff :size="15" /> 当前离线 <span class="n">{{ report.offline.length }}</span></h3>
        <button type="button" class="btn btn-sm" @click="recheck"><ActivitySquare :size="14" /> 立即重新检测</button>
      </header>
      <p class="field-hint">后台每 5 分钟检测一次。服务已经不用了可以删除；只是偶尔开机的设备可以关闭在线检测。</p>
      <ul v-if="report.offline.length" class="rows">
        <li v-for="x in report.offline" :key="x.bookmark.id">
          <BookmarkIcon :icon="x.bookmark.icon" :title="x.bookmark.title" :size="24" />
          <span class="t">{{ x.bookmark.title }}</span>
          <span class="u">{{ x.status.error || '无法访问' }}</span>
          <span class="g">{{ x.group.name }}</span>
          <button type="button" class="btn btn-sm" @click="stopChecking(x.bookmark)">关闭检测</button>
          <button type="button" class="btn btn-sm btn-icon danger" :aria-label="'删除 ' + x.bookmark.title" title="删除（可撤销）" @click="store.removeBookmarks([x.bookmark.id])"><Trash2 :size="14" /></button>
        </li>
      </ul>
    </section>
  </Modal>
</template>

<style scoped>
.summary {
  display: flex;
  align-items: center;
  gap: 8px;
  margin: 0 0 16px;
  padding: 10px 12px;
  border-radius: 10px;
  background: rgba(var(--primary-rgb), 0.1);
  font-size: 14px;
  font-weight: 500;
}
.summary.ok {
  background: rgba(34, 197, 94, 0.12);
  color: var(--success);
}
.sec {
  margin-bottom: 20px;
}
.sec header {
  display: flex;
  align-items: center;
  gap: 8px;
  flex-wrap: wrap;
  margin-bottom: 4px;
}
h3 {
  display: flex;
  align-items: center;
  gap: 6px;
  margin: 0 auto 0 0;
  font-size: 14px;
}
.n {
  padding: 0 7px;
  border-radius: 999px;
  background: var(--input-bg);
  color: var(--panel-muted);
  font-size: 12px;
  font-weight: 500;
}
.sec > .field-hint {
  margin: 0 0 8px;
}
.rows {
  list-style: none;
  margin: 0;
  padding: 0;
}
.rows li {
  display: flex;
  align-items: center;
  gap: 8px;
  padding: 6px 4px;
  border-bottom: 1px solid var(--panel-border);
  font-size: 13px;
}
.t {
  font-weight: 500;
  white-space: nowrap;
  overflow: hidden;
  text-overflow: ellipsis;
  max-width: 34%;
}
.u {
  flex: 1;
  min-width: 0;
  color: var(--panel-muted);
  font-size: 12px;
  white-space: nowrap;
  overflow: hidden;
  text-overflow: ellipsis;
}
.g {
  padding: 1px 8px;
  border-radius: 6px;
  background: var(--input-bg);
  color: var(--panel-muted);
  font-size: 12px;
  white-space: nowrap;
}
.danger {
  color: var(--danger);
}
.cluster {
  margin-bottom: 10px;
  padding: 8px 10px 2px;
  border-radius: 10px;
  background: var(--input-bg);
}
.cluster .rows li:last-child {
  border-bottom: none;
}
.cluster-head {
  display: flex;
  align-items: center;
  gap: 8px;
}
.cluster-head .small {
  flex: 1;
  min-width: 0;
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
}
.small {
  font-size: 12px;
}
.badge {
  padding: 1px 8px;
  border-radius: 6px;
  font-size: 11px;
  font-weight: 600;
  white-space: nowrap;
}
.badge.url {
  background: rgba(239, 68, 68, 0.12);
  color: var(--danger);
}
.badge.title {
  background: rgba(245, 158, 11, 0.15);
  color: #b45309;
}
@media (max-width: 640px) {
  .g {
    display: none;
  }
  .t {
    max-width: 45%;
  }
}
</style>
