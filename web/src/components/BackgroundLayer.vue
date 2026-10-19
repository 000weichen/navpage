<script setup lang="ts">
import { computed, ref, watch } from 'vue'
import { api } from '../api'
import { useAppStore } from '../stores/app'

const store = useAppStore()
const bg = computed(() => store.settings.background)
const bingInfo = ref<{ title: string; copyright: string } | null>(null)

function cssUrl(u: string): string {
  return `url("${u.replace(/["\\\n\r]/g, (c) => encodeURIComponent(c))}")`
}

function today(): string {
  const d = new Date()
  return `${d.getFullYear()}${String(d.getMonth() + 1).padStart(2, '0')}${String(d.getDate()).padStart(2, '0')}`
}

const imageStyle = computed(() => {
  const b = bg.value
  const style: Record<string, string> = {}
  switch (b.type) {
    case 'bing':
      style.backgroundImage = cssUrl(`/api/bing/image?d=${today()}`)
      break
    case 'upload':
      if (b.upload) style.backgroundImage = cssUrl(b.upload)
      break
    case 'url':
      if (b.url) style.backgroundImage = cssUrl(b.url)
      break
    case 'color':
      style.backgroundColor = b.color
      break
    case 'gradient':
      style.backgroundImage = `linear-gradient(${b.gradient.angle}deg, ${b.gradient.from}, ${b.gradient.to})`
      break
  }
  if (b.blur > 0) {
    style.filter = `blur(${b.blur}px)`
    // 放大一点，避免模糊后边缘露出底色
    style.transform = `scale(${1 + Math.min(b.blur, 40) / 200 + 0.02})`
  }
  return style
})

watch(
  () => bg.value.type,
  async (t) => {
    bingInfo.value = null
    if (t !== 'bing') return
    try {
      bingInfo.value = await api.bing()
    } catch {
      /* 壁纸信息获取失败时不显示版权 */
    }
  },
  { immediate: true },
)
</script>

<template>
  <div class="bg" aria-hidden="true">
    <div class="bg-image" :style="imageStyle" />
    <div class="bg-mask" :style="{ background: `rgba(0, 0, 0, ${bg.mask})` }" />
  </div>
  <a
    v-if="bingInfo && bg.type === 'bing'"
    class="copyright"
    :href="`https://www.bing.com/search?q=${encodeURIComponent(bingInfo.title || bingInfo.copyright)}`"
    target="_blank"
    rel="noopener noreferrer"
    :title="bingInfo.copyright"
  >
    {{ bingInfo.title || bingInfo.copyright }}
  </a>
</template>

<style scoped>
.bg {
  position: fixed;
  inset: 0;
  z-index: 0;
  overflow: hidden;
  background: #1e293b;
}
.bg-image {
  position: absolute;
  inset: 0;
  background-size: cover;
  background-position: center;
  transition: filter 0.2s;
}
.bg-mask {
  position: absolute;
  inset: 0;
}
.copyright {
  position: fixed;
  right: 14px;
  bottom: 10px;
  z-index: 2;
  max-width: 40vw;
  font-size: 12px;
  color: rgba(255, 255, 255, 0.7);
  text-decoration: none;
  text-shadow: var(--bg-text-shadow);
  white-space: nowrap;
  overflow: hidden;
  text-overflow: ellipsis;
}
.copyright:hover {
  color: #fff;
}
@media (max-width: 768px) {
  .copyright {
    display: none;
  }
}
</style>
