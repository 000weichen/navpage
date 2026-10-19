<script setup lang="ts">
import { ref, watch } from 'vue'
import { useAppStore } from '../stores/app'
import { errMsg, useUiStore } from '../stores/ui'
import Modal from './ui/Modal.vue'

const store = useAppStore()
const ui = useUiStore()
const password = ref('')
const error = ref('')
const busy = ref(false)

watch(
  () => ui.loginOpen,
  (v) => {
    if (v) {
      password.value = ''
      error.value = ''
    }
  },
)

async function submit() {
  if (!password.value || busy.value) return
  busy.value = true
  error.value = ''
  try {
    await store.login(password.value)
    ui.loginOpen = false
    ui.toast('登录成功', 'success')
  } catch (e) {
    error.value = errMsg(e)
  } finally {
    busy.value = false
  }
}
</script>

<template>
  <Modal v-model:open="ui.loginOpen" title="管理员登录" width="380px">
    <form @submit.prevent="submit">
      <div class="field">
        <label for="login-password">密码</label>
        <input
          id="login-password"
          v-model="password"
          class="input"
          type="password"
          autocomplete="current-password"
          :aria-invalid="!!error"
          aria-describedby="login-error"
          autofocus
        />
        <div id="login-error" class="field-error" role="alert">{{ error }}</div>
      </div>
      <p class="field-hint">密码由部署时的环境变量 ADMIN_PASSWORD 设置。登录状态保持 30 天。</p>
      <button type="submit" class="btn btn-primary submit" :disabled="!password || busy">
        {{ busy ? '登录中…' : '登录' }}
      </button>
    </form>
  </Modal>
</template>

<style scoped>
.submit {
  width: 100%;
  margin-top: 8px;
}
</style>
