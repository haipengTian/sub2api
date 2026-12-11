import type { CustomEndpoint } from '@/types'

export type RouteLatencyGrade = 'excellent' | 'good' | 'fair' | 'poor' | 'failed'
export type RouteProbeErrorCode = 'timeout' | 'http_error' | 'network'

export interface NormalizedEndpoint {
  origin: string
  baseUrl: string
  apiV1Url: string
  probeUrl: string
}

export interface RouteCandidate {
  id: string
  name: string
  description: string
  origin: string
  baseUrl: string
  apiV1Url: string
  probeUrl: string
  isDefault: boolean
  isCurrent: boolean
  isCustomInput?: boolean
}

export interface RouteProbeProgress {
  completed: number
  total: number
  lastSampleMs?: number
}

export interface RouteProbeResult {
  candidateId: string
  status: 'idle' | 'testing' | 'done'
  completed: number
  total: number
  coldMs: number | null
  warmSamples: number[]
  avgMs: number | null
  minMs: number | null
  maxMs: number | null
  jitterMs: number | null
  successCount: number
  totalCount: number
  httpStatus: number | null
  grade: RouteLatencyGrade | null
  errorCode: RouteProbeErrorCode | null
  testedAt: number | null
}

export interface BuildCandidatesOptions {
  apiBaseUrl?: string
  customEndpoints?: CustomEndpoint[]
  builtinEndpoints?: CustomEndpoint[]
  currentOrigin?: string
  defaultLabel: string
  currentSiteLabel: string
}

export interface ProbeOptions {
  warmRounds?: number
  timeoutMs?: number
  fetchImpl?: typeof fetch
  now?: () => number
  onProgress?: (progress: RouteProbeProgress) => void
  signal?: AbortSignal
}

/**
 * Normalize an endpoint URL entered by admin or user into a clean origin,
 * copyable Base URL, /v1 URL, and /health probe URL.
 */
export function normalizeEndpointOrigin(raw: string): NormalizedEndpoint | null {
  const trimmed = raw.trim()
  if (!trimmed) return null

  const withScheme = /^https?:\/\//i.test(trimmed) ? trimmed : `https://${trimmed}`
  let parsed: URL
  try {
    parsed = new URL(withScheme)
  } catch {
    return null
  }

  if (parsed.protocol !== 'http:' && parsed.protocol !== 'https:') {
    return null
  }
  if (!parsed.hostname) {
    return null
  }

  const origin = parsed.origin
  const cleanPath = parsed.pathname.replace(/\/+$/, '')
  const baseUrl = cleanPath ? `${origin}${cleanPath}` : origin
  const apiV1Url = /\/v1$/i.test(baseUrl) ? baseUrl : `${origin}/v1`
  const probeUrl = `${origin}/health`

  return { origin, baseUrl, apiV1Url, probeUrl }
}

export function buildRouteCandidates(options: BuildCandidatesOptions): RouteCandidate[] {
  const currentNorm = options.currentOrigin ? normalizeEndpointOrigin(options.currentOrigin) : null
  const seen = new Map<string, RouteCandidate>()
  const result: RouteCandidate[] = []

  const addCandidate = (
    rawUrl: string,
    meta: { name: string; description?: string; isDefault?: boolean }
  ) => {
    const norm = normalizeEndpointOrigin(rawUrl)
    if (!norm) return

    const key = norm.origin.toLowerCase()
    const existing = seen.get(key)
    if (existing) {
      if (meta.isDefault) existing.isDefault = true
      if (!existing.description && meta.description) {
        existing.description = meta.description.trim()
      }
      return
    }

    const candidate: RouteCandidate = {
      id: key,
      name: meta.name.trim() || norm.origin,
      description: (meta.description || '').trim(),
      origin: norm.origin,
      baseUrl: norm.baseUrl,
      apiV1Url: norm.apiV1Url,
      probeUrl: norm.probeUrl,
      isDefault: Boolean(meta.isDefault),
      isCurrent: Boolean(currentNorm && currentNorm.origin.toLowerCase() === key),
    }
    seen.set(key, candidate)
    result.push(candidate)
  }

  if (options.apiBaseUrl?.trim()) {
    addCandidate(options.apiBaseUrl, {
      name: options.defaultLabel,
      isDefault: true,
    })
  } else if (options.builtinEndpoints?.length) {
    const first = options.builtinEndpoints[0]
    if (first?.endpoint?.trim()) {
      addCandidate(first.endpoint, {
        name: first.name?.trim() || options.defaultLabel,
        description: first.description || '',
        isDefault: true,
      })
    }
  } else if (currentNorm) {
    addCandidate(currentNorm.origin, {
      name: options.currentSiteLabel,
      isDefault: true,
    })
  }

  for (const ep of options.customEndpoints ?? []) {
    if (!ep?.endpoint?.trim()) continue
    addCandidate(ep.endpoint, {
      name: ep.name?.trim() || ep.endpoint.trim(),
      description: ep.description || '',
      isDefault: false,
    })
  }

  for (const ep of options.builtinEndpoints ?? []) {
    if (!ep?.endpoint?.trim()) continue
    addCandidate(ep.endpoint, {
      name: ep.name?.trim() || ep.endpoint.trim(),
      description: ep.description || '',
      isDefault: false,
    })
  }

  // If the user opened the page via an alternate domain not yet listed in settings,
  // include it so they can compare their current domain directly against configured ones.
  if (currentNorm && !seen.has(currentNorm.origin.toLowerCase())) {
    addCandidate(currentNorm.origin, {
      name: options.currentSiteLabel,
      isDefault: false,
    })
  }

  return result
}

