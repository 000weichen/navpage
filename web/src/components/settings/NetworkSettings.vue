<script setup lang="ts">
import { computed, onMounted, ref } from 'vue'
import { LoaderCircle, Send } from 'lucide-vue-next'
import { api } from '../../api'
import { useAppStore } from '../../stores/app'
import { errMsg, useUiStore } from '../../stores/ui'
import type { NetworkMode, SecretsView } from '../../types'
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

// ---- 离线通知 ----
const ui = useUiStore()
const secrets = ref<SecretsView | null>(null)
const notifyDraft = ref('')
const saving = ref(false)
const testing = ref(false)

onMounted(async () => {
  try {
    secrets.value = await api.getSecrets()
  } catch {
    /* 忽略 */
  }
})

async function saveNotify(url: string) {
  saving.value = true
  try {
    secrets.value = await api.putSecrets({ notifyUrl: url.trim() })
    notifyDraft.value = ''
    ui.toast(url ? '通知地址已保存，可以发送测试确认' : '已关闭离线通知', 'success')
  } catch (e) {
    ui.toast(errMsg(e), 'error')
  } finally {
    saving.value = false
  }
}

async function testNotify() {
  testing.value = true
  try {
    await api.testNotify()
    ui.toast('测试通知已发送', 'success')
  } catch (e) {
    ui.toast(errMsg(e), 'error', 5000)
  } finally {
    testing.value = false
  }
}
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

    <h3 class="sec">离线通知</h3>
    <p class="field-hint">
      开启了在线检测的书签连续两次检测失败（约 10 分钟）时发送通知，恢复后再发一次。地址里通常带有令牌，只保存在服务端。
    </p>
    <div class="field">
      <label for="notify-url">Webhook 地址</label>
      <input
        id="notify-url"
        v-model="notifyDraft"
        class="input"
        type="password"
        autocomplete="off"
        spellcheck="false"
        :placeholder="secrets?.notifySet ? `已设置（${secrets.notifyHost}），留空保持不变` : 'https://api.day.app/你的Key/{title}/{text}'"
      />
      <div class="field-hint">
        地址中可以用 <code>{title}</code> <code>{text}</code> 占位（GET 请求），例如 Bark、Telegram 的
        <code>sendMessage?chat_id=…&amp;text={text}</code>；不带占位符时 POST JSON（title / text / content），ntfy 地址发送纯文本。
      </div>
    </div>
    <div class="row">
      <button type="button" class="btn btn-primary" :disabled="!notifyDraft.trim() || saving" @click="saveNotify(notifyDraft)">保存</button>
      <button v-if="secrets?.notifySet" type="button" class="btn" :disabled="testing" @click="testNotify">
        <LoaderCircle v-if="testing" class="spin" :size="16" /><Send v-else :size="16" /> 发送测试
      </button>
      <button v-if="secrets?.notifySet" type="button" class="btn btn-danger" :disabled="saving" @click="saveNotify('')">关闭通知</button>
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
.sec {
  margin: 22px 0 6px;
  font-size: 13px;
  font-weight: 600;
  color: var(--panel-muted);
}
code {
  padding: 0 4px;
  border-radius: 4px;
  background: var(--input-bg);
  font-size: 11.5px;
}
</style>
