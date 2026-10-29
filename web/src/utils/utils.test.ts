import { describe, expect, it } from 'vitest'
import { fuzzyScore, searchBookmarks } from './fuzzy'
import { isPrivateHost, pickUrl, resolveUseInternal } from './network'
import { contrastRatio, hexToRgb, onColor, presets, resolveDark, themeVars } from './theme'
import { countPorts, looksLikeUrl, normalizeUrl, validateBookmark } from './validate'
import { matchShortcut } from './shortcuts'
import { defaultSettings, emptyBookmark } from './defaults'
import type { Group } from '../types'

describe('fuzzy', () => {
  it('子串匹配优先于子序列，靠前优先', () => {
    expect(fuzzyScore('git', 'GitHub')).toBeGreaterThan(fuzzyScore('git', 'My Gitea'))
    expect(fuzzyScore('gh', 'GitHub')).toBeGreaterThan(0)
    expect(fuzzyScore('git', 'GitHub')).toBeGreaterThan(fuzzyScore('gh', 'GitHub'))
    expect(fuzzyScore('xyz', 'GitHub')).toBe(-1)
    expect(fuzzyScore('', 'x')).toBe(0)
  })

  it('跨分组搜索书签并排序', () => {
    const mk = (id: string, title: string, url: string, description = '') => ({
      ...emptyBookmark(), id, title, url, description,
    })
    const groups: Group[] = [
      { id: 'g1', name: 'A', icon: '', private: false, bookmarks: [mk('1', 'Gitea', 'http://10.0.0.2'), mk('2', '知乎', 'https://zhihu.com')] },
      { id: 'g2', name: 'B', icon: '', private: false, bookmarks: [mk('3', 'GitHub', 'https://github.com'), mk('4', '文档', 'https://docs.example.com', 'git 教程')] },
    ]
    const hits = searchBookmarks(groups, 'git')
    expect(hits.map((h) => h.bookmark.id).slice(0, 2).sort()).toEqual(['1', '3'])
    expect(hits.some((h) => h.bookmark.id === '4')).toBe(true)
    expect(hits.find((h) => h.bookmark.id === '3')?.group.id).toBe('g2')
    expect(searchBookmarks(groups, 'zhihu')[0].bookmark.id).toBe('2')
    expect(searchBookmarks(groups, '   ')).toEqual([])
  })
})

describe('network', () => {
  it('识别内网主机', () => {
    for (const h of ['192.168.1.2', '10.1.2.3', '172.20.0.1', '127.0.0.1', 'localhost', 'nas', 'nas.local', 'router.lan', '100.100.1.1', '[::1]', 'fd12:3456::1']) {
      expect(isPrivateHost(h), h).toBe(true)
    }
    for (const h of ['example.com', '8.8.8.8', '172.32.0.1', '1.1.1.1', 'nav.example.com']) {
      expect(isPrivateHost(h), h).toBe(false)
    }
    expect(isPrivateHost('nav.example.com', ['nav.example.com'])).toBe(true)
    expect(isPrivateHost('a.lan.example.com', ['*.lan.example.com'])).toBe(true)
  })

  it('按模式选择地址', () => {
    const b = { url: 'https://nas.example.com', internalUrl: 'http://192.168.1.2:5000' }
    expect(resolveUseInternal('auto', '192.168.1.5')).toBe(true)
    expect(resolveUseInternal('auto', 'nav.example.com')).toBe(false)
    expect(resolveUseInternal('internal', 'nav.example.com')).toBe(true)
    expect(resolveUseInternal('external', '192.168.1.5')).toBe(false)
    expect(pickUrl(b, true)).toBe(b.internalUrl)
    expect(pickUrl(b, false)).toBe(b.url)
    expect(pickUrl({ url: '', internalUrl: 'http://x' }, false)).toBe('http://x')
    expect(pickUrl({ url: 'https://y', internalUrl: '' }, true)).toBe('https://y')
  })
})

