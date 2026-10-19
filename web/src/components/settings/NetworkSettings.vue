<script setup lang="ts">
import { computed } from 'vue'
import { useAppStore } from '../../stores/app'
import type { NetworkMode } from '../../types'
import { isPrivateHost } from '../../utils/network'
import Segmented from '../ui/Segmented.vue'

const store = useAppStore()
const net = computed(() => store.settings.network)
const modes: { value: NetworkMode; label: string }[] = [
  { value: 'auto', label: '自动识别' },
  { value: 'internal', label: '总是内网' },
  { value: 'external', label: '总是外网' },
]

const hostsText = computed({
  get: () => net.value.internalHosts.join('\n'),
  set: (v: string) => {
    net.value.internalHosts = v.split(/\s+/).map((s) => s.trim()).filter(Boolean).slice(0, 20)
  },
})

const host = location.hostname
const detected = computed(() => isPrivateHost(host, net.value.internalHosts))
</script>

<template>
  <div>
    <div class="field">
      <span class="field-label">默认网络模式</span>
      <Segmented v-model="net.mode" :options="modes" label="默认网络模式" />
      <div class="field-hint">
        自动识别：通过内网 IP、localhost 或下方域名访问导航页时，书签使用内网地址，否则使用外网地址。
        顶栏的网络按钮可以为当前设备单独切换。
      </div>
    </div>
    <div class="field">
      <label for="int-hosts">视为内网的访问域名</label>
      <textarea id="int-hosts" v-model.lazy="hostsText" class="input" rows="4" placeholder="nav.home.example.com&#10;*.lan.example.com" />
      <div class="field-hint">每行一个，支持 *.example.com 通配。适用于在内网用域名访问导航页的情况。</div>
    </div>
    <div class="box">
      当前访问地址 <b>{{ host }}</b> 被识别为 <b>{{ detected ? '内网' : '外网' }}</b>，
      本设备正在使用 <b>{{ store.useInternal ? '内网' : '外网' }}</b> 地址。
    </div>
  </div>
</template>

<style scoped>
.box {
  padding: 10px 12px;
  border-radius: 10px;
  background: var(--input-bg);
  font-size: 13px;
}
</style>
