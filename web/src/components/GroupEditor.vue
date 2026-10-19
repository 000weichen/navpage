<script setup lang="ts">
import { computed, reactive, ref, watch } from 'vue'
import { useAppStore } from '../stores/app'
import { errMsg, useUiStore } from '../stores/ui'
import { emojiChoices, groupIcons } from '../utils/icons'
import GroupIcon from './GroupIcon.vue'
import Modal from './ui/Modal.vue'
import Switch from './ui/Switch.vue'

const store = useAppStore()
const ui = useUiStore()
const form = reactive({ name: '', icon: '', private: false })
const error = ref('')
const busy = ref(false)
const editing = computed(() => ui.groupEditor.group)

const open = computed({
  get: () => ui.groupEditor.open,
  set: (v: boolean) => (ui.groupEditor.open = v),
})

watch(open, (v) => {
  if (!v) return
  const g = editing.value
  form.name = g?.name ?? ''
  form.icon = g?.icon ?? 'lucide:folder'
  form.private = g?.private ?? false
  error.value = ''
}, { immediate: true })

async function save() {
  const name = form.name.trim()
  if (!name) {
    error.value = '请填写分组名称'
    return
  }
  if ([...name].length > 40) {
    error.value = '分组名称不能超过 40 个字符'
    return
  }
  busy.value = true
  try {
    if (editing.value) {
      await store.updateGroup(editing.value.id, { ...form, name })
    } else {
      const g = await store.createGroup({ ...form, name })
      // 新分组在页面末尾，滚动过去方便继续添加书签
    store.selectGroup(g.id)
    }
    open.value = false
  } catch (e) {
    error.value = errMsg(e)
  } finally {
    busy.value = false
  }
}

async function remove() {
  const g = editing.value
  if (!g) return
  const msg = g.bookmarks.length ? `确定删除分组「${g.name}」及其中的 ${g.bookmarks.length} 个书签吗？` : `确定删除分组「${g.name}」吗？`
  if (!(await ui.confirm(msg, { danger: true, confirmText: '删除' }))) return
  try {
    await store.deleteGroup(g.id)
    open.value = false
    ui.toast('分组已删除', 'success')
  } catch (e) {
    error.value = errMsg(e)
  }
}
</script>

<template>
  <Modal v-model:open="open" :title="editing ? '编辑分组' : '新建分组'" width="480px">
    <form id="group-form" @submit.prevent="save">
      <div class="field">
        <label for="group-name">名称</label>
        <div class="row">
          <span class="preview"><GroupIcon :icon="form.icon" :size="22" /></span>
          <input id="group-name" v-model="form.name" class="input grow" maxlength="40" :aria-invalid="!!error" autofocus />
        </div>
        <div class="field-error" role="alert">{{ error }}</div>
      </div>
      <div class="field">
        <span class="field-label">图标</span>
        <div class="icons" role="radiogroup" aria-label="选择图标">
          <button
            v-for="(_, key) in groupIcons"
            :key="key"
            type="button"
            role="radio"
            :aria-checked="form.icon === 'lucide:' + key"
            :aria-label="key"
            :class="{ on: form.icon === 'lucide:' + key }"
            @click="form.icon = 'lucide:' + key"
          >
            <GroupIcon :icon="'lucide:' + key" :size="18" />
          </button>
          <button
            v-for="e in emojiChoices"
            :key="e"
            type="button"
            role="radio"
            :aria-checked="form.icon === e"
            :class="{ on: form.icon === e }"
            @click="form.icon = e"
          >
            {{ e }}
          </button>
        </div>
        <div class="row">
          <label for="group-emoji" class="field-hint">或输入任意 emoji / 文字：</label>
          <input
            id="group-emoji"
            class="input emoji"
            maxlength="8"
            :value="form.icon.startsWith('lucide:') ? '' : form.icon"
            placeholder="🚀"
            @input="form.icon = ($event.target as HTMLInputElement).value.trim() || 'lucide:folder'"
          />
        </div>
      </div>
      <Switch v-model="form.private" label="私密分组" hint="开启后访客（未登录）看不到这个分组" />
    </form>
    <template #footer>
      <button v-if="editing" type="button" class="btn btn-danger del" @click="remove">删除分组</button>
      <button type="button" class="btn" @click="open = false">取消</button>
      <button type="submit" form="group-form" class="btn btn-primary" :disabled="busy">保存</button>
    </template>
  </Modal>
</template>

<style scoped>
.preview {
  width: 38px;
  height: 38px;
  display: flex;
  align-items: center;
  justify-content: center;
  border-radius: 10px;
  background: var(--input-bg);
  border: 1px solid var(--panel-border);
  flex-shrink: 0;
}
.icons {
  display: grid;
  grid-template-columns: repeat(auto-fill, minmax(36px, 1fr));
  gap: 4px;
  max-height: 180px;
  overflow-y: auto;
  padding: 4px;
  border-radius: 10px;
  background: var(--input-bg);
}
.icons button {
  height: 36px;
  border: 1px solid transparent;
  border-radius: 8px;
  background: transparent;
  cursor: pointer;
  display: flex;
  align-items: center;
  justify-content: center;
  font-size: 18px;
}
.icons button:hover {
  background: var(--hover-bg);
}
.icons button.on {
  border-color: var(--primary);
  background: rgba(var(--primary-rgb), 0.15);
}
.emoji {
  width: 90px;
}
.del {
  margin-right: auto;
}
</style>
