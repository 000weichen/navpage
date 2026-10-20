<script setup lang="ts">
import { computed, onBeforeUnmount, reactive, ref, watch } from 'vue'
import { Check, LoaderCircle, Radar, RefreshCw, Square } from 'lucide-vue-next'
import { api } from '../api'
import { useAppStore } from '../stores/app'
import { errMsg, useUiStore } from '../stores/ui'
import type { BookmarkInput, DockerContainer, ScanInfo, ScanResult, ScanSnapshot } from '../types'
import { isJunkTitle, normUrl } from '../utils/health'
import { isPrivateHost } from '../utils/network'
import { countPorts } from '../utils/validate'
import BookmarkIcon from './BookmarkIcon.vue'
import Modal from './ui/Modal.vue'
import Segmented from './ui/Segmented.vue'

const store = useAppStore()
const ui = useUiStore()

const tab = ref<'lan' | 'docker'>('lan')
const info = ref<ScanInfo | null>(null)
const targets = ref('')
const portsText = ref('')
const job = ref<ScanSnapshot | null>(null)
const error = ref('')
const groupId = ref('')
const adding = ref(false)
const selected = reactive(new Set<string>())
const names = reactive<Record<string, string>>({})
let timer: ReturnType<typeof setTimeout> | undefined

// Docker
const containers = ref<DockerContainer[]>([])
const dockerHost = ref(location.hostname)
const dockerLoading = ref(false)
const dockerPort = reactive<Record<string, number>>({})
const dockerSelected = reactive(new Set<string>())

const running = computed(() => job.value?.state === 'running')
const progress = computed(() => (job.value && job.value.total ? Math.round((job.value.done / job.value.total) * 100) : 0))

const norm = normUrl
const existing = computed(() => {
  const s = new Set<string>()
  store.groups.forEach((g) => g.bookmarks.forEach((b) => {
    if (b.url) s.add(norm(b.url))
    if (b.internalUrl) s.add(norm(b.internalUrl))
  }))
  return s
})
const existingTitles = computed(() => new Set(store.groups.flatMap((g) => g.bookmarks.map((b) => b.title.trim().toLowerCase()))))

const keyOf = (r: ScanResult) => `${r.ip}:${r.port}`
const defaultName = (r: ScanResult) => r.name || r.service || (isJunkTitle(r.title) ? '' : r.title) || `${r.ip}:${r.port}`

/**
 * 每个结果的重复提示：已添加（地址相同）、同名书签已存在、同一设备的其他端口
 * （例如飞牛同时开放 5666 / 5667，只默认勾选第一个）。
 */
const dupOf = computed(() => {
  const out = new Map<string, string>()
  const firstOfService = new Map<string, string>()
  for (const r of job.value?.results ?? []) {
    const k = keyOf(r)
    if (existing.value.has(norm(r.url))) {
      out.set(k, '已添加')
      continue
    }
    if (existingTitles.value.has(defaultName(r).trim().toLowerCase()) && !isJunkTitle(defaultName(r))) {
      out.set(k, '同名书签已存在')
      continue
    }
    if (r.service) {
      const sk = `${r.ip}|${r.service}`
      const first = firstOfService.get(sk)
      if (first) out.set(k, `同一设备的其他端口（${first}）`)
      else firstOfService.set(sk, String(r.port))
    }
  }
  return out
})

// 按服务类型自动分组：识别出类别的放进对应分组（没有就新建），其余放进“其他服务”
const autoGroup = ref(false)
const categoryIcons: Record<string, string> = {
  影音媒体: 'lucide:film', '存储与 NAS': 'lucide:hard-drive', 网络设备: 'lucide:router',
  开发运维: 'lucide:server', 智能家居: 'lucide:house', 其他服务: 'lucide:layers',
}

watch(
  () => ui.scanOpen,
  async (open) => {
    if (!open) {
      stopPolling()
      return
    }
    groupId.value = store.activeGroup?.id ?? store.groups[0]?.id ?? ''
    error.value = ''
    if (!info.value) {
      try {
        info.value = await api.scanInfo()
        targets.value = info.value.suggestions.join(', ')
        portsText.value = info.value.ports.join(', ')
      } catch (e) {
        error.value = errMsg(e)
      }
    }
  },
  { immediate: true },
)

