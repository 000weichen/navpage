<script setup lang="ts">
import { computed, onMounted, ref } from 'vue'
import { LocateFixed } from 'lucide-vue-next'
import { api } from '../../api'
import { useAppStore } from '../../stores/app'
import { errMsg, useUiStore } from '../../stores/ui'
import type { SecretsView, WeatherProvider } from '../../types'
import Segmented from '../ui/Segmented.vue'
import Switch from '../ui/Switch.vue'

const store = useAppStore()
const ui = useUiStore()
const w = computed(() => store.settings.widgets)
const weather = computed(() => w.value.weather)
const secrets = ref<SecretsView | null>(null)
const keyDraft = ref('')
const hostDraft = ref('')
const locating = ref(false)

const providers: { value: WeatherProvider; label: string }[] = [
  { value: 'openmeteo', label: 'Open-Meteo（免费）' },
  { value: 'qweather', label: '和风天气' },
]

onMounted(async () => {
  try {
    secrets.value = await api.getSecrets()
    hostDraft.value = secrets.value.qweatherHost
  } catch {
    /* 忽略 */
  }
})

async function saveSecrets(clear = false) {
  try {
    const body: { qweatherKey?: string; qweatherHost: string } = { qweatherHost: hostDraft.value.trim() }
    if (clear) body.qweatherKey = ''
    else if (keyDraft.value.trim()) body.qweatherKey = keyDraft.value.trim()
    secrets.value = await api.putSecrets(body)
    keyDraft.value = ''
    ui.toast(clear ? '已清除 API Key' : '和风天气配置已保存', 'success')
  } catch (e) {
    ui.toast(errMsg(e), 'error')
  }
}

function locate() {
  if (!navigator.geolocation) {
    ui.toast('浏览器不支持定位', 'error')
    return
  }
  locating.value = true
  navigator.geolocation.getCurrentPosition(
    (pos) => {
      weather.value.lat = Math.round(pos.coords.latitude * 1000) / 1000
      weather.value.lon = Math.round(pos.coords.longitude * 1000) / 1000
      weather.value.useCoords = true
      locating.value = false
      ui.toast('已使用当前位置', 'success')
    },
    (err) => {
      locating.value = false
      ui.toast('定位失败：' + err.message, 'error')
    },
    { timeout: 10000 },
  )
}
</script>

<template>
  <div>
    <h3 class="sec">时间</h3>
    <Switch v-model="w.clock" label="显示时钟" />
    <Switch v-model="w.showSeconds" label="显示秒" :disabled="!w.clock" />
    <Switch v-model="w.hour12" label="12 小时制" :disabled="!w.clock" />
    <Switch v-model="w.date" label="显示日期" />

    <h3 class="sec">一言</h3>
    <Switch v-model="w.hitokoto" label="显示一言" hint="来自 hitokoto.cn，无法访问时使用内置语录" />

    <h3 class="sec">天气</h3>
    <Switch v-model="weather.enabled" label="显示天气" hint="由服务端代理请求并缓存 30 分钟" />
    <template v-if="weather.enabled">
      <div class="field">
        <span class="field-label">数据来源</span>
        <Segmented v-model="weather.provider" :options="providers" label="天气数据来源" />
      </div>
      <div class="field">
        <label for="w-city">城市</label>
        <div class="row">
          <input
            id="w-city"
            v-model.lazy="weather.city"
            class="input grow"
            placeholder="如：北京、上海、Hangzhou"
            :disabled="weather.useCoords"
          />
          <button type="button" class="btn" :disabled="locating" @click="locate">
            <LocateFixed :size="16" /> 定位
          </button>
        </div>
        <div v-if="weather.useCoords" class="field-hint row">
          使用坐标 {{ weather.lat }}, {{ weather.lon }}
          <button type="button" class="btn btn-sm" @click="weather.useCoords = false">改用城市名</button>
        </div>
      </div>

      <div v-if="weather.provider === 'qweather'" class="qw">
        <div class="field">
          <label for="qw-key">API Key</label>
          <input
            id="qw-key"
            v-model="keyDraft"
            class="input"
            type="password"
            autocomplete="off"
            :placeholder="secrets?.qweatherKeySet ? '已设置（留空保持不变）' : '在和风天气控制台创建项目获取'"
          />
        </div>
        <div class="field">
          <label for="qw-host">API Host</label>
          <input id="qw-host" v-model="hostDraft" class="input" placeholder="xxxx.re.qweatherapi.com（留空使用 devapi.qweather.com）" />
          <div class="field-hint">新版和风天气为每个账号分配独立的 API Host，可在控制台“设置”中查看。Key 只保存在服务端，不会发送到浏览器。</div>
        </div>
        <div class="row">
          <button type="button" class="btn btn-primary" @click="saveSecrets()">保存和风天气配置</button>
          <button v-if="secrets?.qweatherKeySet" type="button" class="btn btn-danger" @click="saveSecrets(true)">清除 Key</button>
        </div>
      </div>
    </template>
  </div>
</template>

<style scoped>
.sec {
  margin: 18px 0 10px;
  font-size: 13px;
  font-weight: 600;
  color: var(--panel-muted);
}
.sec:first-child {
  margin-top: 0;
}
.qw {
  padding: 12px;
  border-radius: 12px;
  background: var(--input-bg);
}
</style>
