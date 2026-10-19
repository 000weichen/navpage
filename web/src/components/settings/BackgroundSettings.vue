<script setup lang="ts">
import { computed, ref } from 'vue'
import { LoaderCircle, Upload } from 'lucide-vue-next'
import { api } from '../../api'
import { useAppStore } from '../../stores/app'
import { errMsg, useUiStore } from '../../stores/ui'
import type { BackgroundType } from '../../types'
import { normalizeUrl } from '../../utils/validate'
import ColorInput from '../ui/ColorInput.vue'
import Segmented from '../ui/Segmented.vue'
import Slider from '../ui/Slider.vue'

const store = useAppStore()
const ui = useUiStore()
const bg = computed(() => store.settings.background)
const busy = ref(false)
const urlDraft = ref(bg.value.url)
const urlError = ref('')
const fileInput = ref<HTMLInputElement | null>(null)

const types: { value: BackgroundType; label: string }[] = [
  { value: 'bing', label: '必应每日' },
  { value: 'upload', label: '上传图片' },
  { value: 'url', label: '图片链接' },
  { value: 'color', label: '纯色' },
  { value: 'gradient', label: '渐变' },
]

async function onFile(e: Event) {
  const file = (e.target as HTMLInputElement).files?.[0]
  if (!file) return
  if (file.size > 10 * 1024 * 1024) {
    ui.toast('背景图片不能超过 10MB', 'error')
    return
  }
  busy.value = true
  try {
    const r = await api.upload(file, 'background')
    bg.value.upload = r.path
    bg.value.type = 'upload'
  } catch (err) {
    ui.toast(errMsg(err), 'error')
  } finally {
    busy.value = false
    if (fileInput.value) fileInput.value.value = ''
  }
}

function applyUrl() {
  const u = normalizeUrl(urlDraft.value)
  if (!u) {
    urlError.value = '请输入有效的 http/https 图片地址'
    return
  }
  urlError.value = ''
  bg.value.url = u
}
</script>

<template>
  <div>
    <div class="field">
      <span class="field-label">背景来源</span>
      <Segmented v-model="bg.type" :options="types" label="背景来源" />
    </div>

    <div v-if="bg.type === 'bing'" class="field-hint box">每天自动更换必应壁纸，图片由服务端下载并缓存，访客浏览时不直接请求必应。</div>

    <div v-else-if="bg.type === 'upload'" class="field">
      <div class="row">
        <input id="bg-file" ref="fileInput" type="file" accept="image/*" class="sr-only" @change="onFile" />
        <label for="bg-file" class="btn" role="button" tabindex="0" @keydown.enter.prevent="fileInput?.click()">
          <LoaderCircle v-if="busy" class="spin" :size="16" />
          <Upload v-else :size="16" />
          {{ bg.upload ? '更换图片' : '选择图片' }}
        </label>
        <span class="field-hint">最大 10MB</span>
      </div>
      <img v-if="bg.upload" :src="bg.upload" alt="当前背景预览" class="thumb" />
    </div>

    <div v-else-if="bg.type === 'url'" class="field">
      <label for="bg-url">图片地址</label>
      <div class="row">
        <input id="bg-url" v-model="urlDraft" class="input grow" placeholder="https://example.com/wallpaper.jpg" :aria-invalid="!!urlError" @keydown.enter.prevent="applyUrl" />
        <button type="button" class="btn" @click="applyUrl">应用</button>
      </div>
      <div class="field-error">{{ urlError }}</div>
    </div>

    <ColorInput v-else-if="bg.type === 'color'" v-model="bg.color" label="背景颜色" />

    <template v-else>
      <ColorInput v-model="bg.gradient.from" label="起始颜色" />
      <ColorInput v-model="bg.gradient.to" label="结束颜色" />
      <Slider v-model="bg.gradient.angle" label="渐变角度" :min="0" :max="360" :step="5" unit="°" />
    </template>

    <Slider v-model="bg.blur" label="模糊度" :min="0" :max="40" unit="px" />
    <Slider v-model="bg.mask" label="遮罩暗度" :min="0" :max="0.9" :step="0.05" percent />
    <p class="field-hint">提示：图片较亮时适当提高遮罩暗度，可以让白色文字更清晰。</p>
  </div>
</template>

<style scoped>
.box {
  padding: 10px 12px;
  margin-bottom: 14px;
  border-radius: 10px;
  background: var(--input-bg);
}
.thumb {
  width: 100%;
  max-height: 180px;
  object-fit: cover;
  border-radius: 10px;
  margin-top: 6px;
}
</style>
