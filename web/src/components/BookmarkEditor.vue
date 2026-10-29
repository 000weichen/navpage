<script setup lang="ts">
import { computed, reactive, ref, watch } from 'vue'
import { LoaderCircle, Wand2 } from 'lucide-vue-next'
import { api } from '../api'
import { useAppStore } from '../stores/app'
import { errMsg, useUiStore } from '../stores/ui'
import type { BookmarkInput } from '../types'
import { emptyBookmark } from '../utils/defaults'
import { collectTags, MAX_TAG_LEN, MAX_TAGS } from '../utils/tags'
import { hasErrors, normalizeUrl, validateBookmark, type FormErrors } from '../utils/validate'
import IconPicker from './IconPicker.vue'
import Modal from './ui/Modal.vue'
import Switch from './ui/Switch.vue'

const store = useAppStore()
const ui = useUiStore()

const form = reactive<BookmarkInput>(emptyBookmark())
const groupId = ref('')
const errors = ref<FormErrors>({})
const serverError = ref('')
const busy = ref(false)
const fetching = ref(false)
const fetchMsg = ref('')
const tagDraft = ref('')
const editing = computed(() => ui.bookmarkEditor.bookmark)
const suggestions = computed(() =>
  collectTags(store.groups)
    .map((item) => item.tag)
    .filter((tag) => !form.tags.includes(tag))
    .slice(0, 12),
)

const open = computed({
  get: () => ui.bookmarkEditor.open,
  set: (v: boolean) => (ui.bookmarkEditor.open = v),
})

// immediate：组件是异步加载的，首次打开时 open 可能已经是 true
watch(open, (v) => {
  if (!v) return
  const b = editing.value
  const copy = (b ? JSON.parse(JSON.stringify({ ...b, id: undefined })) : {}) as Partial<BookmarkInput>
  Object.assign(form, emptyBookmark(), copy)
  form.tags = Array.isArray(copy.tags) ? [...copy.tags] : []
  tagDraft.value = ''
  groupId.value = ui.bookmarkEditor.groupId || store.activeGroup?.id || store.groups[0]?.id || ''
  errors.value = {}
  serverError.value = ''
  fetchMsg.value = ''
}, { immediate: true })

/** 从网址获取标题、描述和图标（只填充空字段，不覆盖用户已输入的内容）。 */
async function fetchMeta(force = false) {
  const target = normalizeUrl(form.url) || normalizeUrl(form.internalUrl)
  if (!target) {
    fetchMsg.value = '请先填写有效地址'
    return
  }
  fetching.value = true
  fetchMsg.value = ''
  try {
    const m = await api.meta(target)
    if (force || !form.title.trim()) form.title = m.title.slice(0, 60)
    if (force || !form.description.trim()) form.description = m.description.slice(0, 200)
    if (form.icon.type === 'auto' && m.icon) form.icon = { type: 'auto', value: m.icon }
    fetchMsg.value = m.title || m.icon ? '已自动填充' : '未获取到网站信息'
  } catch (e) {
    fetchMsg.value = errMsg(e)
  } finally {
    fetching.value = false
  }
}

function commitTags() {
  const parts = tagDraft.value.split(/[,，]/)
  const next = [...form.tags]
  const seen = new Set(next)
  for (const raw of parts) {
    const tag = raw.trim().replace(/\s+/g, ' ')
    if (!tag || seen.has(tag)) continue
    if ([...tag].length > MAX_TAG_LEN) {
      errors.value = { ...errors.value, tags: `单个标签不能超过 ${MAX_TAG_LEN} 个字符` }
      return
    }
    if (next.length >= MAX_TAGS) {
      errors.value = { ...errors.value, tags: `标签最多 ${MAX_TAGS} 个` }
      return
    }
    seen.add(tag)
    next.push(tag)
  }
  form.tags = next
  tagDraft.value = ''
  if (errors.value.tags) errors.value = { ...errors.value, tags: undefined }
}

