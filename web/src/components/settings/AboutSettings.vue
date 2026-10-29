<script setup lang="ts">
import { ref } from 'vue'
import { ShieldCheck } from 'lucide-vue-next'
import { api } from '../../api'
import { useAppStore } from '../../stores/app'
import { errMsg, useUiStore } from '../../stores/ui'

const store = useAppStore()
const ui = useUiStore()
const revoking = ref(false)

async function revokeAll() {
  const ok = await ui.confirm('其他浏览器和设备上的登录都会立即失效，当前设备保持登录。确定继续吗？', {
    title: '退出其他所有设备', confirmText: '全部退出', danger: true,
  })
  if (!ok) return
  revoking.value = true
  try {
    await api.revokeAll()
    ui.toast('已退出其他所有设备', 'success')
  } catch (e) {
    ui.toast(errMsg(e), 'error')
  } finally {
    revoking.value = false
  }
}
const shortcuts = [
  ['/', '聚焦搜索框'],
  ['Ctrl / ⌘ + K', '快速跳转（书签、分组）'],
  ['Tab（搜索框为空）', '切换搜索引擎'],
  ['↑ ↓ Enter', '在搜索结果中选择并打开'],
  ['Esc', '关闭弹窗 / 清空搜索'],
  ['右键书签 / 分组', '更多操作'],
]
</script>

<template>
  <div>
    <p><b>NavPage</b> 轻量自托管导航页 · 版本 {{ store.version || 'dev' }}</p>
    <h3 class="settings-sec">快捷键</h3>
    <table>
      <tbody>
        <tr v-for="[k, v] in shortcuts" :key="k">
          <td><kbd>{{ k }}</kbd></td>
          <td>{{ v }}</td>
        </tr>
      </tbody>
    </table>
    <h3 class="settings-sec">安全</h3>
    <p class="hint">怀疑登录状态泄露（例如在公共电脑上忘记退出）时，可以让其他所有设备的登录立即失效。</p>
    <button type="button" class="btn btn-danger" :disabled="revoking" @click="revokeAll">
      <ShieldCheck :size="16" /> 退出其他所有设备
    </button>
    <h3 class="settings-sec">提示</h3>
    <ul class="tips">
      <li>首页按顺序展示所有分组，点击侧边栏分组会滚动到对应位置。</li>
      <li>点击顶栏“编辑”进入编辑模式，可拖拽排序书签和分组；把书签拖到其他分组（页面内或侧边栏）即可移动。</li>
      <li>私密分组/书签、内网地址、在线状态只对登录后的管理员可见。访客也看不到私密书签的标签。</li>
      <li>书签可以打多个标签。搜索框下方点选标签即可筛选，可与搜索一起用。</li>
      <li>局域网扫描在 Docker bridge 网络下需要手动填写网段，例如 192.168.1.0/24。</li>
    </ul>
  </div>
</template>

<style scoped>
table {
  width: 100%;
  border-collapse: collapse;
  font-size: 13px;
}
td {
  padding: 6px 4px;
  border-bottom: 1px solid var(--panel-border);
}
kbd {
  padding: 1px 6px;
  border-radius: 5px;
  border: 1px solid var(--panel-border);
  background: var(--input-bg);
  font-family: inherit;
  font-size: 12px;
}
.hint {
  margin: 0 0 10px;
  font-size: 13px;
  color: var(--panel-muted);
}
.tips {
  padding-left: 18px;
  font-size: 13px;
  line-height: 1.8;
  color: var(--panel-muted);
}
</style>