describe('theme', () => {
  it('颜色转换', () => {
    expect(hexToRgb('#fff')).toEqual([255, 255, 255])
    expect(hexToRgb('#3b82f6')).toEqual([59, 130, 246])
    expect(hexToRgb('nope')).toBeNull()
    expect(onColor('#ffffff')).toBe('#111827')
    expect(onColor('#0f172a')).toBe('#ffffff')
    expect(resolveDark('auto', true)).toBe(true)
    expect(resolveDark('light', true)).toBe(false)
    expect(contrastRatio('#1e293b', '#ffffff')).toBeGreaterThan(7)
    expect(contrastRatio('#f4f4f5', '#1c1c22')).toBeGreaterThan(7)
    expect(contrastRatio('#475569', '#ffffff')).toBeGreaterThan(4.5)
    expect(contrastRatio('#c4c4ce', '#1c1c22')).toBeGreaterThan(4.5)
  })

  it('保留原有预设，并提供两套精修默认', () => {
    const ids = presets.map((p) => p.id)
    for (const id of ['apple', 'glass', 'night', 'minimal', 'icons', 'forest', 'sakura']) {
      expect(ids).toContain(id)
    }
    expect(ids.slice(0, 2)).toEqual(['ice', 'ink'])
    expect(presets.find((p) => p.id === 'ice')?.note).toMatch(/壁纸/)
    expect(presets.find((p) => p.id === 'ink')?.note).toMatch(/深色/)
    expect(defaultSettings().theme.preset).toBe('ice')
    expect(defaultSettings().theme.primary).toBe('#0369a1')
    expect(defaultSettings().theme.cardOpacity).toBe(0.76)
    expect(presets.find((p) => p.id === 'ink')?.theme.cardOpacity).toBe(0.72)
    expect(defaultSettings().theme.sidebarOpacity).toBe(0.78)
    for (const id of ['ice', 'ink']) {
      const theme = presets.find((p) => p.id === id)!.theme
      expect(contrastRatio(onColor(theme.primary!), theme.primary!)).toBeGreaterThan(4.5)
    }
  })

  it('主题映射为 CSS 变量', () => {
    const t = defaultSettings().theme
    const v = themeVars({ ...t, radius: 20, iconSize: 50, columns: 0, cardLayout: 'row' }, false)
    expect(v['--radius']).toBe('20px')
    expect(v['--icon-size']).toBe('50px')
    expect(v['--grid-cols']).toContain('auto-fill')
    expect(v['--card-bg']).toBe(`rgba(255, 255, 255, ${t.cardOpacity})`)
    expect(v['--card-blur']).toBe('20px')
    expect(v['--card-border']).toBe('rgba(255, 255, 255, 0.55)')
    expect(v['--card-inset']).toContain('rgba(255, 255, 255, 0.5)')
    expect(v['--fg-muted']).toContain('0.85')
    expect(v['--tag-fg']).toBe('color-mix(in srgb, var(--primary) 70%, #000)')
    expect(v['--offline-badge-bg']).toBe('#d70015')
    expect(v['--panel-bg']).toBe('#ffffff')

    const cols = themeVars({ ...t, columns: 4 }, true)
    // 固定列数也会在窄屏自动换行，每列不小于卡片最小宽度
    expect(cols['--grid-cols']).toBe(
      `repeat(auto-fill, minmax(max(${t.iconSize + 110}px, calc((100% - 3 * var(--grid-gap)) / 4 - 0.1px)), 1fr))`,
    )
    expect(themeVars({ ...t, columns: 0, cardLayout: 'tile', iconSize: 60 }, false)['--grid-cols']).toContain('/ 4 - 0.1px')
    expect(cols['--card-bg']).toContain('14, 22, 24')
    expect(cols['--card-inset']).toContain('0.06')
    expect(cols['--tag-fg']).toBe('color-mix(in srgb, var(--primary) 30%, #fff)')
    expect(cols['--panel-bg']).toBe('#1c1c22')
    expect(cols['--offline-badge-fg']).toBe('#ffb4ae')

    const tr = themeVars({ ...t, cardStyle: 'transparent', textColor: '#ffcc00' }, false)
    expect(tr['--card-bg']).toBe('transparent')
    expect(tr['--fg']).toBe('#ffcc00')
    expect(themeVars({ ...t, cardStyle: 'solid' }, false)['--card-blur']).toBe('0px')
    // 透明卡片不加背景滤镜，否则壁纸会被“染色”
    expect(tr['--card-filter']).toBe('none')
    expect(tr['--glass-filter']).toBe('none')
    expect(v['--card-filter']).toBe('blur(20px) saturate(1.25)')
    expect(v['--glass-filter']).toBe('blur(20px) saturate(1.4)')
    expect(v['--chip-filter']).toBe('blur(12px)')
    expect(v['--icon-radius']).toBe('14px')
    expect(v['--radius-lg']).toBe('22px')
  })

  it('侧边栏样式', () => {
    const t = defaultSettings().theme
    // 默认：毛玻璃，深色文字
    const glass = themeVars(t, false)
    expect(glass['--sidebar-bg']).toBe('rgba(246, 246, 248, 0.78)')
    expect(glass['--card-shadow']).toBe(glass['--elev-1'])
    expect(glass['--elev-4']).toBeTruthy()
    expect(themeVars(t, true)['--elev-1']).not.toBe(glass['--elev-1'])
    expect(glass['--sidebar-shadow']).toBe('var(--elev-3)')
    expect(glass['--icon-radius']).toBe('12px')
    expect(glass['--radius-lg']).toBe('18px')
    expect(glass['--sidebar-filter']).toContain('blur(40px)')
    expect(glass['--sidebar-fg']).toBe('#1d1d1f')
    expect(glass['--sidebar-tertiary']).toBe('rgba(60, 60, 67, 0.6)')
    expect(glass['--sidebar-icon']).toBe('#0369a1')
    const darkIce = themeVars(t, true)
    expect(darkIce['--sidebar-tertiary']).toBe('rgba(235, 235, 245, 0.5)')
    expect(darkIce['--sidebar-icon']).toBe('#7dd3fc')
    const ink = presets.find((p) => p.id === 'ink')!.theme
    expect(themeVars({ ...t, ...ink, preset: 'ink' }, true)['--sidebar-icon']).toBe('#2dd4bf')
    expect(themeVars({ ...t, preset: 'apple', primary: '#007aff' }, true)['--sidebar-icon']).toBe('#64d2ff')

    // 透明：无背景、无滤镜、无阴影，文字跟随背景文字颜色
    const tr = themeVars({ ...t, sidebarStyle: 'transparent', textColor: '#ffcc00' }, false)
    expect(tr['--sidebar-bg']).toBe('transparent')
    expect(tr['--sidebar-filter']).toBe('none')
    expect(tr['--sidebar-shadow']).toBe('none')
    expect(tr['--sidebar-fg']).toBe('#ffcc00')
    expect(tr['--sidebar-text-shadow']).not.toBe('none')

    // 毛玻璃但不透明度很低：保留磨砂，文字改为背景文字颜色
    const thin = themeVars({ ...t, sidebarOpacity: 0.1 }, false)
    expect(thin['--sidebar-bg']).toBe('rgba(246, 246, 248, 0.1)')
    expect(thin['--sidebar-filter']).toContain('blur')
    expect(thin['--sidebar-fg']).toBe('#ffffff')

    // 实色：不加磨砂
    expect(themeVars({ ...t, sidebarStyle: 'solid', sidebarOpacity: 1 }, true)['--sidebar-filter']).toBe('none')
  })
})