// 端口支持单个和范围（80, 443, 8000-8100），原样交给后端解析，这里只做即时计数与校验
const portsInfo = computed(() => countPorts(portsText.value))
const portPresets = computed(() => [
  { label: '常用服务', value: info.value?.ports.join(', ') ?? '' },
  { label: '1-10000', value: '1-10000' },
  { label: '全部端口', value: '1-65535' },
])

async function start() {
  error.value = ''
  selected.clear()
  try {
    job.value = await api.startScan(targets.value, portsText.value.trim())
    poll()
  } catch (e) {
    error.value = errMsg(e)
  }
}

function poll() {
  stopPolling()
  timer = setTimeout(async () => {
    if (!job.value) return
    try {
      const prev = new Set(job.value.results.map(keyOf))
      job.value = await api.getScan(job.value.id)
      // 新发现且尚未添加过的服务默认勾选
      for (const r of job.value.results) {
        if (!prev.has(keyOf(r)) && !dupOf.value.has(keyOf(r))) selected.add(keyOf(r))
      }
      if (job.value.state === 'running' && ui.scanOpen) poll()
    } catch (e) {
      error.value = errMsg(e)
    }
  }, 800)
}

function stopPolling() {
  clearTimeout(timer)
}

async function cancel() {
  if (!job.value) return
  try {
    await api.cancelScan(job.value.id)
  } catch {
    /* 忽略 */
  }
}

const allSelected = computed(() => !!job.value?.results.length && job.value.results.every((r) => selected.has(keyOf(r))))
function toggleAll() {
  if (!job.value) return
  if (allSelected.value) selected.clear()
  else job.value.results.forEach((r) => selected.add(keyOf(r)))
}
function toggle(set: Set<string>, k: string) {
  if (set.has(k)) set.delete(k)
  else set.add(k)
}

/** 把书签分批加入各自的分组：buckets 的键是分组 ID。 */
async function addBookmarks(buckets: Map<string, Partial<BookmarkInput>[]>, done: () => void) {
  if (!buckets.size || [...buckets.keys()].some((id) => !id)) {
    error.value = '请先创建分组'
    return
  }
  adding.value = true
  try {
    let n = 0
    for (const [gid, list] of buckets) n += (await store.batchAdd(gid, list)).length
    ui.toast(`已添加 ${n} 个书签${buckets.size > 1 ? `到 ${buckets.size} 个分组` : ''}`, 'success')
    done()
  } catch (e) {
    error.value = errMsg(e)
  } finally {
    adding.value = false
  }
}

/** 找到同名分组，没有就新建。 */
async function groupForCategory(cat: string): Promise<string> {
  const g = store.groups.find((x) => x.name === cat)
  if (g) return g.id
  return (await store.createGroup({ name: cat, icon: categoryIcons[cat] ?? 'lucide:folder', private: false })).id
}

async function addScanned() {
  const picked = (job.value?.results ?? []).filter((r) => selected.has(keyOf(r)))
  const toInput = (r: ScanResult): Partial<BookmarkInput> => ({
    title: (names[keyOf(r)] ?? defaultName(r)).trim().slice(0, 60),
    internalUrl: r.url,
    url: '',
    icon: { type: 'auto', value: r.icon || '' },
    statusCheck: true,
    newTab: true,
  })
  const buckets = new Map<string, Partial<BookmarkInput>[]>()
  try {
    for (const r of picked) {
      const gid = autoGroup.value ? await groupForCategory(r.category || '其他服务') : groupId.value
      buckets.set(gid, [...(buckets.get(gid) ?? []), toInput(r)])
    }
  } catch (e) {
    error.value = '创建分组失败：' + errMsg(e)
    return
  }
  void addBookmarks(buckets, () => selected.clear())
}

