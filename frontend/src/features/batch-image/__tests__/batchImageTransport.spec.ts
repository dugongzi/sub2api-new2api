import { afterEach, describe, expect, it, vi } from 'vitest'
import { buildGatewayUrl } from '@/core/networks/client'
import { clearTokenMemory, setAccessToken } from '@/core/networks/tokenStore'
import * as images from '../data/datasources/batchImageDatasource'

describe('batch image gateway transport', () => {
  const root = '/v1/images/batches'
  const key = 'batch-image-test-key'
  const payload = { model: 'test-model', items: [{ custom_id: 'row', prompt: 'test' }] }
  afterEach(() => {
    clearTokenMemory()
    vi.unstubAllGlobals()
  })

  it('uses only the selected key across task, item, preview and download requests', async () => {
    setAccessToken('unrelated-application-token')
    const blob = new Blob(['image'])
    const data = { id: 'a/b' }
    const fetchMock = vi.fn().mockResolvedValue({ ok: true, json: async () => data, blob: async () => blob })
    vi.stubGlobal('fetch', fetchMock)
    expect(await images.submitBatchImageJob(key, payload, 'once')).toEqual(data)
    await images.listBatchImageModels(key)
    await images.listBatchImageJobs(key, { cursor: 'a b', status: 'completed' })
    await images.getBatchImageJob(key, 'a/b')
    await images.listBatchImageItems(key, 'a/b', 'failed')
    expect(await images.getBatchImageItemContent(key, 'a/b', 'x/y', 2)).toBe(blob)
    expect(await images.downloadBatchImageZip(key, 'a/b')).toBe(blob)
    await images.cancelBatchImageJob(key, 'a/b')
    await images.deleteBatchImageJobRecord(key, 'a/b')

    const calls = fetchMock.mock.calls
    expect(calls.map(([url, options]) => [url, options.method])).toEqual([
      ['', 'POST'], ['/models', 'GET'], ['?limit=20&cursor=a+b&status=completed', 'GET'],
      ['/a%2Fb', 'GET'], ['/a%2Fb/items?status=failed', 'GET'],
      ['/a%2Fb/items/x%2Fy/content?image_index=2', 'GET'], ['/a%2Fb/download', 'GET'],
      ['/a%2Fb/cancel', 'POST'], ['/a%2Fb', 'DELETE'],
    ].map(([suffix, method]) => [buildGatewayUrl(root + suffix), method]))
    for (const [, options] of calls) {
      expect(options.credentials).toBe('omit')
      expect(options.redirect).toBe('error')
      expect(options.headers.Authorization).toBe(`Bearer ${key}`)
    }
    expect(calls[0]![1].headers['Idempotency-Key']).toBe('once')
    expect(calls[0]![1].body).toBe(JSON.stringify(payload))
  })

  it('preserves the gateway error code and request ID for the page', async () => {
    vi.stubGlobal('fetch', vi.fn().mockResolvedValue(new Response(JSON.stringify({
      error: { code: 'job_not_found', message: 'Missing job' },
    }), { status: 404, headers: { 'X-Request-Id': 'batch-request' } })))
    await expect(images.getBatchImageJob(key, 'missing')).rejects.toMatchObject({
      message: 'Missing job', code: 'job_not_found', status: 404, requestId: 'batch-request',
    })
  })
})
