import { stackNearTargets } from './accountGroupDraft'

type Point = { x: number; y: number }

// Card geometry shared with CanvasNode.vue (212px wide; an account card is ~86px tall, a group card ~120px).
export const CARD_W = 212
const ACCOUNT_H = 86
const GROUP_H = 120
const GROUP_PITCH = 140
const LINK_GAP = 70
const COL_GAP = 20
const CLUSTER_GAP_X = 100
const CLUSTER_GAP_Y = 90
const SHELF_WIDTH = 1800
const LOOSE_COLS = 4
const ORIGIN = { x: 90, y: 70 }

/**
 * Default positions grouped by account instead of two long columns:
 * - a group linked to exactly one drawn account sits in that account's cluster, to its right (two columns past four groups);
 * - clusters flow left to right and wrap into rows about SHELF_WIDTH wide, so a batch spreads over the wide pane;
 * - a group shared by several drawn accounts sits in a band under the first row holding them, near their mean x;
 * - groups without a drawn link (orphan batches, staged groups) fill a grid at the bottom.
 * Only saved links are used, so staging a link never moves nodes under the pointer.
 */
export function clusterLayout(accounts: string[], groups: string[], links: Map<string, string[]>) {
  const drawn = new Set(accounts)
  const exclusive = new Map<string, string[]>(accounts.map(id => [id, []]))
  const shared: { id: string; owners: string[] }[] = []
  const loose: string[] = []
  for (const id of groups) {
    const owners = [...new Set((links.get(id) ?? []).filter(owner => drawn.has(owner)))]
    if (owners.length === 1) exclusive.get(owners[0])!.push(id)
    else if (owners.length) shared.push({ id, owners })
    else loose.push(id)
  }

  const clusters = accounts.map(id => {
    const own = exclusive.get(id)!
    const cols = own.length > 4 ? 2 : own.length ? 1 : 0
    const rows = cols ? Math.ceil(own.length / cols) : 0
    const groupsHeight = rows ? (rows - 1) * GROUP_PITCH + GROUP_H : 0
    return { id, own, cols, rows, groupsHeight, width: CARD_W + (cols ? LINK_GAP + cols * CARD_W + (cols - 1) * COL_GAP : 0), height: Math.max(ACCOUNT_H, groupsHeight) }
  })
  const shelves: (typeof clusters)[] = []
  let width = 0
  for (const cluster of clusters) {
    const shelf = shelves[shelves.length - 1]
    if (!shelf || width + cluster.width > SHELF_WIDTH) {
      shelves.push([cluster])
      width = cluster.width + CLUSTER_GAP_X
    } else {
      shelf.push(cluster)
      width += cluster.width + CLUSTER_GAP_X
    }
  }

  const positions = new Map<string, Point>()
  const shelfOf = new Map<string, number>()
  // First pass: every account's x, so a band can aim at owners on later shelves before their rows are placed.
  const accountX = new Map<string, number>()
  shelves.forEach((shelf, index) => {
    let x = ORIGIN.x
    for (const cluster of shelf) {
      shelfOf.set(cluster.id, index)
      accountX.set(cluster.id, x)
      x += cluster.width + CLUSTER_GAP_X
    }
  })
  const bands = shelves.map(() => [] as typeof shared)
  for (const item of shared) bands[Math.min(...item.owners.map(owner => shelfOf.get(owner)!))].push(item)
  const pitch = CARD_W + COL_GAP
  const perRow = Math.max(1, Math.floor((SHELF_WIDTH + COL_GAP) / pitch))

  let top = ORIGIN.y
  shelves.forEach((shelf, index) => {
    const height = Math.max(...shelf.map(cluster => cluster.height))
    for (const cluster of shelf) {
      const x = accountX.get(cluster.id)!
      positions.set(cluster.id, { x, y: top + (cluster.height - ACCOUNT_H) / 2 })
      const groupTop = top + (cluster.height - cluster.groupsHeight) / 2
      cluster.own.forEach((id, i) => positions.set(id, {
        x: x + CARD_W + LINK_GAP + Math.floor(i / cluster.rows) * pitch,
        y: groupTop + (i % cluster.rows) * GROUP_PITCH,
      }))
    }
    top += height + CLUSTER_GAP_Y
    if (!bands[index].length) return
    // Each band row aims at its owners' mean x; a band wider than a shelf wraps into more rows instead of one endless strip.
    const aimed = bands[index]
      .map((item, order) => ({ id: item.id, target: item.owners.reduce((sum, owner) => sum + accountX.get(owner)!, 0) / item.owners.length + CARD_W / 2, order }))
      .sort((a, b) => a.target - b.target || a.order - b.order)
    for (let row = 0; row * perRow < aimed.length; row++) {
      const chunk = aimed.slice(row * perRow, (row + 1) * perRow)
      const xs = stackNearTargets(chunk, ORIGIN.x, pitch)
      const overflow = Math.max(...chunk.map(item => xs.get(item.id)!)) > ORIGIN.x + SHELF_WIDTH - CARD_W
      chunk.forEach((item, i) => positions.set(item.id, { x: overflow ? ORIGIN.x + i * pitch : xs.get(item.id)!, y: top }))
      top += GROUP_PITCH
    }
    top += CLUSTER_GAP_Y - (GROUP_PITCH - GROUP_H)
  })

  const cols = accounts.length ? LOOSE_COLS : Math.min(LOOSE_COLS, Math.max(1, Math.ceil(Math.sqrt(loose.length))))
  loose.forEach((id, i) => positions.set(id, {
    x: ORIGIN.x + (i % cols) * (pitch + 40),
    y: top + Math.floor(i / cols) * GROUP_PITCH,
  }))
  return positions
}

// Temporary candidates stand in a column right next to the start node, on the side their links leave from
// (groups to its right, accounts to its left), centred on it. `keep` are the cards that stay lit while linking
// (the start node and its linked nodes): the nearest column covering none of them wins. Unrelated cards are dimmed
// and candidates draw above them, so covering those keeps the candidates close instead of pushing them across the canvas.
export function candidateLane(kind: 'account' | 'group', source: Point, keep: Point[], index: number, count: number): Point {
  const top = source.y + ((count - 1) / 2) * -GROUP_PITCH
  const bottom = top + (count - 1) * GROUP_PITCH + GROUP_H
  const step = (kind === 'group' ? 1 : -1) * (CARD_W + COL_GAP)
  const first = kind === 'group' ? source.x + CARD_W + LINK_GAP : source.x - LINK_GAP - CARD_W
  const free = (x: number) => !keep.some(p => p.x < x + CARD_W && p.x + CARD_W > x && p.y < bottom && p.y + GROUP_H > top)
  let x = first
  for (let i = 0; i < 6; i++) {
    if (free(first + i * step)) {
      x = first + i * step
      break
    }
  }
  return { x, y: top + index * GROUP_PITCH }
}