export function classifyLatencyGrade(avgMs: number | null, successCount: number): RouteLatencyGrade {
  if (avgMs === null || successCount <= 0) return 'failed'
  if (avgMs < 120) return 'excellent'
  if (avgMs < 260) return 'good'
  if (avgMs < 500) return 'fair'
  return 'poor'
}

export function createIdleProbeResult(candidateId: string, totalRounds = 4): RouteProbeResult {
  return {
    candidateId,
    status: 'idle',
    completed: 0,
    total: totalRounds,
    coldMs: null,
    warmSamples: [],
    avgMs: null,
    minMs: null,
    maxMs: null,
    jitterMs: null,
    successCount: 0,
    totalCount: totalRounds,
    httpStatus: null,
    grade: null,
    errorCode: null,
    testedAt: null,
  }
}

async function runSingleProbe(
  probeUrl: string,
  seq: number,
  timeoutMs: number,
  fetchImpl: typeof fetch,
  now: () => number,
  parentSignal?: AbortSignal
): Promise<{ ok: boolean; durationMs: number | null; status: number | null; errorCode: RouteProbeErrorCode | null }> {
  const controller = new AbortController()
  let timedOut = false
  const timeoutHandle = globalThis.setTimeout(() => {
    timedOut = true
    controller.abort()
  }, timeoutMs)

  const onParentAbort = () => controller.abort()
  parentSignal?.addEventListener('abort', onParentAbort, { once: true })

  const separator = probeUrl.includes('?') ? '&' : '?'
  const urlWithNonce = `${probeUrl}${separator}_t=${Date.now()}_${seq}`
  const startedAt = now()

  try {
    const response = await fetchImpl(urlWithNonce, {
      method: 'GET',
      mode: 'cors',
      cache: 'no-store',
      credentials: 'omit',
      signal: controller.signal,
    })
    const durationMs = Math.max(1, Math.round(now() - startedAt))
    if (response.ok) {
      return { ok: true, durationMs, status: response.status, errorCode: null }
    }
    return { ok: false, durationMs: null, status: response.status, errorCode: 'http_error' }
  } catch (err) {
    if (parentSignal?.aborted) {
      throw err
    }
    if (timedOut) {
      return { ok: false, durationMs: null, status: null, errorCode: 'timeout' }
    }
    return { ok: false, durationMs: null, status: null, errorCode: 'network' }
  } finally {
    globalThis.clearTimeout(timeoutHandle)
    parentSignal?.removeEventListener('abort', onParentAbort)
  }
}