describe('validate', () => {
  it('补全并校验地址', () => {
    expect(normalizeUrl('github.com')).toBe('https://github.com')
    expect(normalizeUrl('192.168.1.2:8096')).toBe('http://192.168.1.2:8096')
    expect(normalizeUrl('nas:5000')).toBe('http://nas:5000')
    expect(normalizeUrl('')).toBe('')
    expect(normalizeUrl('javascript:alert(1)')).toBeNull()
    expect(normalizeUrl('ftp://x.com')).toBeNull()
  })

  it('书签表单校验', () => {
    const b = emptyBookmark()
    expect(validateBookmark(b).url).toBeTruthy()
    expect(Object.keys(validateBookmark({ ...b, internalUrl: '10.0.0.1' }))).toHaveLength(0)
    expect(validateBookmark({ ...b, url: 'javascript:alert(1)' }).url).toBeTruthy()
    expect(validateBookmark({ ...b, url: 'a.com', title: 'x'.repeat(61) }).title).toBeTruthy()
    expect(validateBookmark({ ...b, url: 'a.com', icon: { type: 'url', value: 'bad url' } }).icon).toBeTruthy()
    expect(validateBookmark({ ...b, url: 'a.com', icon: { type: 'upload', value: '' } }).icon).toBeTruthy()
  })

  it('端口描述计数', () => {
    expect(countPorts('80, 443，8000-8003 80;9000')).toEqual({ count: 7 })
    expect(countPorts('1-65535').count).toBe(65535)
    expect(countPorts('').count).toBe(0)
    for (const bad of ['0', '65536', 'abc', '100-50', '80-', '-80', '1-2-3']) {
      expect(countPorts(bad).error).toBeTruthy()
    }
  })

  it('识别网址输入', () => {
    expect(looksLikeUrl('github.com')).toBe(true)
    expect(looksLikeUrl('https://a.b/c?d')).toBe(true)
    expect(looksLikeUrl('192.168.1.1:8080')).toBe(true)
    expect(looksLikeUrl('vue 教程')).toBe(false)
    expect(looksLikeUrl('hello')).toBe(false)
  })
})

describe('shortcuts', () => {
  const ev = (key: string, mods: Partial<KeyboardEvent> = {}, target: EventTarget | null = document.body) =>
    ({ key, ctrlKey: false, metaKey: false, altKey: false, shiftKey: false, target, ...mods }) as KeyboardEvent

  it('解析快捷键', () => {
    expect(matchShortcut(ev('/'))).toBe('search')
    expect(matchShortcut(ev('k', { ctrlKey: true }))).toBe('palette')
    expect(matchShortcut(ev('K', { metaKey: true }))).toBe('palette')
    expect(matchShortcut(ev('k'))).toBeNull()
    const input = document.createElement('input')
    expect(matchShortcut(ev('/', {}, input))).toBeNull()
    // 输入框中 Ctrl+K 仍然可用
    expect(matchShortcut(ev('k', { ctrlKey: true }, input))).toBe('palette')
  })
})
