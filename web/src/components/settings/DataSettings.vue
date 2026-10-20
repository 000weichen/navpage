<script setup lang="ts">
import { ref } from 'vue'
import { Download, FileJson, FileUp, LoaderCircle, Stethoscope } from 'lucide-vue-next'
import { api } from '../../api'
import { useAppStore } from '../../stores/app'
import { errMsg, useUiStore } from '../../stores/ui'
import Segmented from '../ui/Segmented.vue'

const store = useAppStore()
const ui = useUiStore()
const busy = ref(false)
const jsonMode = ref<'merge' | 'replace'>('merge')
const jsonInput = ref<HTMLInputElement | null>(null)

async function exportJson() {
  busy.value = true
  try {
    const data = await api.exportData()
    const blob = new Blob([JSON.stringify(data, null, 2)], { type: 'application/json' })
    const a = document.createElement('a')
    a.href = URL.createObjectURL(blob)
    const d = new Date()
    a.download = `navpage-backup-${d.getFullYear()}${String(d.getMonth() + 1).padStart(2, '0')}${String(d.getDate()).padStart(2, '0')}.json`
    a.click()
    setTimeout(() => URL.revokeObjectURL(a.href), 1000)
  } catch (e) {
    ui.toast(errMsg(e), 'error')
  } finally {
    busy.value = false
  }
}

function openHealth() {
  ui.settingsOpen = false
  ui.healthOpen = true
}

async function importFile(e: Event) {
  const el = e.target as HTMLInputElement
  const file = el.files?.[0]
  el.value = ''
  if (!file) return
  if (file.size > 20 * 1024 * 1024) {
    ui.toast('文件不能超过 20MB', 'error')
    return
  }
  const mode = jsonMode.value
  if (mode === 'replace' && !(await ui.confirm('覆盖恢复会用备份文件替换当前所有分组、书签和设置，确定继续吗？', { danger: true, confirmText: '覆盖' }))) return
  busy.value = true
  try {
    const content = await file.text()
    const r = await api.importData('json', mode, content)
    await store.load(true)
    ui.toast(`导入完成：${r.groups} 个分组，${r.bookmarks} 个书签`, 'success')
    setTimeout(() => store.refreshIcons(), 15000)
  } catch (err) {
    ui.toast('导入失败：' + errMsg(err), 'error')
  } finally {
    busy.value = false
  }
}
</script>

<template>
  <div>
    <section class="card">
      <h3>书签体检</h3>
      <p class="field-hint">找出标题是“307 Temporary Redirect”、容器 ID、纯 IP 的书签，以及重复和离线的书签，就地修复。</p>
      <button type="button" class="btn" @click="openHealth"><Stethoscope :size="16" /> 开始体检</button>
    </section>

    <section class="card">
      <h3>备份</h3>
      <p class="field-hint">导出全部分组、书签和设置（不包含 API Key 等敏感配置和上传的图片文件）。</p>
      <button type="button" class="btn btn-primary" :disabled="busy" @click="exportJson">
        <Download :size="16" /> 导出 JSON
      </button>
      <p class="field-hint auto">
        服务端每天自动保存一份快照（保留 7 天），每次导入前也会自动保存一份（保留 5 份），位于数据目录的 <code>backups/</code>。
        需要恢复时，用“选择备份文件”导入其中的 JSON 即可。
      </p>
    </section>

    <section class="card">
      <h3>恢复</h3>
      <div class="field">
        <Segmented
          v-model="jsonMode"
          :options="[{ value: 'merge', label: '合并（同名分组追加书签）' }, { value: 'replace', label: '覆盖（替换全部数据）' }]"
          label="恢复方式"
        />
      </div>
      <input id="json-file" ref="jsonInput" type="file" accept=".json,application/json" class="sr-only" @change="importFile($event)" />
      <label for="json-file" class="btn" role="button" tabindex="0" @keydown.enter.prevent="jsonInput?.click()">
        <FileJson :size="16" /> 选择备份文件
      </label>
    </section>

    <section class="card">
      <h3>导入浏览器书签</h3>
      <p class="field-hint">
        在 Chrome / Edge / Firefox 的书签管理器中选择“导出书签”，得到 HTML 文件后在这里导入。可以先预览，勾选书签栏或其他文件夹中要导入的网站，图标会在后台自动获取。
      </p>
      <button type="button" class="btn" @click="ui.openImport()"><FileUp :size="16" /> 选择书签 HTML</button>
    </section>
    <p v-if="busy" class="row muted"><LoaderCircle class="spin" :size="16" /> 处理中…</p>
  </div>
</template>

<style scoped>
.card {
  padding: 14px;
  margin-bottom: 12px;
  border-radius: 12px;
  background: var(--input-bg);
}
h3 {
  margin: 0 0 6px;
  font-size: 14px;
}
.card .field-hint {
  margin: 0 0 10px;
}
.card .field-hint.auto {
  margin: 10px 0 0;
}
code {
  padding: 0 4px;
  border-radius: 4px;
  background: var(--hover-bg);
  font-size: 11.5px;
}
</style>
