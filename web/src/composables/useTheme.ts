import { onBeforeUnmount, ref, watchEffect } from 'vue'
import { useAppStore } from '../stores/app'
import { resolveDark, themeVars } from '../utils/theme'

/** 把主题设置实时应用到根元素的 CSS 变量上，并跟随系统深浅色变化。 */
export function useTheme() {
  const store = useAppStore()
  const mq = typeof matchMedia === 'function' ? matchMedia('(prefers-color-scheme: dark)') : null
  const systemDark = ref(mq?.matches ?? false)
  const onChange = (e: MediaQueryListEvent) => (systemDark.value = e.matches)
  mq?.addEventListener('change', onChange)
  onBeforeUnmount(() => mq?.removeEventListener('change', onChange))

  watchEffect(() => {
    const t = store.settings.theme
    const dark = resolveDark(t.mode, systemDark.value)
    const root = document.documentElement
    for (const [k, v] of Object.entries(themeVars(t, dark))) root.style.setProperty(k, v)
    root.dataset.theme = dark ? 'dark' : 'light'
    root.dataset.card = t.cardStyle
    root.style.colorScheme = dark ? 'dark' : 'light'
  })
}