// ---- Docker 容器 ----
async function loadContainers() {
  dockerLoading.value = true
  error.value = ''
  try {
    containers.value = (await api.dockerContainers()).containers
    containers.value.forEach((c) => {
      if (c.ports.length && !dockerPort[c.id]) dockerPort[c.id] = c.ports[0].public
    })
  } catch (e) {
    error.value = errMsg(e)
  } finally {
    dockerLoading.value = false
  }
}

watch(tab, (t) => {
  if (t === 'docker' && !containers.value.length) void loadContainers()
})

const tlsPorts = new Set([443, 5001, 8443, 8920, 9443])
function containerUrl(c: DockerContainer): string {
  const port = dockerPort[c.id]
  if (!port) return c.labelUrl ?? ''
  const scheme = tlsPorts.has(port) ? 'https' : 'http'
  const host = dockerHost.value.includes(':') && !dockerHost.value.startsWith('[') ? `[${dockerHost.value}]` : dockerHost.value
  return `${scheme}://${host}${(scheme === 'http' && port === 80) || (scheme === 'https' && port === 443) ? '' : ':' + port}`
}

function addContainers() {
  const privateHost = isPrivateHost(dockerHost.value)
  const list = containers.value
    .filter((c) => dockerSelected.has(c.id))
    .map<Partial<BookmarkInput>>((c) => {
      const built = dockerPort[c.id] ? containerUrl(c) : ''
      const b: Partial<BookmarkInput> = {
        title: (c.labelName || c.name).slice(0, 60),
        description: c.image.slice(0, 200),
        icon: { type: 'auto', value: '' },
        statusCheck: true,
        newTab: true,
      }
      if (c.labelUrl) {
        b.url = c.labelUrl
        b.internalUrl = privateHost ? built : ''
      } else if (privateHost) {
        b.internalUrl = built
        b.url = ''
      } else {
        b.url = built
        b.internalUrl = ''
      }
      return b
    })
  void addBookmarks(new Map([[groupId.value, list]]), () => dockerSelected.clear())
}

onBeforeUnmount(stopPolling)
</script>

