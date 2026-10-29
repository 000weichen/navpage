import type { BookmarkInput } from '../types'
import { validateTags } from './tags'

/** 补全协议并校验地址（与后端 NormalizeURL 规则一致）。返回 null 表示非法，空字符串表示未填写。 */
export function normalizeUrl(input: string): string | null {
  let s = input.trim()
  if (!s) return ''
  if (!s.includes('://')) {
    const host = s.split(/[/?#]/)[0].replace(/:\d+$/, '').replace(/^\[|\]$/g, '')
    const isIp = /^\d{1,3}(\.\d{1,3}){3}$/.test(host) || host.includes(':')
    s = (isIp || host === 'localhost' || !host.includes('.') ? 'http://' : 'https://') + s
  }
  try {
    const u = new URL(s)
    if (u.protocol !== 'http:' && u.protocol !== 'https:') return null
    if (!u.hostname) return null
    return s
  } catch {
    return null
  }
}

export type FormErrors = Partial<Record<'title' | 'url' | 'internalUrl' | 'description' | 'icon' | 'tags', string>>

/** 书签表单校验。 */
export function validateBookmark(b: BookmarkInput): FormErrors {
  const e: FormErrors = {}
  const url = normalizeUrl(b.url)
  const internal = normalizeUrl(b.internalUrl)
  if (url === null) e.url = '外网地址格式不正确（仅支持 http/https）'
  if (internal === null) e.internalUrl = '内网地址格式不正确（仅支持 http/https）'
  if (url === '' && internal === '') e.url = '外网地址和内网地址至少填写一个'
  if ([...b.title.trim()].length > 60) e.title = '标题不能超过 60 个字符'
  if ([...b.description.trim()].length > 200) e.description = '描述不能超过 200 个字符'
  if (b.icon.type === 'url' && !normalizeUrl(b.icon.value)) e.icon = '请填写有效的图标地址'
  if (b.icon.type === 'upload' && !b.icon.value) e.icon = '请上传图标'
  if (b.icon.type === 'letter' && [...b.icon.value].length > 4) e.icon = '文字图标最多 4 个字符'
  const tagError = validateTags(b.tags)
  if (tagError) e.tags = tagError
  return e
}

export function hasErrors(e: FormErrors): boolean {
  return Object.keys(e).length > 0
}

/**
 * 统计端口描述中的端口数（与后端 scan.ParsePorts 规则一致），用于在界面上即时提示。
 * 支持 "80, 443, 8000-8100"；空字符串返回 0（后端使用默认端口）。
 */
export function countPorts(spec: string): { count: number; error?: string } {
  const fields = spec.split(/[\s,，;]+/).filter(Boolean)
  const seen = new Set<number>()
  const valid = (n: number) => Number.isInteger(n) && n >= 1 && n <= 65535
  for (const f of fields) {
    const m = /^(\d+)(?:-(\d+))?$/.exec(f)
    const a = m ? Number(m[1]) : NaN
    const b = m?.[2] !== undefined ? Number(m[2]) : a
    if (!valid(a) || !valid(b)) return { count: 0, error: `端口格式错误：${f}` }
    if (a > b) return { count: 0, error: `端口范围起点大于终点：${f}` }
    for (let p = a; p <= b; p++) seen.add(p)
  }
  return { count: seen.size }
}

/** 判断搜索框输入是否像一个网址。 */
export function looksLikeUrl(s: string): boolean {
  const t = s.trim()
  if (!t || /\s/.test(t)) return false
  if (/^https?:\/\//i.test(t)) return true
  return /^(localhost|[\w-]+(\.[\w-]+)+|\d{1,3}(\.\d{1,3}){3})(:\d+)?(\/\S*)?$/i.test(t)
}
