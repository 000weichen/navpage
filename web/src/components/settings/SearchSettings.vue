<script setup lang="ts">
import { computed, reactive, ref } from 'vue'
import { ArrowDown, ArrowUp, Plus, Trash2 } from 'lucide-vue-next'
import { useAppStore } from '../../stores/app'
import { normalizeUrl } from '../../utils/validate'
import Switch from '../ui/Switch.vue'

const store = useAppStore()
const search = computed(() => store.settings.search)
const draft = reactive({ name: '', url: '' })
const error = ref('')

function move(i: number, d: number) {
  const list = search.value.engines
  const j = i + d
  if (j < 0 || j >= list.length) return
  ;[list[i], list[j]] = [list[j], list[i]]
}

function remove(i: number) {
  const list = search.value.engines
  if (list.length <= 1) return
  const [e] = list.splice(i, 1)
  if (search.value.engine === e.id) search.value.engine = list[0].id
}

function add() {
  const name = draft.name.trim()
  const url = draft.url.trim()
  if (!name) return (error.value = '请填写名称')
  if (!url.includes('%s')) return (error.value = '地址中需要包含 %s 作为关键词占位符')
  if (!/^https?:\/\//i.test(url) || !normalizeUrl(url.replace(/%s/g, 'x'))) return (error.value = '地址格式不正确')
  error.value = ''
  search.value.engines.push({ id: 'e' + Date.now().toString(36), name, url })
  draft.name = ''
  draft.url = ''
}
</script>

<template>
  <div>
    <Switch v-model="search.enabled" label="显示搜索栏" />
    <Switch v-model="search.newTab" label="搜索结果在新标签页打开" />

    <div class="field">
      <span class="field-label">搜索引擎（点击设为默认）</span>
      <ul class="engines">
        <li v-for="(e, i) in search.engines" :key="e.id" :class="{ on: search.engine === e.id }">
          <button type="button" class="pick" :aria-pressed="search.engine === e.id" @click="search.engine = e.id">
            <span class="radio" />
            <span class="name">{{ e.name }}</span>
            <span class="url">{{ e.url }}</span>
          </button>
          <button type="button" class="btn btn-icon btn-sm btn-ghost" :aria-label="'上移 ' + e.name" :disabled="i === 0" @click="move(i, -1)"><ArrowUp :size="14" /></button>
          <button type="button" class="btn btn-icon btn-sm btn-ghost" :aria-label="'下移 ' + e.name" :disabled="i === search.engines.length - 1" @click="move(i, 1)"><ArrowDown :size="14" /></button>
          <button type="button" class="btn btn-icon btn-sm btn-ghost btn-danger" :aria-label="'删除 ' + e.name" :disabled="search.engines.length <= 1" @click="remove(i)"><Trash2 :size="14" /></button>
        </li>
      </ul>
    </div>

    <form class="field" @submit.prevent="add">
      <span class="field-label">添加自定义引擎</span>
      <div class="row">
        <input v-model="draft.name" class="input name-in" placeholder="名称" aria-label="引擎名称" maxlength="20" />
        <input v-model="draft.url" class="input grow" placeholder="https://example.com/search?q=%s" aria-label="搜索地址模板" />
        <button type="submit" class="btn btn-icon" aria-label="添加"><Plus :size="16" /></button>
      </div>
      <div class="field-error">{{ error }}</div>
    </form>
    <p class="field-hint">快捷键：按 <kbd>/</kbd> 聚焦搜索框；搜索框为空时按 <kbd>Tab</kbd> 切换引擎；输入网址直接回车可打开。</p>
  </div>
</template>

<style scoped>
.engines {
  list-style: none;
  margin: 0;
  padding: 0;
}
.engines li {
  display: flex;
  align-items: center;
  gap: 2px;
  padding: 2px;
  border-radius: 10px;
}
.engines li.on {
  background: rgba(var(--primary-rgb), 0.1);
}
.pick {
  flex: 1;
  min-width: 0;
  display: flex;
  align-items: center;
  gap: 8px;
  height: 34px;
  padding: 0 8px;
  border: none;
  background: transparent;
  cursor: pointer;
  text-align: left;
}
.radio {
  width: 14px;
  height: 14px;
  border-radius: 50%;
  border: 2px solid var(--panel-muted);
  flex-shrink: 0;
}
.on .radio {
  border-color: var(--primary);
  background: radial-gradient(var(--primary) 40%, transparent 45%);
}
.name {
  font-weight: 500;
  white-space: nowrap;
}
.url {
  flex: 1;
  min-width: 0;
  font-size: 12px;
  color: var(--panel-muted);
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
}
.name-in {
  width: 100px;
}
kbd {
  padding: 0 5px;
  border-radius: 4px;
  border: 1px solid var(--panel-border);
  font-family: inherit;
}
</style>