<template>
  <Modal v-model:open="ui.scanOpen" title="发现服务" width="780px">
    <div v-if="info?.docker || store.docker" class="field">
      <Segmented v-model="tab" :options="[{ value: 'lan', label: '局域网扫描' }, { value: 'docker', label: 'Docker 容器' }]" label="发现方式" />
    </div>

    <template v-if="tab === 'lan'">
      <div class="grid2">
        <div class="field">
          <label for="scan-targets">网段 / IP</label>
          <input id="scan-targets" v-model="targets" class="input" placeholder="192.168.1.0/24" :disabled="running" />
          <div v-if="info && !info.suggestions.length" class="field-hint">
            未识别到局域网网段（容器使用 bridge 网络时属于正常情况），请手动填写，例如 192.168.1.0/24。
          </div>
          <div v-else class="field-hint">支持 CIDR（最大 /22）、单个 IP，多个用逗号分隔</div>
        </div>
        <div class="field">
          <label for="scan-ports">端口</label>
          <input
            id="scan-ports"
            v-model="portsText"
            class="input"
            placeholder="80, 443, 8000-8100"
            :aria-invalid="!!portsInfo.error"
            aria-describedby="scan-ports-hint"
            :disabled="running"
          />
          <div class="presets" role="group" aria-label="端口预设">
            <button
              v-for="p in portPresets"
              :key="p.label"
              type="button"
              class="btn btn-sm"
              :class="{ on: portsText.trim() === p.value }"
              :aria-pressed="portsText.trim() === p.value"
              :disabled="running || !p.value"
              @click="portsText = p.value"
            >
              {{ p.label }}
            </button>
          </div>
          <div v-if="portsInfo.error" id="scan-ports-hint" class="field-error">{{ portsInfo.error }}</div>
          <div v-else id="scan-ports-hint" class="field-hint">
            {{ portsInfo.count ? `共 ${portsInfo.count} 个端口` : '留空使用常用端口' }}。支持范围如 8000-8100；地址数 × 端口数最多
            {{ (info?.maxProbes ?? 131072).toLocaleString() }}，扫全部端口请只填一个 IP
          </div>
        </div>
      </div>
      <div class="row">
        <button
          v-if="!running"
          type="button"
          class="btn btn-primary"
          :disabled="!targets.trim() || !!portsInfo.error"
          @click="start"
        >
          <Radar :size="16" /> 开始扫描
        </button>
        <button v-else type="button" class="btn" @click="cancel"><Square :size="14" /> 停止</button>
        <div v-if="job" class="progress grow" role="progressbar" :aria-valuenow="progress" aria-valuemin="0" aria-valuemax="100">
          <div class="bar" :style="{ width: progress + '%' }" />
          <span class="ptxt">
            <LoaderCircle v-if="running" class="spin" :size="12" />
            {{ job.state === 'canceled' ? '已停止' : running ? `扫描中 ${progress}%` : '扫描完成' }}，发现 {{ job.results.length }} 个服务
          </span>
        </div>
      </div>

      <table v-if="job?.results.length" class="results">
        <thead>
          <tr>
            <th class="ck"><input type="checkbox" :checked="allSelected" aria-label="全选" @change="toggleAll" /></th>
            <th>名称</th>
            <th>地址</th>
            <th>识别</th>
          </tr>
        </thead>
        <tbody>
          <tr v-for="r in job.results" :key="keyOf(r)" :class="{ dim: dupOf.has(keyOf(r)) }">
            <td class="ck">
              <input type="checkbox" :checked="selected.has(keyOf(r))" :aria-label="'选择 ' + defaultName(r)" @change="toggle(selected, keyOf(r))" />
            </td>
            <td>
              <div class="name">
                <BookmarkIcon :icon="{ type: 'auto', value: r.icon }" :title="defaultName(r)" :size="24" />
                <input
                  class="input input-sm"
                  :value="names[keyOf(r)] ?? defaultName(r)"
                  :aria-label="'书签名称 ' + r.url"
                  maxlength="60"
                  @input="names[keyOf(r)] = ($event.target as HTMLInputElement).value"
                />
              </div>
            </td>
            <td><a :href="r.url" target="_blank" rel="noopener noreferrer">{{ r.url }}</a></td>
            <td class="svc">
              {{ r.service || '—' }}
              <span v-if="r.category" class="muted small cat">{{ r.category }}</span>
              <span v-if="dupOf.has(keyOf(r))" class="tag">{{ dupOf.get(keyOf(r)) }}</span>
            </td>
          </tr>
        </tbody>
      </table>
      <p v-else-if="job && !running" class="muted empty">没有发现 HTTP 服务。可以检查网段是否正确，或补充端口后重试。</p>
    </template>

    <template v-else>
      <div class="row field">
        <label for="docker-host" class="nowrap">主机地址</label>
        <input id="docker-host" v-model="dockerHost" class="input grow" placeholder="Docker 宿主机的 IP 或域名" />
        <button type="button" class="btn" :disabled="dockerLoading" @click="loadContainers">
          <RefreshCw :size="16" :class="{ spin: dockerLoading }" /> 刷新
        </button>
      </div>
      <p class="field-hint">列出本机 Docker 中映射了端口的容器。容器标签 navpage.name / navpage.url 可自定义名称和地址。</p>
      <table v-if="containers.length" class="results">
        <thead>
          <tr>
            <th class="ck" />
            <th>容器</th>
            <th>端口</th>
            <th>地址</th>
          </tr>
        </thead>
        <tbody>
          <tr v-for="c in containers" :key="c.id">
            <td class="ck">
              <input type="checkbox" :checked="dockerSelected.has(c.id)" :aria-label="'选择 ' + c.name" @change="toggle(dockerSelected, c.id)" />
            </td>
            <td>
              <div class="cname">{{ c.labelName || c.name }}</div>
              <div class="muted small">{{ c.image }}</div>
            </td>
            <td>
              <select v-if="c.ports.length > 1" v-model.number="dockerPort[c.id]" class="input input-sm" :aria-label="c.name + ' 端口'">
                <option v-for="p in c.ports" :key="p.public" :value="p.public">{{ p.public }} → {{ p.private }}</option>
              </select>
              <span v-else-if="c.ports.length">{{ c.ports[0].public }}</span>
              <span v-else class="muted">—</span>
            </td>
            <td class="small">{{ c.labelUrl || containerUrl(c) }}</td>
          </tr>
        </tbody>
      </table>
      <p v-else-if="!dockerLoading" class="muted empty">没有找到映射了端口的容器。</p>
    </template>

    <div v-if="error" class="field-error" role="alert">{{ error }}</div>

    <template #footer>
      <label v-if="tab === 'lan'" class="nowrap auto-group" title="影音媒体、存储与 NAS、网络设备等，分组不存在时自动创建">
        <input v-model="autoGroup" type="checkbox" /> 按服务类型分组
      </label>
      <label for="scan-group" class="nowrap">添加到</label>
      <select id="scan-group" v-model="groupId" class="input group-select" :disabled="tab === 'lan' && autoGroup">
        <option v-for="g in store.groups" :key="g.id" :value="g.id">{{ g.name }}</option>
      </select>
      <button
        v-if="tab === 'lan'"
        type="button"
        class="btn btn-primary"
        :disabled="!selected.size || adding"
        @click="addScanned"
      >
        <Check :size="16" /> 添加选中（{{ selected.size }}）
      </button>
      <button v-else type="button" class="btn btn-primary" :disabled="!dockerSelected.size || adding" @click="addContainers">
        <Check :size="16" /> 添加选中（{{ dockerSelected.size }}）
      </button>
    </template>
  </Modal>
