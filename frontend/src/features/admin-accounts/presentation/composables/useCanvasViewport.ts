import { nextTick, type Ref } from 'vue'
import { useResizeObserver } from '@vueuse/core'
import type { GraphNode, Node, ViewportTransform } from '@vue-flow/core'

// Overview floor for automatic fitting: below 60% the canvas switches to compact cards whose names are scaled up to stay readable,
// so a whole large batch can be shown; taller content still starts at its first row instead of being cropped at both ends.
const FIT_MIN = 0.35
// Readable range for the initial view: full cards (the compact-card threshold is 0.6), never enlarged beyond 100%.
const READ_MIN = 0.6
const READ_MAX = 1

type Box = { left: number; top: number; right: number; bottom: number }

/**
 * Viewport policy for the account-group canvas with large batches:
 * - a batch load, auto layout, or a resize before the user moved the view shows readable cards from the first row (width fit);
 * - the "fit view" menu is the explicit whole-batch overview;
 * - interactions inside a batch only reveal the nodes they concern and keep the user's zoom when possible;
 * - automatic fitting never goes below a readable zoom; taller content starts at its top (or an anchor) instead of being cropped at both ends.
 */
export function useCanvasViewport(options: {
  pane: Ref<HTMLElement | undefined>
  nodes: Ref<Node[]>
  viewport: Ref<ViewportTransform>
  findNode: (id: string) => GraphNode | undefined
  setViewport: (transform: ViewportTransform) => unknown
}) {
  const { pane, nodes, viewport, findNode, setViewport } = options
  let userMoved = false
  let fitRequest: string[] | undefined
  // Nodes most recently brought into view (locate, reveal, focused load); a resize keeps them visible.
  let lastFocus: string[] = []

  function paneRect() {
    const rect = pane.value?.getBoundingClientRect()
    return rect?.width && rect.height ? rect : undefined
  }
  function boxOf(ids?: Set<string>): Box | undefined {
    const list = nodes.value.filter(node => !ids || ids.has(node.id))
    if (!list.length) return
    const size = (id: string) => findNode(id)?.dimensions
    return {
      left: Math.min(...list.map(node => node.position.x)),
      top: Math.min(...list.map(node => node.position.y)),
      right: Math.max(...list.map(node => node.position.x + (size(node.id)?.width || 212))),
      bottom: Math.max(...list.map(node => node.position.y + (size(node.id)?.height || 86))),
    }
  }
  function fitBox(box: Box, maxZoom = 1.25, anchor?: string) {
    const rect = paneRect()
    if (!rect) return
    const padX = Math.min(90, rect.width * 0.12), padY = Math.min(90, rect.height * 0.12)
    const width = box.right - box.left, height = box.bottom - box.top
    const zoom = Math.max(FIT_MIN, Math.min(maxZoom, (rect.width - padX) / width, (rect.height - padY) / height))
    const focus = anchor ? boxOf(new Set([anchor])) : undefined
    const fitsX = width * zoom <= rect.width - padX, fitsY = height * zoom <= rect.height - padY
    const x = fitsX ? (rect.width - width * zoom) / 2 - box.left * zoom
      : focus ? rect.width / 2 - ((focus.left + focus.right) / 2) * zoom : padX / 2 - box.left * zoom
    const y = fitsY ? (rect.height - height * zoom) / 2 - box.top * zoom
      : focus ? rect.height / 2 - ((focus.top + focus.bottom) / 2) * zoom : padY / 2 - box.top * zoom
    void setViewport({ x, y, zoom })
  }
  // Explicit overview ("fit view" menu): the whole batch, down to the compact-card floor.
  function fitAll() {
    const box = boxOf()
    if (!box) return
    fitBox(box)
    userMoved = false
    lastFocus = []
  }
  // Opening, batch changes, auto layout and resizes: fit the width only and keep full, readable cards;
  // a batch taller than the pane starts at its first row and is panned down instead of being shrunk into a dense overview.
  function fitReadable() {
    const rect = paneRect()
    const box = boxOf()
    if (!rect || !box) return
    const padX = Math.min(90, rect.width * 0.12), padY = Math.min(90, rect.height * 0.12)
    const width = box.right - box.left, height = box.bottom - box.top
    const byWidth = (rect.width - padX) / width
    // Narrow panes cannot show both columns readably: fall back to the overview fit.
    if (byWidth < READ_MIN) return fitAll()
    const zoom = Math.min(READ_MAX, byWidth, Math.max(READ_MIN, (rect.height - padY) / height))
    const x = (rect.width - width * zoom) / 2 - box.left * zoom
    const y = height * zoom <= rect.height - padY ? (rect.height - height * zoom) / 2 - box.top * zoom : padY / 2 - box.top * zoom
    void setViewport({ x, y, zoom })
    userMoved = false
  }
  // Untouched when already visible; panned at the current zoom when the nodes fit; zoomed out only as far as needed.
  function reveal(ids: string[], minZoom = 0, anchor?: string) {
    const rect = paneRect()
    const box = boxOf(new Set(ids))
    if (!rect || !box) return
    lastFocus = ids
    const { x, y, zoom } = viewport.value
    const inside = box.left * zoom + x >= 0 && box.right * zoom + x <= rect.width && box.top * zoom + y >= 0 && box.bottom * zoom + y <= rect.height
    if (inside && zoom >= minZoom) return
    const target = Math.max(zoom, minZoom)
    const width = box.right - box.left, height = box.bottom - box.top
    if (width * target <= rect.width * 0.92 && height * target <= rect.height * 0.92) {
      void setViewport({
        x: rect.width / 2 - ((box.left + box.right) / 2) * target,
        y: rect.height / 2 - ((box.top + box.bottom) / 2) * target,
        zoom: target,
      })
      return
    }
    fitBox(box, Math.max(target, FIT_MIN), anchor)
  }
  function applyFit() {
    if (!fitRequest) return
    fitReadable()
    if (fitRequest.length) reveal(fitRequest, 0.6, fitRequest[0])
  }
  // A batch load or auto layout fits now and again once the nodes are measured; `focus` nodes are then brought into readable view.
  function requestFit(focus: string[] = []) {
    fitRequest = focus
    lastFocus = focus
    return nextTick(applyFit)
  }
  // Any user interaction inside the batch expires a pending fit so it cannot steal the view later.
  function cancelFit() {
    fitRequest = undefined
  }
  function onNodesInitialized() {
    applyFit()
    fitRequest = undefined
  }
  function markUserMoved(event: Event) {
    if ((event.target as HTMLElement | null)?.closest?.('.vue-flow__node')) return
    userMoved = true
    fitRequest = undefined
  }
  // Rotation and full screen refit only while the user has not adjusted the view.
  useResizeObserver(pane, () => {
    if (userMoved) return
    const focus = lastFocus
    fitReadable()
    if (focus.length) reveal(focus, 0.6, focus[0])
  })

  return { paneRect, fitAll, reveal, requestFit, cancelFit, onNodesInitialized, markUserMoved }
}