function removeTag(index: number) {
  form.tags.splice(index, 1)
  if (errors.value.tags) errors.value = { ...errors.value, tags: undefined }
}

function onTagKeydown(e: KeyboardEvent) {
  if (e.key === 'Enter' || e.key === ',' || e.key === '，') {
    e.preventDefault()
    commitTags()
    return
  }
  if (e.key === 'Backspace' && !tagDraft.value && form.tags.length) {
    form.tags.pop()
  }
}

function onUrlBlur() {
  // 新建书签且标题为空时自动获取
  if (!editing.value && !form.title.trim() && (form.url || form.internalUrl)) void fetchMeta()
}

async function save() {
  errors.value = validateBookmark(form)
  if (hasErrors(errors.value)) return
  if (!groupId.value) {
    serverError.value = '请先创建分组'
    return
  }
  const payload: BookmarkInput = {
    ...form,
    url: normalizeUrl(form.url) || '',
    internalUrl: normalizeUrl(form.internalUrl) || '',
    title: form.title.trim(),
    description: form.description.trim(),
    tags: [...form.tags],
  }
  busy.value = true
  serverError.value = ''
  try {
    if (editing.value) await store.updateBookmark(editing.value.id, payload, groupId.value)
    else await store.createBookmark(groupId.value, payload)
    open.value = false
    ui.toast(editing.value ? '书签已更新' : '书签已添加', 'success')
  } catch (e) {
    serverError.value = errMsg(e)
  } finally {
    busy.value = false
  }
}

// 直接删除，提示里可以撤销
function remove() {
  const b = editing.value
  if (!b) return
  open.value = false
  store.removeBookmarks([b.id])
}
</script>

