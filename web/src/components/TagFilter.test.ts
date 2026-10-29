import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'
import { createPinia, setActivePinia } from 'pinia'
import { mount, type VueWrapper } from '@vue/test-utils'
import { nextTick } from 'vue'
import type { Bookmark, Group } from '../types'
import { emptyBookmark } from '../utils/defaults'

vi.mock('../api', () => ({
  api: {},
  ApiError: class extends Error {},
}))

import { useAppStore } from '../stores/app'
import TagFilter from './TagFilter.vue'

function bookmark(id: string, tag: string): Bookmark {
  return { ...emptyBookmark(), id, title: tag, url: `https://example.com/${id}`, tags: [tag] }
}

/** 前 8 个用量更高，天气落在 +N 里。 */
function groups(): Group[] {
  const ranked: [string, number][] = [
    ['工具', 8],
    ['容器', 7],
    ['设计', 6],
    ['社区', 5],
    ['视频', 4],
    ['搜索', 3],
    ['文档', 3],
    ['语言', 2],
    ['天气', 1],
    ['音乐', 1],
    ['新闻', 1],
  ]
  const bookmarks: Bookmark[] = []
  for (const [tag, count] of ranked) {
    for (let i = 0; i < count; i++) bookmarks.push(bookmark(`${tag}-${i}`, tag))
  }
  return [{ id: 'g', name: '常用', icon: '⭐', private: false, bookmarks }]
}

function button(wrapper: VueWrapper, text: string) {
  const found = wrapper.findAll('button').find((item) => item.text().replace(/\s+/g, '').includes(text))
  if (!found) throw new Error(`找不到按钮 ${text}`)
  return found
}

describe('TagFilter 横滑回到起点', () => {
  const originalScrollTo = HTMLElement.prototype.scrollTo
  let scrollTo: ReturnType<typeof vi.fn>
  let reduceMotion = false

  beforeEach(() => {
    localStorage.clear()
    reduceMotion = false
    scrollTo = vi.fn()
    HTMLElement.prototype.scrollTo = scrollTo as typeof HTMLElement.prototype.scrollTo
    window.matchMedia = vi.fn().mockImplementation((query: string) => ({
      matches: reduceMotion && query.includes('prefers-reduced-motion'),
      media: query,
      addEventListener: () => {},
      removeEventListener: () => {},
    })) as typeof window.matchMedia
    setActivePinia(createPinia())
  })

  afterEach(() => {
    HTMLElement.prototype.scrollTo = originalScrollTo
    localStorage.clear()
    document.body.innerHTML = ''
  })

  async function mountBar() {
    const store = useAppStore()
    store.groups = groups()
    const wrapper = mount(TagFilter, { attachTo: document.body })
    await nextTick()
    return { store, wrapper }
  }

  it('选择、取消、展开、收起和清除后都滚回起点', async () => {
    const { wrapper } = await mountBar()
    expect(scrollTo).not.toHaveBeenCalled()

    await button(wrapper, '+3').trigger('click')
    await nextTick()
    expect(scrollTo).toHaveBeenLastCalledWith({ left: 0, behavior: 'smooth' })

    scrollTo.mockClear()
    await button(wrapper, '天气').trigger('click')
    await nextTick()
    expect(scrollTo).toHaveBeenLastCalledWith({ left: 0, behavior: 'smooth' })
    expect(button(wrapper, '天气').classes()).toContain('on')

    scrollTo.mockClear()
    await button(wrapper, '收起').trigger('click')
    await nextTick()
    expect(scrollTo).toHaveBeenLastCalledWith({ left: 0, behavior: 'smooth' })
    expect(wrapper.text()).toContain('清除')

    scrollTo.mockClear()
    await button(wrapper, '天气').trigger('click')
    await nextTick()
    expect(scrollTo).toHaveBeenLastCalledWith({ left: 0, behavior: 'smooth' })
    expect(wrapper.find('button.clear').exists()).toBe(false)

    scrollTo.mockClear()
    await button(wrapper, '+3').trigger('click')
    await nextTick()
    await button(wrapper, '天气').trigger('click')
    await nextTick()
    scrollTo.mockClear()
    await button(wrapper, '清除').trigger('click')
    await nextTick()
    expect(scrollTo).toHaveBeenLastCalledWith({ left: 0, behavior: 'smooth' })
    expect(wrapper.find('button.clear').exists()).toBe(false)

    wrapper.unmount()
  })

  it('刷新恢复已选标签时滚回起点', async () => {
    localStorage.setItem('np.tagFilter', JSON.stringify(['天气']))
    const { store, wrapper } = await mountBar()
    expect(store.tagFilter).toEqual(['天气'])
    expect(scrollTo).toHaveBeenCalledWith({ left: 0, behavior: 'smooth' })
    expect(wrapper.get('button.clear').text()).toContain('清除')
    wrapper.unmount()
  })

  it('系统要求减少动效时立即滚回，不用平滑滚动', async () => {
    reduceMotion = true
    const { wrapper } = await mountBar()
    await button(wrapper, '工具').trigger('click')
    await nextTick()
    expect(scrollTo).toHaveBeenCalledWith({ left: 0, behavior: 'auto' })
    wrapper.unmount()
  })
})
