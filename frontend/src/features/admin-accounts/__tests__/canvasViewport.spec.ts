import { effectScope, ref } from 'vue'
import { describe, expect, it, vi } from 'vitest'
import type { Node, ViewportTransform } from '@vue-flow/core'
import { useCanvasViewport } from '../presentation/composables/useCanvasViewport'

// Two columns like a real batch: accounts at x=90, groups at x=800, `rows` rows of 118px.
function setup(width: number, height: number, rows: number) {
  const pane = ref({ getBoundingClientRect: () => ({ width, height }) } as unknown as HTMLElement)
  const nodes = ref<Node[]>(Array.from({ length: rows }, (_, i) => [
    { id: `a${i}`, position: { x: 90, y: 70 + i * 118 } },
    { id: `g${i}`, position: { x: 800, y: 90 + i * 118 } },
  ]).flat() as Node[])
  const viewport = ref<ViewportTransform>({ x: 0, y: 0, zoom: 1 })
  const setViewport = vi.fn((next: ViewportTransform) => { viewport.value = next })
  const scope = effectScope()
  const api = scope.run(() => useCanvasViewport({ pane, nodes, viewport, findNode: () => undefined, setViewport }))!
  return { api, viewport, scope }
}

describe('canvas viewport', () => {
  it('opens a tall batch with readable cards from its first row instead of a dense overview', async () => {
    const { api, viewport, scope } = setup(1100, 690, 20)
    await api.requestFit()
    expect(viewport.value.zoom).toBeGreaterThanOrEqual(0.6)
    expect(viewport.value.zoom).toBeLessThanOrEqual(1)
    // First row sits near the top edge.
    expect(70 * viewport.value.zoom + viewport.value.y).toBeLessThan(90)
    scope.stop()
  })

  it('centres a batch that fits and never enlarges it beyond 100%', async () => {
    const { api, viewport, scope } = setup(1600, 900, 3)
    await api.requestFit()
    expect(viewport.value.zoom).toBe(1)
    scope.stop()
  })

  it('keeps the whole-batch overview for the explicit fit-view action', () => {
    const { api, viewport, scope } = setup(1100, 690, 20)
    api.fitAll()
    expect(viewport.value.zoom).toBeLessThan(0.6)
    scope.stop()
  })
})
