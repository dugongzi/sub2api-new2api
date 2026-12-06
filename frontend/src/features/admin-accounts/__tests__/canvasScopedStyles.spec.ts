import { describe, expect, it } from 'vitest'

// Vue scoped CSS compiles `:global(.a) .b` to just `.a`, so the rule hits the ancestor itself
// (a `.lod-compact { display: none }` once hid the whole canvas pane). Write `.a .b` instead.
const sources = import.meta.glob('../presentation/widgets/*.{vue,css}', { query: '?raw', import: 'default', eager: true }) as Record<string, string>

describe('canvas scoped styles', () => {
  it('never follows :global(...) with a descendant selector', () => {
    expect(Object.keys(sources).length).toBeGreaterThan(0)
    const offenders = Object.entries(sources).flatMap(([file, text]) =>
      [...text.matchAll(/:global\([^)]*\)\s*[^\s,{]/g)].map(match => `${file}: ${match[0]}`))
    expect(offenders).toEqual([])
  })
})
