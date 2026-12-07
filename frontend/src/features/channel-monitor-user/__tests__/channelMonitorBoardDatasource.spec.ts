import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'

const { requestApiEventStream } = vi.hoisted(() => ({ requestApiEventStream: vi.fn() }))
vi.mock('@/core/networks/client', () => ({
  apiClient: {},
  buildApiUrl: (path: string) => path,
  requestApiEventStream: (...args: unknown[]) => requestApiEventStream(...args),
}))

import {
  ChannelMonitorBoardIncompleteError,
  ChannelMonitorBoardHTTPError,
  ChannelMonitorBoardStreamError,
  streamChannelMonitorBoard,
} from '@/features/channel-monitor-user/data/datasources/channelMonitorUserDatasource'

function streamingResponse(parts: string[]): Response {
  const encoder = new TextEncoder()
  let index = 0
  return new Response(new ReadableStream<Uint8Array>({
    pull(controller) {
      if (index >= parts.length) {
        controller.close()
        return
      }
      controller.enqueue(encoder.encode(parts[index++]))
    },
  }), { headers: { 'Content-Type': 'text/event-stream' } })
}

beforeEach(() => requestApiEventStream.mockReset())
afterEach(() => vi.restoreAllMocks())

describe('channel monitor board SSE datasource', () => {
  it('parses split CRLF frames and dispatches each bounded card batch before done', async () => {
    requestApiEventStream.mockResolvedValue(streamingResponse([
      'event: meta\r',
      '\ndata: {"days":7,"start_at":"2026-01-01T00:00:00Z","end_at":"2026-01-08T00:00:00Z","timeline_points":20}\r\n\r\n',
      'event: cards\r\ndata: {"items":[{"key":"card-1","provider":"openai","target_type":"group","name":"Group","rate_min":1,"rate_max":1,"active_configured":false,"active":[],"passive":{"configured":false,"monitor_ids":[],"success_count":0,"failure_count":0,"success_rate":null,"status":"unknown","avg_ttft_ms":null,"timeline":[]}}]}\r\n\r\n',
      'event: done\ndata: {"target_count":1,"status":"unknown"}\n\n',
    ]))
    const events: string[] = []
    const cards = vi.fn((items: unknown[]) => events.push(`cards:${items.length}`))
    const result = await streamChannelMonitorBoard({
      days: 7,
      onMeta: meta => events.push(`meta:${meta.timeline_points}`),
      onCards: cards,
      onDone: done => events.push(`done:${done.target_count}`),
    })
    expect(events).toEqual(['meta:20', 'cards:1', 'done:1'])
    expect(cards).toHaveBeenCalledTimes(1)
    expect(result.status).toBe('unknown')
    expect(requestApiEventStream).toHaveBeenCalledWith('/channel-monitors/board?days=7', undefined)
  })

  it('treats a clean EOF without done as an incomplete response', async () => {
    requestApiEventStream.mockResolvedValue(streamingResponse([
      'event: meta\ndata: {"days":15,"start_at":"a","end_at":"b","timeline_points":12}\n\n',
      'event: cards\ndata: {"items":[]}\n\n',
    ]))
    await expect(streamChannelMonitorBoard({ days: 15 })).rejects.toBeInstanceOf(ChannelMonitorBoardIncompleteError)
  })

  it('surfaces a backend stream error event without pretending the result completed', async () => {
    requestApiEventStream.mockResolvedValue(streamingResponse([
      'event: error\ndata: {"code":"BOARD_FAILED","message":"query failed"}\n\n',
    ]))
    await expect(streamChannelMonitorBoard({ days: 30 })).rejects.toBeInstanceOf(ChannelMonitorBoardStreamError)
  })

  it('preserves the HTTP status on non-stream access errors for share revocation handling', async () => {
    requestApiEventStream.mockResolvedValue(new Response('not found', { status: 404 }))

    const error = await streamChannelMonitorBoard({ shared: true, days: 7 }).catch(value => value)
    expect(error).toBeInstanceOf(ChannelMonitorBoardHTTPError)
    expect(error.status).toBe(404)
  })
})
