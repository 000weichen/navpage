<script setup lang="ts">
import { computed, ref, watch } from 'vue'
import { ChevronDown, ChevronRight, FileUp, FolderInput, LoaderCircle } from 'lucide-vue-next'
import { api } from '../api'
import { useAppStore } from '../stores/app'
import { errMsg, useUiStore } from '../stores/ui'
import type { ImportFolder } from '../types'
import { defaultSelection, existingUrls, itemKey, normUrl, pickSelected } from '../utils/importSelection'
import BookmarkIcon from './BookmarkIcon.vue'
import Modal from './ui/Modal.vue'
import Segmented from './ui/Segmented.vue'

const MAX_IMPORT = 5000

const store = useAppStore()
const ui = useUiStore()

const open = computed({
  get: () => ui.importDialog.open,
  set: (v: boolean) => (ui.importDialog.open = v),
})

const folders = ref<ImportFolder[] | null>(null)
const fileName = ref('')
const selected = ref(new Set<string>())
const expanded = ref(new Set<number>())
const mode = ref<'folder' | 'group'>('folder')
const groupId = ref('')
const busy = ref(false)
const error = ref('')
const fileInput = ref<HTMLInputElement | null>(null)

const existing = computed(() => existingUrls(store.groups))
const total = computed(() => folders.value?.reduce((n, f) => n + f.bookmarks.length, 0) ?? 0)
const count = computed(() => selected.value.size)
// 按文件夹导入时，名称与现有分组相同的文件夹会追加到该分组
const newGroupCount = computed(() => {
  if (!folders.value) return 0
  const names = new Set(store.groups.map((g) => g.name))
  return pickSelected(folders.value, selected.value).filter((f) => !names.has(f.name)).length
})

watch(
  () => ui.importDialog.open,
  (isOpen) => {
    if (!isOpen) return
    reset()
    const preset = ui.importDialog.groupId
    mode.value = preset ? 'group' : 'folder'
    groupId.value = preset || store.activeGroup?.id || store.groups[0]?.id || ''
  },
)

function reset() {
  folders.value = null
  fileName.value = ''
  selected.value = new Set()
  expanded.value = new Set()
  error.value = ''
}

async function onFile(e: Event) {
  const el = e.target as HTMLInputElement
  const file = el.files?.[0]
  el.value = ''
  if (!file) return
  if (file.size > 20 * 1024 * 1024) {
    error.value = '文件不能超过 20MB'
    return
  }
  busy.value = true
  error.value = ''
  try {
    const res = await api.importPreview(await file.text())
    folders.value = res.folders
    fileName.value = file.name
    selected.value = defaultSelection(res.folders, existing.value)
    // 书签不多时全部展开，否则只显示文件夹
    expanded.value = total.value <= 200 ? new Set(res.folders.map((_, i) => i)) : new Set()
  } catch (err) {
    error.value = errMsg(err)
  } finally {
    busy.value = false
  }
}

function folderState(fi: number): 'all' | 'some' | 'none' {
  const n = folders.value![fi].bookmarks.length
  let c = 0
  for (let bi = 0; bi < n; bi++) if (selected.value.has(itemKey(fi, bi))) c++
  return c === 0 ? 'none' : c === n ? 'all' : 'some'
}

function folderCount(fi: number) {
  return folders.value![fi].bookmarks.filter((_, bi) => selected.value.has(itemKey(fi, bi))).length
}

function toggleFolder(fi: number) {
  const on = folderState(fi) !== 'all'
  folders.value![fi].bookmarks.forEach((_, bi) => setItem(fi, bi, on))
}

function setItem(fi: number, bi: number, on: boolean) {
  const k = itemKey(fi, bi)
  if (on) selected.value.add(k)
  else selected.value.delete(k)
}

function toggleExpand(fi: number) {
  if (expanded.value.has(fi)) expanded.value.delete(fi)
  else expanded.value.add(fi)
}

function selectAll(on: boolean) {
  if (!folders.value) return
  folders.value.forEach((f, fi) => f.bookmarks.forEach((_, bi) => setItem(fi, bi, on)))
}

