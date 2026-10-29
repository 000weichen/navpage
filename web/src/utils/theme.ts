import type { Theme, ThemeMode } from '../types'

export interface Preset {
  id: string
  name: string
  /** 推荐背景说明，只作界面文案，不改背景设置 */
  note?: string
  theme: Partial<Theme>
}

// 预设只改主题相关字段，不影响背景。前两套是精修默认，其余为原有预设。
export const presets: Preset[] = [
  {
    id: 'ice',
    name: '清透冰蓝',
    note: '推荐必应每日壁纸或淡蓝渐变，模糊保持较低，毛玻璃会更透。',
    theme: {
      mode: 'auto', primary: '#0369a1', cardStyle: 'glass', cardOpacity: 0.76, radius: 16, iconSize: 44,
      cardLayout: 'row', showDesc: true, textColor: '',
      sidebarStyle: 'glass', sidebarOpacity: 0.78, sidebarLayout: 'floating', sidebarAlign: 'top',
    },
  },
  {
    id: 'ink',
    name: '夜深墨青',
    note: '推荐深色壁纸，或墨青到近黑的渐变；遮罩可略高，避免亮色背景冲淡卡片。',
    theme: {
      mode: 'dark', primary: '#0f766e', cardStyle: 'glass', cardOpacity: 0.72, radius: 18, iconSize: 44,
      cardLayout: 'row', showDesc: true, textColor: '',
      sidebarStyle: 'glass', sidebarOpacity: 0.62, sidebarLayout: 'floating', sidebarAlign: 'top',
    },
  },
  { id: 'apple', name: '苹果', theme: { mode: 'auto', primary: '#007aff', cardStyle: 'glass', cardOpacity: 0.72, radius: 18, iconSize: 44, cardLayout: 'row', showDesc: true, textColor: '' } },
  { id: 'glass', name: '毛玻璃', theme: { mode: 'auto', primary: '#3b82f6', cardStyle: 'glass', cardOpacity: 0.55, radius: 14, iconSize: 44, cardLayout: 'row', showDesc: true, textColor: '' } },
  { id: 'night', name: '暗夜', theme: { mode: 'dark', primary: '#8b5cf6', cardStyle: 'glass', cardOpacity: 0.45, radius: 16, iconSize: 44, cardLayout: 'row', showDesc: true, textColor: '' } },
  { id: 'minimal', name: '极简', theme: { mode: 'light', primary: '#0f172a', cardStyle: 'solid', cardOpacity: 0.92, radius: 10, iconSize: 40, cardLayout: 'row', showDesc: true, textColor: '' } },
  { id: 'icons', name: '图标墙', theme: { mode: 'auto', primary: '#f59e0b', cardStyle: 'transparent', cardOpacity: 0, radius: 18, iconSize: 60, cardLayout: 'tile', showDesc: false, textColor: '#ffffff' } },
  { id: 'forest', name: '森林', theme: { mode: 'auto', primary: '#10b981', cardStyle: 'glass', cardOpacity: 0.5, radius: 18, iconSize: 46, cardLayout: 'tile', showDesc: false, textColor: '' } },
  { id: 'sakura', name: '樱花', theme: { mode: 'light', primary: '#ec4899', cardStyle: 'glass', cardOpacity: 0.62, radius: 20, iconSize: 44, cardLayout: 'row', showDesc: true, textColor: '' } },
]