</template>

<style scoped>
.grid2 {
  display: grid;
  grid-template-columns: 1fr 1fr;
  gap: 0 12px;
}
.presets {
  display: flex;
  flex-wrap: wrap;
  gap: 6px;
}
.presets .on {
  border-color: var(--primary);
  color: var(--primary);
}
.progress {
  position: relative;
  height: 30px;
  border-radius: 8px;
  background: var(--input-bg);
  overflow: hidden;
}
.bar {
  position: absolute;
  inset: 0 auto 0 0;
  background: rgba(var(--primary-rgb), 0.25);
  transition: width 0.3s;
}
.ptxt {
  position: relative;
  display: flex;
  align-items: center;
  gap: 6px;
  height: 100%;
  padding: 0 10px;
  font-size: 12px;
}
.results {
  width: 100%;
  margin-top: 14px;
  border-collapse: collapse;
  font-size: 13px;
}
.results th {
  text-align: left;
  font-weight: 500;
  color: var(--panel-muted);
  padding: 6px;
  border-bottom: 1px solid var(--panel-border);
}
.results td {
  padding: 6px;
  border-bottom: 1px solid var(--panel-border);
  vertical-align: middle;
}
.results a {
  color: var(--primary);
  text-decoration: none;
  word-break: break-all;
}
.ck {
  width: 32px;
}
.ck input {
  accent-color: var(--primary);
  width: 16px;
  height: 16px;
}
.name {
  display: flex;
  align-items: center;
  gap: 8px;
}
.input-sm {
  height: 30px;
  font-size: 13px;
}
.dim {
  opacity: 0.6;
}
.svc {
  white-space: nowrap;
}
.cat {
  display: block;
}
.auto-group {
  display: inline-flex;
  align-items: center;
  gap: 6px;
  margin-right: auto;
  cursor: pointer;
}
.auto-group input {
  accent-color: var(--primary);
}
.tag {
  display: inline-block;
  margin-top: 2px;
  white-space: normal;
  font-size: 11px;
  padding: 0 5px;
  border-radius: 4px;
  background: var(--input-bg);
}
.cname {
  font-weight: 500;
}
.small {
  font-size: 12px;
  word-break: break-all;
}
.empty {
  margin: 20px 0;
  text-align: center;
}
.nowrap {
  white-space: nowrap;
  font-size: 13px;
}
.group-select {
  width: auto;
  min-width: 140px;
  height: 36px;
}
@media (max-width: 640px) {
  .grid2 {
    grid-template-columns: 1fr;
  }
  .results th:nth-child(4),
  .results td:nth-child(4) {
    display: none;
  }
}
</style>
