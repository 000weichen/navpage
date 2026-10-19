import { onBeforeUnmount, onMounted, watch, type Ref } from 'vue'
import Sortable from 'sortablejs'

export interface SortableHandlers {
  /** 同一列表内从 oldIndex 移到 newIndex（只计算可拖拽元素） */
  onReorder?: (oldIndex: number, newIndex: number) => void
  /** 拖到了另一个列表（其他分组或侧边栏投放区），newIndex 为目标列表中的位置 */
  onTransfer?: (oldIndex: number, to: HTMLElement, newIndex: number) => void
  onStart?: () => void
  onEnd?: () => void
}

/**
 * SortableJS 的轻量封装：拖拽结束后先把 DOM 还原，再通过回调修改数据，由 Vue 负责重新渲染，
 * 避免 Sortable 直接改动的 DOM 与 Vue 的虚拟 DOM 不一致。
 */
export function useSortable(
  el: Ref<HTMLElement | null>,
  options: () => Sortable.Options,
  handlers: SortableHandlers = {},
) {
  let inst: Sortable | null = null
  let next: Node | null = null

  function create(node: HTMLElement) {
    inst?.destroy()
    inst = Sortable.create(node, {
      animation: 150,
      delay: 200,
      delayOnTouchOnly: true,
      ...options(),
      onStart(evt) {
        next = evt.item.nextSibling
        handlers.onStart?.()
      },
      onEnd(evt) {
        const { from, to, item, oldDraggableIndex, newDraggableIndex } = evt
        item.parentNode?.removeChild(item)
        from.insertBefore(item, next && next.parentNode === from ? next : null)
        next = null
        handlers.onEnd?.()
        if (oldDraggableIndex == null) return
        if (to !== from) handlers.onTransfer?.(oldDraggableIndex, to, newDraggableIndex ?? -1)
        else if (newDraggableIndex != null && newDraggableIndex !== oldDraggableIndex) {
          handlers.onReorder?.(oldDraggableIndex, newDraggableIndex)
        }
      },
    })
  }

  onMounted(() => {
    if (el.value) create(el.value)
  })
  watch(el, (node, old) => {
    if (node && node !== old) create(node)
    if (!node) {
      inst?.destroy()
      inst = null
    }
  })
  watch(
    () => options().disabled,
    (d) => inst?.option('disabled', !!d),
  )
  onBeforeUnmount(() => {
    inst?.destroy()
    inst = null
  })
}

/** 只接收、不排序的投放区（例如侧边栏分组，用于跨组移动书签）。 */
export function useDropZone(el: Ref<HTMLElement | null>, group: string) {
  let inst: Sortable | null = null
  onMounted(() => {
    if (el.value) inst = Sortable.create(el.value, { group: { name: group, pull: false, put: true }, sort: false })
  })
  onBeforeUnmount(() => inst?.destroy())
}

/** 数组内移动元素。 */
export function moveItem<T>(arr: T[], from: number, to: number) {
  const [x] = arr.splice(from, 1)
  arr.splice(to, 0, x)
}