export async function probeRouteLatency(
  candidate: RouteCandidate,
  options: ProbeOptions = {}
): Promise<RouteProbeResult> {
  const warmRounds = Math.max(1, options.warmRounds ?? 3)
  const totalCount = warmRounds + 1 // 1 cold warmup + N warm probes
  const timeoutMs = options.timeoutMs ?? 6000
  const fetchImpl = options.fetchImpl ?? globalThis.fetch.bind(globalThis)
  const now = options.now ?? (() => performance.now())

  let coldMs: number | null = null
  const warmSamples: number[] = []
  let successCount = 0
  let lastHttpStatus: number | null = null
  let lastErrorCode: RouteProbeErrorCode | null = null

  for (let i = 0; i < totalCount; i++) {
    const sample = await runSingleProbe(candidate.probeUrl, i, timeoutMs, fetchImpl, now, options.signal)
    if (sample.status !== null) {
      lastHttpStatus = sample.status
    }
    if (sample.ok && sample.durationMs !== null) {
      successCount += 1
      if (i === 0) {
        coldMs = sample.durationMs
      } else {
        warmSamples.push(sample.durationMs)
      }
    } else if (sample.errorCode) {
      lastErrorCode = sample.errorCode
    }

    options.onProgress?.({
      completed: i + 1,
      total: totalCount,
      lastSampleMs: sample.durationMs ?? undefined,
    })

    // Stop early if the initial cold probe fails with a hard error or timeout to save time.
    if (i === 0 && !sample.ok) {
      const remaining = totalCount - 1
      if (remaining > 0) {
        // Try one more confirmation probe before marking unreachable so transient hiccups don't fail immediately.
        continue
      }
    }
    if (i === 1 && successCount === 0) {
      break
    }
  }

  const effectiveSamples = warmSamples.length > 0 ? warmSamples : coldMs !== null ? [coldMs] : []
  const avgMs =
    effectiveSamples.length > 0
      ? Math.round(effectiveSamples.reduce((sum, v) => sum + v, 0) / effectiveSamples.length)
      : null
  const minMs = effectiveSamples.length > 0 ? Math.min(...effectiveSamples) : null
  const maxMs = effectiveSamples.length > 0 ? Math.max(...effectiveSamples) : null
  const jitterMs = minMs !== null && maxMs !== null ? maxMs - minMs : null

  return {
    candidateId: candidate.id,
    status: 'done',
    completed: totalCount,
    total: totalCount,
    coldMs,
    warmSamples,
    avgMs,
    minMs,
    maxMs,
    jitterMs,
    successCount,
    totalCount: successCount === 0 ? Math.min(2, totalCount) : totalCount,
    httpStatus: lastHttpStatus,
    grade: classifyLatencyGrade(avgMs, successCount),
    errorCode: successCount > 0 ? null : lastErrorCode ?? 'network',
    testedAt: Date.now(),
  }
}

export interface RankedSummary {
  orderedIds: string[]
  bestId: string | null
  savedMs: number | null
}

/**
 * Rank tested routes from best to worst:
 * 1. Reachable routes first
 * 2. Higher success ratio first
 * 3. Lower average latency first
 * 4. Lower jitter first
 */
export function rankRouteResults(
  candidates: RouteCandidate[],
  resultsById: Record<string, RouteProbeResult>
): RankedSummary {
  const ordered = [...candidates].sort((a, b) => {
    const ra = resultsById[a.id]
    const rb = resultsById[b.id]
    const aReachable = ra && ra.status === 'done' && ra.successCount > 0 && ra.avgMs !== null
    const bReachable = rb && rb.status === 'done' && rb.successCount > 0 && rb.avgMs !== null

    if (aReachable && !bReachable) return -1
    if (!aReachable && bReachable) return 1
    if (!aReachable && !bReachable) return 0

    const aRatio = ra.successCount / Math.max(1, ra.totalCount)
    const bRatio = rb.successCount / Math.max(1, rb.totalCount)
    if (aRatio !== bRatio) return bRatio - aRatio

    if ((ra.avgMs ?? Infinity) !== (rb.avgMs ?? Infinity)) {
      return (ra.avgMs ?? Infinity) - (rb.avgMs ?? Infinity)
    }
    return (ra.jitterMs ?? Infinity) - (rb.jitterMs ?? Infinity)
  })

  const reachable = ordered.filter((c) => {
    const r = resultsById[c.id]
    return r && r.status === 'done' && r.successCount > 0 && r.avgMs !== null
  })

  const bestId = reachable[0]?.id ?? null
  let savedMs: number | null = null
  if (reachable.length >= 2) {
    const bestAvg = resultsById[reachable[0].id]?.avgMs ?? null
    const worstAvg = resultsById[reachable[reachable.length - 1].id]?.avgMs ?? null
    if (bestAvg !== null && worstAvg !== null && worstAvg > bestAvg) {
      savedMs = worstAvg - bestAvg
    }
  }

  return {
    orderedIds: ordered.map((c) => c.id),
    bestId,
    savedMs,
  }
}
