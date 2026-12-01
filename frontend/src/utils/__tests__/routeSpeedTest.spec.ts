import { describe, expect, it, vi } from 'vitest'
import {
  buildRouteCandidates,
  classifyLatencyGrade,
  normalizeEndpointOrigin,
  probeRouteLatency,
  rankRouteResults,
  type RouteProbeResult,
} from '../routeSpeedTest'

describe('normalizeEndpointOrigin', () => {
  it('normalizes urls with ports, paths, and missing scheme', () => {
    expect(normalizeEndpointOrigin('https://proxy-yh.thpvip.com:8443/v1/')).toEqual({
      origin: 'https://proxy-yh.thpvip.com:8443',
      baseUrl: 'https://proxy-yh.thpvip.com:8443/v1',
      apiV1Url: 'https://proxy-yh.thpvip.com:8443/v1',
      probeUrl: 'https://proxy-yh.thpvip.com:8443/health',
    })

    expect(normalizeEndpointOrigin('proxy.thpvip.com')).toEqual({
      origin: 'https://proxy.thpvip.com',
      baseUrl: 'https://proxy.thpvip.com',
      apiV1Url: 'https://proxy.thpvip.com/v1',
      probeUrl: 'https://proxy.thpvip.com/health',
    })

    expect(normalizeEndpointOrigin('javascript:alert(1)')).toBeNull()
    expect(normalizeEndpointOrigin('   ')).toBeNull()
  })
})

describe('buildRouteCandidates', () => {
  it('combines default api_base_url, custom_endpoints, and deduplicates by origin', () => {
    const candidates = buildRouteCandidates({
      apiBaseUrl: 'https://proxy.thpvip.com',
      customEndpoints: [
        { name: '优化线路', endpoint: 'https://proxy-yh.thpvip.com:8443', description: 'CN2 加速' },
        { name: '重复主线路', endpoint: 'https://proxy.thpvip.com/v1', description: '直连说明' },
      ],
      currentOrigin: 'https://proxy.thpvip.com',
      defaultLabel: '默认主线路',
      currentSiteLabel: '当前访问线路',
    })

    expect(candidates).toHaveLength(2)
    expect(candidates[0]).toMatchObject({
      origin: 'https://proxy.thpvip.com',
      isDefault: true,
      isCurrent: true,
      description: '直连说明',
    })
    expect(candidates[1]).toMatchObject({
      name: '优化线路',
      origin: 'https://proxy-yh.thpvip.com:8443',
      apiV1Url: 'https://proxy-yh.thpvip.com:8443/v1',
      probeUrl: 'https://proxy-yh.thpvip.com:8443/health',
      isDefault: false,
      isCurrent: false,
    })
  })

  it('includes currentOrigin when opened from an unconfigured alternate domain', () => {
    const candidates = buildRouteCandidates({
      apiBaseUrl: 'https://proxy.thpvip.com',
      customEndpoints: [],
      currentOrigin: 'https://proxy-yh.thpvip.com:8443',
      defaultLabel: '默认主线路',
      currentSiteLabel: '当前访问线路',
    })

    expect(candidates.map((c) => c.origin)).toEqual([
      'https://proxy.thpvip.com',
      'https://proxy-yh.thpvip.com:8443',
    ])
    expect(candidates[1].isCurrent).toBe(true)
  })
})

describe('probeRouteLatency and rankRouteResults', () => {
  it('measures cold + warm samples and ranks the faster route first', async () => {
    const candidates = buildRouteCandidates({
      apiBaseUrl: 'https://slow.example.com',
      customEndpoints: [
        { name: 'Fast', endpoint: 'https://fast.example.com:8443', description: '' },
      ],
      currentOrigin: 'https://slow.example.com',
      defaultLabel: 'Slow',
      currentSiteLabel: 'Current',
    })

    const latenciesByHost: Record<string, number[]> = {
      'slow.example.com': [350, 280, 300, 320],
      'fast.example.com': [110, 60, 70, 80],
    }
    const callCounters: Record<string, number> = {}
    let clock = 1000

    const mockFetch = vi.fn(async (input: RequestInfo | URL) => {
      const url = new URL(String(input))
      const idx = callCounters[url.hostname] ?? 0
      callCounters[url.hostname] = idx + 1
      clock += latenciesByHost[url.hostname][idx]
      return new Response('{"status":"ok"}', { status: 200 })
    }) as unknown as typeof fetch

    const slowRes = await probeRouteLatency(candidates[0], {
      warmRounds: 3,
      fetchImpl: mockFetch,
      now: () => clock,
    })
    const fastRes = await probeRouteLatency(candidates[1], {
      warmRounds: 3,
      fetchImpl: mockFetch,
      now: () => clock,
    })

    expect(slowRes.coldMs).toBe(350)
    expect(slowRes.avgMs).toBe(300)
    expect(slowRes.jitterMs).toBe(40)
    expect(slowRes.grade).toBe('fair')

    expect(fastRes.coldMs).toBe(110)
    expect(fastRes.avgMs).toBe(70)
    expect(fastRes.jitterMs).toBe(20)
    expect(fastRes.grade).toBe('excellent')

    const results: Record<string, RouteProbeResult> = {
      [candidates[0].id]: slowRes,
      [candidates[1].id]: fastRes,
    }
    const ranked = rankRouteResults(candidates, results)
    expect(ranked.bestId).toBe(candidates[1].id)
    expect(ranked.orderedIds).toEqual([candidates[1].id, candidates[0].id])
    expect(ranked.savedMs).toBe(230)
  })

  it('marks non-2xx responses as http_error and grades as failed', async () => {
    const [candidate] = buildRouteCandidates({
      apiBaseUrl: 'https://bad.example.com',
      defaultLabel: 'Bad',
      currentSiteLabel: 'Current',
    })
    const mockFetch = vi.fn(async () => new Response('Bad Gateway', { status: 502 })) as unknown as typeof fetch

    const res = await probeRouteLatency(candidate, { warmRounds: 3, fetchImpl: mockFetch })
    expect(res.successCount).toBe(0)
    expect(res.avgMs).toBeNull()
    expect(res.httpStatus).toBe(502)
    expect(res.errorCode).toBe('http_error')
    expect(res.grade).toBe('failed')
    expect(classifyLatencyGrade(null, 0)).toBe('failed')
  })
})
