import { ref } from 'vue'

// 拼音匹配：输入 blbl 或 bilibili 能搜到“哔哩哔哩”。
// 拼音库约 300KB，只在第一次聚焦搜索框或打开快速跳转时按需加载，不影响首屏。
type PinyinFn = typeof import('pinyin-pro').pinyin

let fn: PinyinFn | null = null
let loading: Promise<void> | null = null
/** 拼音库加载完成后变为 true，搜索结果的计算属性依赖它以便加载后自动刷新。 */
export const pinyinReady = ref(false)

export function loadPinyin(): Promise<void> {
  if (!loading) {
    loading = import('pinyin-pro')
      .then((m) => {
        fn = m.pinyin
        pinyinReady.value = true
      })
      .catch(() => {
        loading = null // 加载失败（离线等）时允许下次重试
      })
  }
  return loading
}

/** 测试用：直接注入拼音函数。 */
export function setPinyinForTest(f: PinyinFn | null) {
  fn = f
  cache.clear()
  pinyinReady.value = !!f
}

const cache = new Map<string, string[]>()
const hasCJK = /[㐀-鿿]/

/** 返回文本的 [全拼, 首字母]（小写、去空格）；不含汉字或拼音库未加载时返回空数组。 */
export function pinyinVariants(text: string): string[] {
  if (!fn || !hasCJK.test(text)) return []
  let v = cache.get(text)
  if (!v) {
    const opts = { toneType: 'none', type: 'array', nonZh: 'consecutive' } as const
    const full = fn(text, opts).join('')
    const first = fn(text, { ...opts, pattern: 'first' }).join('')
    v = [full, first].map((s) => s.replace(/\s+/g, '').toLowerCase())
    if (cache.size > 2000) cache.clear()
    cache.set(text, v)
  }
  return v
}