const host = (u: string) => {
  try {
    return new URL(u).host
  } catch {
    return u
  }
}

async function doImport() {
  if (!folders.value || !count.value) return
  if (mode.value === 'group' && !groupId.value) {
    error.value = '请选择要导入到的分组'
    return
  }
  busy.value = true
  error.value = ''
  try {
    const r = await api.importBookmarks(pickSelected(folders.value, selected.value), mode.value === 'group' ? groupId.value : '')
    await store.load(true)
    const parts = [`导入 ${r.bookmarks} 个书签`]
    if (r.groups) parts.push(`新建 ${r.groups} 个分组`)
    if (r.duplicates) parts.push(`跳过 ${r.duplicates} 个重复`)
    if (r.invalid) parts.push(`${r.invalid} 个地址无效`)
    ui.toast(parts.join('，'), 'success', 4500)
    open.value = false
    // 图标由后端在后台抓取
    setTimeout(() => store.refreshIcons(), 15000)
  } catch (err) {
    error.value = errMsg(err)
  } finally {
    busy.value = false
  }
}
</script>

<template>
  <Modal v-model:open="open" title="导入浏览器书签" width="680px">
    <template v-if="!folders">
      <p class="field-hint">
        Chrome / Edge：按 <kbd>Ctrl</kbd>+<kbd>Shift</kbd>+<kbd>O</kbd> 打开书签管理器，点右上角 ⋮ →「导出书签」；Firefox：书签 →「管理书签」→「导入和备份」→「导出书签到 HTML」。
        选择导出的 HTML 文件后，可以勾选要导入的网站，书签栏会单独列为一个文件夹。
      </p>
      <input id="import-file" ref="fileInput" type="file" accept=".html,.htm,text/html" class="sr-only" :disabled="busy" @change="onFile" />
      <label for="import-file" class="btn btn-primary" role="button" tabindex="0" @keydown.enter.prevent="fileInput?.click()">
        <LoaderCircle v-if="busy" class="spin" :size="16" />
        <FileUp v-else :size="16" />
        选择书签 HTML 文件
      </label>
    </template>

    <template v-else>
      <div class="row toolbar">
        <span class="muted grow">{{ fileName }}：{{ folders.length }} 个文件夹，{{ total }} 个书签</span>
        <button type="button" class="btn btn-sm" @click="selectAll(true)">全选</button>
        <button type="button" class="btn btn-sm" @click="selectAll(false)">全不选</button>
        <button type="button" class="btn btn-sm btn-ghost" @click="reset">重新选择文件</button>
      </div>

      <div class="tree">
        <div v-for="(f, fi) in folders" :key="fi" class="folder">
          <div class="folder-row">
            <button
              type="button"
              class="twist"
              :aria-expanded="expanded.has(fi)"
              :aria-label="(expanded.has(fi) ? '收起 ' : '展开 ') + f.name"
              @click="toggleExpand(fi)"
            >
              <ChevronDown v-if="expanded.has(fi)" :size="16" />
              <ChevronRight v-else :size="16" />
            </button>
            <label class="check">
              <input
                type="checkbox"
                :checked="folderState(fi) === 'all'"
                :indeterminate="folderState(fi) === 'some'"
                @change="toggleFolder(fi)"
              />
              <span class="fname">{{ f.name }}</span>
            </label>
            <span class="muted small">{{ folderCount(fi) }} / {{ f.bookmarks.length }}</span>
          </div>
          <ul v-if="expanded.has(fi)" class="items" :aria-label="f.name">
            <li v-for="(b, bi) in f.bookmarks" :key="bi" :class="{ dim: existing.has(normUrl(b.url)) }">
              <label class="check">
                <input
                  type="checkbox"
                  :checked="selected.has(itemKey(fi, bi))"
                  @change="setItem(fi, bi, ($event.target as HTMLInputElement).checked)"
                />
                <BookmarkIcon :icon="{ type: 'letter', value: '' }" :title="b.title" :size="20" />
                <span class="btitle">{{ b.title }}</span>
                <span class="muted small host">{{ host(b.url) }}</span>
                <span v-if="existing.has(normUrl(b.url))" class="tag">已添加</span>
              </label>
            </li>
          </ul>
        </div>
      </div>

      <div class="field target">
        <span class="field-label">导入到</span>
        <Segmented
          v-model="mode"
          :options="[{ value: 'folder', label: '按文件夹建分组' }, { value: 'group', label: '全部放进一个分组' }]"
          label="导入方式"
        />
        <select v-if="mode === 'group'" v-model="groupId" class="input" aria-label="目标分组">
          <option v-for="g in store.groups" :key="g.id" :value="g.id">{{ g.name }}</option>
        </select>
        <div v-else class="field-hint">每个文件夹对应一个分组，与现有分组同名时追加到该分组。将新建 {{ newGroupCount }} 个分组。</div>
      </div>
    </template>

    <div v-if="error" class="field-error" role="alert">{{ error }}</div>

    <template v-if="folders" #footer>
      <span v-if="count > MAX_IMPORT" class="field-error grow">单次最多导入 {{ MAX_IMPORT }} 个，请减少勾选</span>
      <span v-else class="muted grow small">地址重复的书签会自动跳过</span>
      <button type="button" class="btn" @click="open = false">取消</button>
      <button type="button" class="btn btn-primary" :disabled="!count || count > MAX_IMPORT || busy" @click="doImport">
        <LoaderCircle v-if="busy" class="spin" :size="16" />
        <FolderInput v-else :size="16" />
        导入选中（{{ count }}）
      </button>
    </template>
  </Modal>
