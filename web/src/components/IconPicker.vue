<script setup lang="ts">
import { ref } from 'vue'
import { LoaderCircle, RefreshCw, Upload } from 'lucide-vue-next'
import { api } from '../api'
import type { BookmarkIcon as Icon, IconType } from '../types'
import { errMsg } from '../stores/ui'
import BookmarkIcon from './BookmarkIcon.vue'
import Segmented from './ui/Segmented.vue'

const props = defineProps<{ title: string; url: string; internalUrl: string; error?: string }>()
const icon = defineModel<Icon>({ required: true })

const busy = ref(false)
const msg = ref('')
const fileInput = ref<HTMLInputElement | null>(null)

const types: { value: IconType; label: string }[] = [
  { value: 'auto', label: '自动获取' },
  { value: 'upload', label: '上传' },
  { value: 'url', label: '图片链接' },
  { value: 'letter', label: '文字' },
]

// 切换类型时保留各自的值，避免误清空
const memory: Partial<Record<IconType, string>> = { [icon.value.type]: icon.value.value }
function setType(t: IconType) {
  memory[icon.value.type] = icon.value.value
  icon.value = { type: t, value: memory[t] ?? '' }
  msg.value = ''
}

async function refetch() {
  if (!props.url && !props.internalUrl) {
    msg.value = '请先填写地址'
    return
  }
  busy.value = true
  msg.value = ''
  try {
    const r = await api.icon(props.url, props.internalUrl)
    icon.value = { type: 'auto', value: r.icon }
    msg.value = '已获取图标'
  } catch (e) {
    msg.value = errMsg(e) + '，将显示文字图标'
  } finally {
    busy.value = false
  }
}

async function onFile(e: Event) {
  const file = (e.target as HTMLInputElement).files?.[0]
  if (!file) return
  if (file.size > 5 * 1024 * 1024) {
    msg.value = '图标不能超过 5MB'
    return
  }
  busy.value = true
  msg.value = ''
  try {
    const r = await api.upload(file, 'icon')
    icon.value = { type: 'upload', value: r.path }
  } catch (err) {
    msg.value = errMsg(err)
  } finally {
    busy.value = false
    if (fileInput.value) fileInput.value.value = ''
  }
}
</script>

<template>
  <div class="field">
    <span class="field-label">图标</span>
    <div class="picker">
      <span class="preview"><BookmarkIcon :icon="icon" :title="title || '?'" :size="52" /></span>
      <div class="grow">
        <Segmented :model-value="icon.type" :options="types" label="图标类型" @update:model-value="setType" />
        <div class="ctl">
          <template v-if="icon.type === 'auto'">
            <button type="button" class="btn btn-sm" :disabled="busy" @click="refetch">
              <LoaderCircle v-if="busy" class="spin" :size="14" />
              <RefreshCw v-else :size="14" />
              重新获取
            </button>
            <span class="field-hint">优先从网站获取，失败时使用第三方服务，再失败显示首字母</span>
          </template>
          <template v-else-if="icon.type === 'upload'">
            <input ref="fileInput" type="file" accept="image/*,.ico,.svg" class="sr-only" id="icon-file" @change="onFile" />
            <label for="icon-file" class="btn btn-sm" role="button" tabindex="0" @keydown.enter.prevent="fileInput?.click()">
              <LoaderCircle v-if="busy" class="spin" :size="14" />
              <Upload v-else :size="14" />
              选择图片
            </label>
            <span class="field-hint">PNG / JPG / SVG / ICO / WebP，最大 5MB</span>
          </template>
          <input
            v-else-if="icon.type === 'url'"
            v-model="icon.value"
            class="input"
            placeholder="https://example.com/icon.png"
            aria-label="图标地址"
            :aria-invalid="!!error"
          />
          <input
            v-else
            v-model="icon.value"
            class="input"
            maxlength="4"
            placeholder="留空使用标题首字"
            aria-label="图标文字"
          />
        </div>
        <div v-if="error" class="field-error">{{ error }}</div>
        <div v-else-if="msg" class="field-hint" role="status">{{ msg }}</div>
      </div>
    </div>
  </div>
</template>

<style scoped>
.picker {
  display: flex;
  gap: 14px;
  align-items: flex-start;
}
.preview {
  --radius-sm: 12px;
  width: 64px;
  height: 64px;
  display: flex;
  align-items: center;
  justify-content: center;
  border-radius: 14px;
  background: var(--input-bg);
  border: 1px solid var(--panel-border);
  flex-shrink: 0;
}
.ctl {
  display: flex;
  align-items: center;
  flex-wrap: wrap;
  gap: 8px;
  margin-top: 8px;
}
</style>
