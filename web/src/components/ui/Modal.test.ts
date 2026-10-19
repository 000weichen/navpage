import { afterEach, describe, expect, it } from 'vitest'
import { mount } from '@vue/test-utils'
import { defineComponent, h, nextTick, ref } from 'vue'
import Modal from './Modal.vue'

const zOf = (title: string) => {
  const overlay = [...document.querySelectorAll<HTMLElement>('.overlay')].find((el) => el.textContent?.includes(title))
  return overlay ? Number(overlay.style.zIndex) : NaN
}

describe('Modal 层级', () => {
  afterEach(() => {
    document.body.innerHTML = ''
  })

  it('后打开的弹窗在上层，与挂载顺序无关', async () => {
    const editorOpen = ref(false)
    const confirmOpen = ref(false)
    // 确认框先挂载、编辑器后挂载（与实际页面中异步加载编辑器的顺序一致）
    const App = defineComponent(() => () => [
      h(Modal, { open: confirmOpen.value, title: '确认' }),
      h(Modal, { open: editorOpen.value, title: '编辑分组' }),
    ])
    const w = mount(App, { attachTo: document.body })

    editorOpen.value = true
    await nextTick()
    confirmOpen.value = true
    await nextTick()
    expect(zOf('确认')).toBeGreaterThan(zOf('编辑分组'))

    // 关闭后计数回收：再次打开仍然叠在编辑器之上
    confirmOpen.value = false
    await nextTick()
    confirmOpen.value = true
    await nextTick()
    expect(zOf('确认')).toBeGreaterThan(zOf('编辑分组'))

    w.unmount()
  })
})