</template>

<style scoped>
.toolbar {
  margin-bottom: 10px;
}
.tree {
  max-height: min(52vh, 460px);
  overflow: auto;
  border: 1px solid var(--panel-border);
  border-radius: 10px;
  padding: 4px;
}
.folder-row {
  display: flex;
  align-items: center;
  gap: 4px;
  padding: 4px 8px 4px 2px;
  border-radius: 8px;
}
.folder-row:hover {
  background: var(--hover-bg);
}
.twist {
  display: inline-flex;
  align-items: center;
  justify-content: center;
  width: 26px;
  height: 26px;
  border: none;
  border-radius: 6px;
  background: transparent;
  color: var(--panel-muted);
  cursor: pointer;
}
.check {
  display: flex;
  align-items: center;
  gap: 8px;
  flex: 1;
  min-width: 0;
  cursor: pointer;
}
.check input {
  flex-shrink: 0;
  width: 16px;
  height: 16px;
  accent-color: var(--primary);
}
.fname {
  font-weight: 600;
}
.items {
  list-style: none;
  margin: 0 0 4px;
  padding: 0 0 0 30px;
}
.items li {
  padding: 3px 8px;
  border-radius: 8px;
}
.items li:hover {
  background: var(--hover-bg);
}
.btitle {
  white-space: nowrap;
  overflow: hidden;
  text-overflow: ellipsis;
  min-width: 0;
}
.host {
  margin-left: auto;
  flex-shrink: 0;
  max-width: 40%;
  white-space: nowrap;
  overflow: hidden;
  text-overflow: ellipsis;
}
.small {
  font-size: 12px;
}
.dim {
  opacity: 0.6;
}
.tag {
  flex-shrink: 0;
  font-size: 11px;
  padding: 0 5px;
  border-radius: 4px;
  background: var(--input-bg);
}
.target {
  margin: 14px 0 0;
}
@media (max-width: 640px) {
  .toolbar {
    flex-wrap: wrap;
  }
  .toolbar .grow {
    flex-basis: 100%;
  }
  .tree {
    max-height: 46dvh;
  }
  .items {
    padding-left: 22px;
  }
}
@media (max-width: 420px) {
  .host {
    display: none;
  }
}
kbd {
  font-family: inherit;
  font-size: 12px;
  padding: 0 4px;
  border: 1px solid var(--panel-border);
  border-radius: 4px;
}
</style>
