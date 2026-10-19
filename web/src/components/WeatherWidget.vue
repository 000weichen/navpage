<script setup lang="ts">
import { computed, onBeforeUnmount, onMounted, ref, watch, type Component } from 'vue'
import {
  Cloud, CloudDrizzle, CloudFog, CloudLightning, CloudMoon, CloudRain, CloudSnow, CloudSun, Cloudy, Moon, Sun,
} from 'lucide-vue-next'
import { api } from '../api'
import { useAppStore } from '../stores/app'
import type { WeatherData, WeatherIcon } from '../types'

const store = useAppStore()
const data = ref<WeatherData | null>(null)
const error = ref('')
const open = ref(false)
let timer: ReturnType<typeof setInterval> | undefined

function iconFor(kind: WeatherIcon, day = true): Component {
  switch (kind) {
    case 'clear':
      return day ? Sun : Moon
    case 'partly':
      return day ? CloudSun : CloudMoon
    case 'overcast':
      return Cloudy
    case 'fog':
      return CloudFog
    case 'drizzle':
      return CloudDrizzle
    case 'rain':
      return CloudRain
    case 'snow':
      return CloudSnow
    case 'thunder':
      return CloudLightning
    default:
      return Cloud
  }
}

async function load() {
  try {
    data.value = await api.weather()
    error.value = ''
  } catch (e) {
    error.value = e instanceof Error ? e.message : '天气获取失败'
  }
}

// 相关设置变化后重新获取（后端有 30 分钟缓存）
const key = computed(() => {
  const w = store.settings.widgets.weather
  return [w.provider, w.city, w.useCoords, w.lat, w.lon].join('|')
})
let debounce: ReturnType<typeof setTimeout> | undefined
watch(key, () => {
  clearTimeout(debounce)
  debounce = setTimeout(load, 1200)
})

onMounted(() => {
  void load()
  timer = setInterval(load, 30 * 60 * 1000)
})
onBeforeUnmount(() => {
  clearInterval(timer)
  clearTimeout(debounce)
})

const weekday = (d: string) => {
  const date = new Date(d + 'T00:00:00')
  const today = new Date()
  today.setHours(0, 0, 0, 0)
  const diff = Math.round((date.getTime() - today.getTime()) / 86400000)
  return diff === 0 ? '今天' : diff === 1 ? '明天' : date.toLocaleDateString('zh-CN', { weekday: 'short' })
}
</script>

<template>
  <span v-if="error" class="weather err" :title="error">天气不可用</span>
  <span v-else-if="data" class="weather-wrap">
    <button
      type="button"
      class="weather"
      :aria-expanded="open"
      :title="`${data.location} ${data.text} ${data.temp}°C，体感 ${data.feelsLike}°C，湿度 ${data.humidity}%`"
      @click="open = !open"
    >
      <component :is="iconFor(data.icon, data.isDay)" :size="18" />
      <span>{{ data.location }}</span>
      <span>{{ Math.round(data.temp) }}°</span>
      <span>{{ data.text }}</span>
    </button>
    <div v-if="open && data.daily?.length" class="pop" role="dialog" aria-label="天气预报">
      <div class="now">
        体感 {{ Math.round(data.feelsLike) }}° · 湿度 {{ Math.round(data.humidity) }}% · 风速 {{ Math.round(data.windSpeed) }} km/h
      </div>
      <div v-for="d in data.daily" :key="d.date" class="day">
        <span class="wd">{{ weekday(d.date) }}</span>
        <component :is="iconFor(d.icon)" :size="16" />
        <span class="dt">{{ d.text }}</span>
        <span class="range">{{ Math.round(d.min) }}° / {{ Math.round(d.max) }}°</span>
      </div>
    </div>
  </span>
</template>

<style scoped>
.weather-wrap {
  position: relative;
}
.weather {
  display: inline-flex;
  align-items: center;
  gap: 6px;
  padding: 2px 8px;
  border: none;
  border-radius: 8px;
  background: transparent;
  color: inherit;
  text-shadow: inherit;
  cursor: pointer;
  font-size: inherit;
}
.weather:hover {
  background: rgba(255, 255, 255, 0.12);
}
.err {
  opacity: 0.7;
  font-size: 13px;
}
.pop {
  position: absolute;
  top: calc(100% + 6px);
  left: 50%;
  transform: translateX(-50%);
  z-index: 30;
  min-width: 240px;
  padding: 10px 12px;
  border-radius: 12px;
  background: var(--panel-bg);
  color: var(--panel-fg);
  border: 1px solid var(--panel-border);
  box-shadow: 0 12px 32px rgba(0, 0, 0, 0.25);
  text-shadow: none;
  font-size: 13px;
}
.now {
  color: var(--panel-muted);
  margin-bottom: 6px;
}
.day {
  display: flex;
  align-items: center;
  gap: 8px;
  padding: 4px 0;
}
.wd {
  width: 36px;
}
.dt {
  flex: 1;
}
.range {
  font-variant-numeric: tabular-nums;
}
</style>
