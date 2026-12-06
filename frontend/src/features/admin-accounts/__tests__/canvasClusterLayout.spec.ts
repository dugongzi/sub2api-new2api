import { describe, expect, it } from 'vitest'
import { CARD_W, candidateLane, clusterLayout } from '../presentation/canvasClusterLayout'

const links = (pairs: [string, string][]) => {
  const map = new Map<string, string[]>()
  for (const [group, account] of pairs) map.set(group, [...(map.get(group) ?? []), account])
  return map
}

// No two cards (212 wide, at most 120 tall) may overlap.
const expectApart = (points: { x: number; y: number }[]) => {
  for (const [i, p] of points.entries())
    for (const q of points.slice(i + 1)) expect(Math.abs(p.x - q.x) >= CARD_W || Math.abs(p.y - q.y) >= 120).toBe(true)
}

describe('canvas cluster layout', () => {
  it('puts each exclusive group right of its only account, centred on the account', () => {
    const at = clusterLayout(['a1', 'a2'], ['g1', 'g2', 'g3'], links([['g1', 'a1'], ['g2', 'a1'], ['g3', 'a2']]))
    expect(at.get('g1')!.x).toBe(at.get('a1')!.x + CARD_W + 70)
    expect(at.get('g2')!.x).toBe(at.get('g1')!.x)
    expect(at.get('g2')!.y - at.get('g1')!.y).toBe(140)
    // The account sits level with the middle of its two groups.
    expect(at.get('a1')!.y + 43).toBeCloseTo((at.get('g1')!.y + at.get('g2')!.y + 120) / 2, 0)
    expect(at.get('g3')!.x).toBe(at.get('a2')!.x + CARD_W + 70)
  })

  it('spreads clusters into rows instead of one tall column', () => {
    const accounts = ['a1', 'a2', 'a3', 'a4', 'a5', 'a6']
    const groups = accounts.flatMap(a => [`${a}-g1`, `${a}-g2`])
    const at = clusterLayout(accounts, groups, links(groups.map(g => [g, g.split('-')[0]] as [string, string])))
    const rows = new Set(accounts.map(a => at.get(a)!.y))
    expect(rows.size).toBeGreaterThan(1)
    expect(rows.size).toBeLessThan(accounts.length)
    const xs = [...at.values()].map(p => p.x), ys = [...at.values()].map(p => p.y)
    expect(Math.max(...xs) - Math.min(...xs)).toBeGreaterThan(Math.max(...ys) - Math.min(...ys))
  })

  it('wraps a cluster with more than four groups into two columns', () => {
    const groups = ['g1', 'g2', 'g3', 'g4', 'g5', 'g6']
    const at = clusterLayout(['a1'], groups, links(groups.map(g => [g, 'a1'] as [string, string])))
    expect(new Set(groups.map(g => at.get(g)!.x)).size).toBe(2)
    expect(new Set(groups.map(g => at.get(g)!.y)).size).toBe(3)
  })

  it('places shared groups in a band below the accounts that share them and loose groups in a grid at the bottom', () => {
    const at = clusterLayout(['a1', 'a2'], ['shared', 'loose', 'own'], links([['shared', 'a1'], ['shared', 'a2'], ['own', 'a1']]))
    const lowestCluster = Math.max(at.get('own')!.y, at.get('a1')!.y, at.get('a2')!.y)
    expect(at.get('shared')!.y).toBeGreaterThan(lowestCluster)
    expect(at.get('shared')!.x).toBeGreaterThan(at.get('a1')!.x)
    expect(at.get('loose')!.y).toBeGreaterThan(at.get('shared')!.y)
  })

  it('lays an orphan batch (groups only) as a compact grid', () => {
    const groups = ['g1', 'g2', 'g3', 'g4', 'g5', 'g6']
    const at = clusterLayout([], groups, new Map())
    expect(new Set(groups.map(g => at.get(g)!.y)).size).toBe(2)
  })

  it('places a group shared across wrapped rows without crashing or overlapping', () => {
    // Four exclusive groups per account make each cluster 494px wide, so a1-a3 fill row one and a4-a6 wrap to row two.
    const accounts = ['a1', 'a2', 'a3', 'a4', 'a5', 'a6']
    const own = accounts.flatMap(a => [1, 2, 3, 4].map(i => [`${a}-g${i}`, a] as [string, string]))
    const map = links([...own, ['shared', 'a1'], ['shared', 'a4']])
    const at = clusterLayout(accounts, [...own.map(([g]) => g), 'shared'], map)
    expect(at.get('a4')!.y).toBeGreaterThan(at.get('a1')!.y)
    // Its band sits between the two rows it connects.
    expect(at.get('shared')!.y).toBeGreaterThan(at.get('a1-g4')!.y)
    expect(at.get('shared')!.y).toBeLessThan(at.get('a4-g1')!.y)
    expectApart([...at.values()])
  })

  it('wraps a band of many shared groups instead of one endless strip', () => {
    const accounts = ['a1', 'a2', 'a3']
    const shared = Array.from({ length: 20 }, (_, i) => `s${i}`)
    const at = clusterLayout(accounts, shared, links(shared.flatMap(s => accounts.map(a => [s, a] as [string, string]))))
    expect(Math.max(...shared.map(s => at.get(s)!.x))).toBeLessThanOrEqual(90 + 1800)
    expect(new Set(shared.map(s => at.get(s)!.y)).size).toBeGreaterThan(1)
    expectApart([...at.values()])
  })

  it('keeps every node apart', () => {
    const accounts = ['a1', 'a2', 'a3']
    const groups = ['g1', 'g2', 's1', 's2', 'l1']
    expectApart([...clusterLayout(accounts, groups, links([['g1', 'a1'], ['g2', 'a2'], ['s1', 'a1'], ['s1', 'a3'], ['s2', 'a2'], ['s2', 'a3']])).values()])
  })

  it('puts candidates right beside the start node, stepping past only the cards that stay lit', () => {
    // Groups go right of an account, centred on it; accounts go left of a group.
    expect(candidateLane('group', { x: 90, y: 300 }, [], 0, 1)).toEqual({ x: 90 + CARD_W + 70, y: 300 })
    expect(candidateLane('account', { x: 600, y: 300 }, [], 1, 3)).toEqual({ x: 600 - 70 - CARD_W, y: 300 })
    expect(candidateLane('account', { x: 600, y: 300 }, [], 0, 3).y).toBe(300 - 140)
    // A lit (linked) group in the first column pushes the lane one column further out, not across the canvas.
    expect(candidateLane('group', { x: 90, y: 300 }, [{ x: 90 + CARD_W + 70, y: 280 }], 0, 1).x).toBe(90 + CARD_W + 70 + CARD_W + 20)
  })
})