<template>
  <Modal v-model:open="open" :title="editing ? '编辑书签' : '添加书签'" width="580px">
    <form id="bookmark-form" novalidate @submit.prevent="save">
      <div class="field">
        <label for="bm-url">外网地址</label>
        <div class="row">
          <input
            id="bm-url"
            v-model="form.url"
            class="input grow"
            placeholder="https://example.com"
            inputmode="url"
            :aria-invalid="!!errors.url"
            aria-describedby="bm-url-err"
            autofocus
            @blur="onUrlBlur"
          />
          <button type="button" class="btn" :disabled="fetching" title="从网站获取标题、描述和图标" @click="fetchMeta(true)">
            <LoaderCircle v-if="fetching" class="spin" :size="16" />
            <Wand2 v-else :size="16" />
            获取
          </button>
        </div>
        <div id="bm-url-err" class="field-error">{{ errors.url }}</div>
        <div v-if="fetchMsg" class="field-hint" role="status">{{ fetchMsg }}</div>
      </div>
      <div class="field">
        <label for="bm-internal">内网地址（可选）</label>
        <input
          id="bm-internal"
          v-model="form.internalUrl"
          class="input"
          placeholder="http://192.168.1.10:8096"
          inputmode="url"
          :aria-invalid="!!errors.internalUrl"
          @blur="onUrlBlur"
        />
        <div class="field-error">{{ errors.internalUrl }}</div>
        <div class="field-hint">在内网访问导航页时自动使用该地址；访客永远看不到内网地址</div>
      </div>
      <div class="grid2">
        <div class="field">
          <label for="bm-title">标题</label>
          <input id="bm-title" v-model="form.title" class="input" maxlength="60" placeholder="留空使用域名" :aria-invalid="!!errors.title" />
          <div class="field-error">{{ errors.title }}</div>
        </div>
        <div class="field">
          <label for="bm-group">分组</label>
          <select id="bm-group" v-model="groupId" class="input">
            <option v-for="g in store.groups" :key="g.id" :value="g.id">{{ g.name }}</option>
          </select>
        </div>
      </div>
      <div class="field">
        <label for="bm-desc">描述</label>
        <input id="bm-desc" v-model="form.description" class="input" maxlength="200" :aria-invalid="!!errors.description" />
        <div class="field-error">{{ errors.description }}</div>
      </div>
      <div class="field">
        <label for="bm-tags">标签</label>
        <div class="tagbox" :class="{ invalid: !!errors.tags }">
          <span v-for="(tag, i) in form.tags" :key="tag" class="chip">
            {{ tag }}
            <button type="button" :aria-label="'移除标签 ' + tag" @click="removeTag(i)">×</button>
          </span>
          <input
            id="bm-tags"
            v-model="tagDraft"
            class="tag-input"
            :placeholder="form.tags.length ? '' : '输入后回车，多个用逗号分隔'"
            :aria-invalid="!!errors.tags"
            aria-describedby="bm-tags-hint"
            @keydown="onTagKeydown"
            @blur="commitTags"
          />
        </div>
        <div id="bm-tags-hint" class="field-hint">最多 {{ MAX_TAGS }} 个，每个 {{ MAX_TAG_LEN }} 个字符。首页可按标签筛选，并与搜索叠加</div>
        <div v-if="suggestions.length" class="suggest">
          <button v-for="tag in suggestions" :key="tag" type="button" @click="tagDraft = tag; commitTags()">{{ tag }}</button>
        </div>
        <div class="field-error">{{ errors.tags }}</div>
      </div>
      <IconPicker v-model="form.icon" :title="form.title" :url="normalizeUrl(form.url) || ''" :internal-url="normalizeUrl(form.internalUrl) || ''" :error="errors.icon" />
      <Switch v-model="form.newTab" label="在新标签页打开" />
      <Switch v-model="form.statusCheck" label="在线状态检测" hint="后台每 5 分钟检测一次，书签图标右下角显示绿点/红点（仅管理员可见）" />
      <Switch v-model="form.private" label="私密书签" hint="访客（未登录）看不到这个书签" />
      <div v-if="serverError" class="field-error" role="alert">{{ serverError }}</div>
    </form>
    <template #footer>
      <button v-if="editing" type="button" class="btn btn-danger del" @click="remove">删除</button>
      <button type="button" class="btn" @click="open = false">取消</button>
      <button type="submit" form="bookmark-form" class="btn btn-primary" :disabled="busy">{{ busy ? '保存中…' : '保存' }}</button>
    </template>
  </Modal>
</template>

<style scoped>
.grid2 {
  display: grid;
  grid-template-columns: 1fr 1fr;
  gap: 0 12px;
}
.del {
  margin-right: auto;
}
.tagbox {
  display: flex;
  flex-wrap: wrap;
  align-items: center;
  gap: 6px;
  min-height: 38px;
  padding: 4px 8px;
  border-radius: var(--radius-sm);
  border: 1px solid var(--panel-border);
  background: var(--input-bg);
}
.tagbox.invalid {
  border-color: var(--danger);
}
.chip {
  display: inline-flex;
  align-items: center;
  gap: 2px;
  max-width: 100%;
  height: 24px;
  padding: 0 4px 0 8px;
  border-radius: 999px;
  background: rgba(var(--primary-rgb), 0.14);
  color: var(--panel-fg);
  font-size: 12px;
}
.chip button {
  border: none;
  background: transparent;
  color: inherit;
  cursor: pointer;
  line-height: 1;
  padding: 0 4px;
}
.tag-input {
  flex: 1;
  min-width: 120px;
  height: 26px;
  border: none;
  background: transparent;
  outline: none;
  color: var(--panel-fg);
}
.suggest {
  display: flex;
  flex-wrap: wrap;
  gap: 6px;
}
.suggest button {
  height: 24px;
  padding: 0 8px;
  border-radius: 999px;
  border: 1px solid var(--panel-border);
  background: transparent;
  color: var(--panel-muted);
  cursor: pointer;
  font-size: 12px;
}
@media (max-width: 520px) {
  .grid2 {
    grid-template-columns: 1fr;
  }
}
</style>