export function hexToRgb(hex: string): [number, number, number] | null {
  let h = hex.trim().replace(/^#/, '')
  if (h.length === 3 || h.length === 4) h = h.slice(0, 3).split('').map((c) => c + c).join('')
  if (h.length === 8) h = h.slice(0, 6)
  if (!/^[0-9a-f]{6}$/i.test(h)) return null
  const n = parseInt(h, 16)
  return [(n >> 16) & 255, (n >> 8) & 255, n & 255]
}

export function resolveDark(mode: ThemeMode, systemDark: boolean): boolean {
  return mode === 'dark' || (mode === 'auto' && systemDark)
}

function channelLinear(v: number): number {
  const c = v / 255
  return c <= 0.03928 ? c / 12.92 : ((c + 0.055) / 1.055) ** 2.4
}

function relLuminance(rgb: [number, number, number]): number {
  const [r, g, b] = rgb.map(channelLinear)
  return 0.2126 * r + 0.7152 * g + 0.0722 * b
}

/** 主色上的文字颜色：根据亮度选择黑或白，保证对比度。 */
export function onColor(hex: string): string {
  const rgb = hexToRgb(hex)
  if (!rgb) return '#ffffff'
  return relLuminance(rgb) > 0.45 ? '#111827' : '#ffffff'
}

/** WCAG 对比度。无法解析时返回 1。 */
export function contrastRatio(fg: string, bg: string): number {
  const a = hexToRgb(fg)
  const b = hexToRgb(bg)
  if (!a || !b) return 1
  const l1 = relLuminance(a)
  const l2 = relLuminance(b)
  const [hi, lo] = l1 > l2 ? [l1, l2] : [l2, l1]
  return (hi + 0.05) / (lo + 0.05)
}

/**
 * 深色侧栏上的图标色。冰蓝、墨青用指定的提亮色，其余预设按同样的明度抬高，
 * 避免深色主色贴在深色侧栏上看不清。
 */
const brightSidebarIcon: Record<string, string> = {
  '#0369a1': '#7dd3fc',
  '#0f766e': '#2dd4bf',
  '#007aff': '#64d2ff',
  '#3b82f6': '#93c5fd',
  '#8b5cf6': '#c4b5fd',
  '#0f172a': '#94a3b8',
  '#f59e0b': '#fbbf24',
  '#10b981': '#34d399',
  '#ec4899': '#f472b6',
}

function brightenPrimary(hex: string): string {
  const known = brightSidebarIcon[hex.trim().toLowerCase()]
  if (known) return known
  const rgb = hexToRgb(hex)
  if (!rgb) return hex
  let cur: [number, number, number] = rgb
  for (let i = 0; i < 6; i++) {
    if (relLuminance(cur) >= 0.36) break
    cur = cur.map((c) => Math.min(255, Math.round(c + (255 - c) * 0.35))) as [number, number, number]
  }
  return '#' + cur.map((c) => c.toString(16).padStart(2, '0')).join('')
}

/** 阴影阶梯：1 卡片静止，2 卡片悬停，3 浮层（侧栏、菜单、提示），4 模态。 */
function elevation(dark: boolean): Record<string, string> {
  if (dark) {
    return {
      '--elev-1': '0 1px 2px rgba(0, 0, 0, 0.28), 0 6px 18px rgba(0, 0, 0, 0.24)',
      '--elev-2': '0 2px 4px rgba(0, 0, 0, 0.28), 0 14px 32px rgba(0, 0, 0, 0.36)',
      '--elev-3': '0 10px 28px rgba(0, 0, 0, 0.38), 0 2px 8px rgba(0, 0, 0, 0.28)',
      '--elev-4': '0 24px 64px rgba(0, 0, 0, 0.5)',
    }
  }
  return {
    '--elev-1': '0 1px 2px rgba(0, 0, 0, 0.04), 0 6px 16px rgba(0, 0, 0, 0.07)',
    '--elev-2': '0 2px 4px rgba(0, 0, 0, 0.05), 0 14px 32px rgba(0, 0, 0, 0.12)',
    '--elev-3': '0 8px 28px rgba(0, 0, 0, 0.12), 0 2px 6px rgba(0, 0, 0, 0.06)',
    '--elev-4': '0 24px 64px rgba(0, 0, 0, 0.22)',
  }
}

/** 把主题配置转换为 CSS 变量。 */
export function themeVars(t: Theme, dark: boolean): Record<string, string> {
  const primary = hexToRgb(t.primary) ?? [59, 130, 246]
  const base = dark ? '14, 22, 24' : '255, 255, 255'
  const bgText = t.textColor || '#ffffff'
  const opacity = Math.min(1, Math.max(0, t.cardOpacity))
  const transparent = t.cardStyle === 'transparent'
  const elev = elevation(dark)
  // 毛玻璃很透时，文字需要轻阴影才压得住壁纸
  const faint = t.cardStyle === 'glass' && opacity < 0.5

  // 配色参考 Apple 系统色：label #1d1d1f，细描边 + 统一阴影阶梯
  let cardBg = `rgba(${base}, ${opacity})`
  let cardBorder = dark ? 'rgba(255, 255, 255, 0.10)' : 'rgba(255, 255, 255, 0.55)'
  let cardHover = `rgba(${base}, ${Math.min(1, opacity + 0.12)})`
  let shadow = elev['--elev-1']
  let shadowHover = elev['--elev-2']
  if (t.cardStyle === 'solid') {
    cardBorder = dark ? 'rgba(255, 255, 255, 0.06)' : 'rgba(0, 0, 0, 0.05)'
  }
  if (transparent) {
    cardBg = 'transparent'
    cardBorder = 'transparent'
    cardHover = 'rgba(255, 255, 255, 0.12)'
    shadow = 'none'
    shadowHover = 'none'
  }
  const fg = transparent ? bgText : dark ? '#f5f5f7' : '#1d1d1f'
  const mutedAlpha = faint ? 0.92 : 0.85
  const fgMuted = transparent
    ? 'color-mix(in srgb, ' + bgText + ' 78%, transparent)'
    : dark
      ? `rgba(235, 235, 245, ${mutedAlpha})`
      : `rgba(60, 60, 67, ${mutedAlpha})`

  const iconSize = t.iconSize
  const cols = gridColumns(t)
  const iconRadius = Math.max(8, Math.round(Math.min(t.radius * 0.75, iconSize * 0.28)))

  return {
    ...elev,
    '--primary': t.primary,
    '--primary-rgb': primary.join(', '),
    '--on-primary': onColor(t.primary),
    '--fg': fg,
    '--fg-muted': fgMuted,
    '--bg-text': bgText,
    '--card-bg': cardBg,
    '--card-hover': cardHover,
    '--card-border': cardBorder,
    '--card-blur': t.cardStyle === 'glass' ? '20px' : '0px',
    '--card-inset': transparent
      ? 'none'
      : dark
        ? 'inset 0 1px 0 rgba(255, 255, 255, 0.06)'
        : 'inset 0 1px 0 rgba(255, 255, 255, 0.5)',
    '--card-shadow': shadow,
    '--card-shadow-hover': shadowHover,
    '--card-text-shadow': transparent
      ? '0 1px 3px rgba(0, 0, 0, 0.55)'
      : faint
        ? '0 1px 2px rgba(0, 0, 0, 0.35)'
        : 'none',
    // 透明 / 实色卡片不加背景滤镜：否则 saturate 会把背后的壁纸“染”出色块
    // 两档磨砂：卡片 blur(20) saturate(1.25)；.glass 同模糊、饱和 1.4；顶栏按钮只有 blur(12)
    '--card-filter': t.cardStyle === 'glass' ? 'blur(20px) saturate(1.25)' : 'none',
    '--glass-filter': t.cardStyle === 'glass' ? 'blur(20px) saturate(1.4)' : 'none',
    '--chip-filter': 'blur(12px)',
    '--tag-fg': dark
      ? 'color-mix(in srgb, var(--primary) 30%, #fff)'
      : 'color-mix(in srgb, var(--primary) 70%, #000)',
    '--offline-badge-bg': dark ? 'rgba(255, 59, 48, 0.2)' : '#d70015',
    '--offline-badge-fg': dark ? '#ffb4ae' : '#ffffff',
    ...sidebarVars(t, dark, bgText),
    '--panel-bg': dark ? '#1c1c22' : '#ffffff',
    '--panel-fg': dark ? '#f4f4f5' : '#1e293b',
    '--panel-muted': dark ? '#c4c4ce' : '#475569',
    '--panel-border': dark ? 'rgba(255, 255, 255, 0.10)' : 'rgba(15, 23, 42, 0.10)',
    '--input-bg': dark ? 'rgba(255, 255, 255, 0.06)' : 'rgba(15, 23, 42, 0.04)',
    '--hover-bg': dark ? 'rgba(255, 255, 255, 0.08)' : 'rgba(15, 23, 42, 0.06)',
    '--badge-bg': dark ? 'rgba(0, 0, 0, 0.5)' : 'rgba(255, 255, 255, 0.82)',
    '--badge-fg': dark ? '#f5f5f7' : '#1d1d1f',
    '--status-online': '#34c759',
    '--status-offline': '#ff3b30',
    '--offline-opacity': '0.55',
    '--radius': `${t.radius}px`,
    '--radius-sm': `${Math.max(6, Math.round(t.radius * 0.6))}px`,
    '--radius-lg': `${Math.min(28, Math.max(12, t.radius + 2))}px`,
    '--icon-size': `${iconSize}px`,
    '--icon-radius': `${iconRadius}px`,
    '--grid-cols': cols,
  }
}

/** 低于这个不透明度时，侧边栏的文字改用「背景上的文字颜色」，否则深色壁纸上会看不清。 */
export const SIDEBAR_SEE_THROUGH = 0.35

/** 侧边栏为透明，或不透明度低到文字需要直接压在壁纸上显示。 */
export function sidebarSeeThrough(t: Theme): boolean {
  return t.sidebarStyle === 'transparent' || t.sidebarOpacity < SIDEBAR_SEE_THROUGH
}

/**
 * 侧边栏的 CSS 变量。毛玻璃 / 实色默认参考 macOS Finder 的 vibrancy 材质；
 * 透明（或很低的不透明度）时文字跟随背景文字颜色并加阴影，悬停 / 选中改用半透明白色。
 */
function sidebarVars(t: Theme, dark: boolean, bgText: string): Record<string, string> {
  const opacity = Math.min(1, Math.max(0, t.sidebarOpacity))
  const base = dark ? '30, 30, 32' : '246, 246, 248'
  const style = t.sidebarStyle
  const shadow = 'var(--elev-3)'

  if (sidebarSeeThrough(t)) {
    const mix = (p: number) => `color-mix(in srgb, ${bgText} ${p}%, transparent)`
    return {
      '--sidebar-bg': style === 'transparent' ? 'transparent' : `rgba(${base}, ${opacity})`,
      '--sidebar-filter': style === 'glass' ? 'blur(40px) saturate(1.8)' : 'none',
      '--sidebar-border': style === 'transparent' ? 'transparent' : 'rgba(255, 255, 255, 0.16)',
      '--sidebar-shadow': style === 'transparent' ? 'none' : shadow,
      '--sidebar-hover': 'rgba(255, 255, 255, 0.10)',
      '--sidebar-active-bg': 'rgba(255, 255, 255, 0.18)',
      '--sidebar-fg': bgText,
      '--sidebar-muted': mix(80),
      '--sidebar-tertiary': mix(60),
      '--sidebar-icon': dark ? brightenPrimary(t.primary) : t.primary,
      '--sidebar-text-shadow': '0 1px 3px rgba(0, 0, 0, 0.5)',
    }
  }
  return {
    '--sidebar-bg': `rgba(${base}, ${opacity})`,
    '--sidebar-filter': style === 'glass' ? 'blur(40px) saturate(1.8)' : 'none',
    '--sidebar-border':
      style === 'solid'
        ? dark ? 'rgba(255, 255, 255, 0.06)' : 'rgba(0, 0, 0, 0.05)'
        : dark ? 'rgba(255, 255, 255, 0.10)' : 'rgba(0, 0, 0, 0.06)',
    '--sidebar-shadow': shadow,
    '--sidebar-hover': dark ? 'rgba(255, 255, 255, 0.06)' : 'rgba(0, 0, 0, 0.04)',
    '--sidebar-active-bg': dark ? 'rgba(255, 255, 255, 0.12)' : 'rgba(0, 0, 0, 0.08)',
    '--sidebar-fg': dark ? '#f5f5f7' : '#1d1d1f',
    '--sidebar-muted': dark ? 'rgba(235, 235, 245, 0.72)' : 'rgba(60, 60, 67, 0.72)',
    '--sidebar-tertiary': dark ? 'rgba(235, 235, 245, 0.5)' : 'rgba(60, 60, 67, 0.6)',
    '--sidebar-icon': dark ? brightenPrimary(t.primary) : t.primary,
    '--sidebar-text-shadow': 'none',
  }
}

/**
 * 书签网格的列定义，随容器宽度自适应：屏幕放不下设定的列数时自动减少列数，卡片不会被压扁。
 * 间距读取 CSS 变量 --grid-gap（窄屏更小），与网格的 gap 保持一致。
 */
export function gridColumns(t: Theme): string {
  const tile = t.cardLayout === 'tile'
  // floor：卡片能完整显示图标和标题的最小宽度；ideal：自动列数时宽屏下的卡片宽度
  const floor = tile ? Math.max(t.iconSize + 20, 72) : t.iconSize + 110
  const ideal = tile ? t.iconSize + 56 : t.iconSize + 180
  // 平分成 n 列时每列的宽度；减 0.1px 避免小数取整后放不下第 n 列
  const share = (n: number) => `calc((100% - ${n - 1} * var(--grid-gap)) / ${n} - 0.1px)`
  if (t.columns > 0) {
    // 固定列数：宽屏正好 N 列；放不下时每列不小于 floor，自动换行
    return `repeat(auto-fill, minmax(max(${floor}px, ${share(t.columns)}), 1fr))`
  }
  // 自动列数：宽屏按 ideal 排列；窄屏尽量保证横向卡片 2 列、方块卡片 4 列
  return `repeat(auto-fill, minmax(min(${ideal}px, max(${floor}px, ${share(tile ? 4 : 2)})), 1fr))`
}

/** 字母头像背景色：根据文字哈希得到稳定的色相。 */
export function letterColor(text: string): string {
  let h = 0
  for (const ch of text) h = (h * 31 + ch.codePointAt(0)!) % 360
  return `hsl(${h}, 62%, 52%)`
}
