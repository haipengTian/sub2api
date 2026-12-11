<template>
  <div class="route-speed-content space-y-5">
    <!-- Top Header / Summary & Action Strip -->
    <div class="flex flex-col gap-3 sm:flex-row sm:items-end sm:justify-between">
      <div class="min-w-0 space-y-2">
        <div v-if="!embedded">
          <h1 class="text-2xl font-semibold tracking-tight text-gray-900 dark:text-white">
            {{ t('routeSpeed.title') }}
          </h1>
          <p class="mt-1 text-sm text-gray-500 dark:text-dark-400">
            {{ t('routeSpeed.subtitle') }}
          </p>
        </div>
        <div class="flex flex-wrap items-center gap-2 text-xs">
          <span class="route-speed-chip-neutral inline-flex items-center rounded-lg px-2.5 py-1 font-medium tabular-nums">
            {{ t('routeSpeed.summary.totalRoutes', { count: allCandidates.length }) }}
          </span>
          <span
            v-if="hasAnyCompleted"
            class="route-speed-chip-neutral inline-flex items-center rounded-lg px-2.5 py-1 font-medium tabular-nums"
          >
            {{ t('routeSpeed.summary.reachableRoutes', { count: reachableCount }) }}
          </span>
          <span
            v-if="bestResult && bestResult.avgMs !== null"
            class="route-speed-chip-save inline-flex items-center rounded-lg px-2.5 py-1 font-mono font-medium tabular-nums"
          >
            {{ t('routeSpeed.summary.fastestMs', { ms: bestResult.avgMs }) }}
          </span>
        </div>
      </div>

      <button
        type="button"
        class="btn btn-primary btn-sm inline-flex shrink-0 items-center justify-center gap-1.5"
        :disabled="isTestingAll || allCandidates.length === 0"
        data-testid="run-all-speed-test"
        @click="runAllTests"
      >
        <svg
          class="h-4 w-4"
          :class="{ 'animate-spin': isTestingAll }"
          fill="none"
          viewBox="0 0 24 24"
          stroke="currentColor"
          stroke-width="2"
          aria-hidden="true"
        >
          <path
            v-if="isTestingAll"
            stroke-linecap="round"
            stroke-linejoin="round"
            d="M4 4v5h.582m15.356 2A8.001 8.001 0 004.582 9m0 0H9m11 11v-5h-.581m0 0a8.003 8.003 0 01-15.357-2m15.357 2H15"
          />
          <path
            v-else
            stroke-linecap="round"
            stroke-linejoin="round"
            d="M13 10V3L4 14h7v7l9-11h-7z"
          />
        </svg>
        <span>{{ isTestingAll ? t('routeSpeed.testing') : hasAnyCompleted ? t('routeSpeed.retestAll') : t('routeSpeed.startTest') }}</span>
      </button>
    </div>

    <!-- Recommended Best Route Card (Credit x CDK crisp neutral surface + semantic emerald badge) -->
    <section
      v-if="bestCandidate && bestResult && bestResult.avgMs !== null"
      data-testid="best-route-banner"
      class="route-speed-hero rounded-2xl border border-dashed border-gray-200 bg-white p-5 dark:border-dark-700 dark:bg-dark-800/50"
    >
      <div class="flex flex-col gap-4 lg:flex-row lg:items-center lg:justify-between">
        <div class="min-w-0 space-y-2">
          <div class="flex flex-wrap items-center gap-2">
            <span class="route-speed-chip-save inline-flex items-center gap-1.5 rounded-md px-2 py-0.5 text-xs font-semibold">
              <span class="h-1.5 w-1.5 rounded-full bg-emerald-500"></span>
              {{ t('routeSpeed.recommendation.title') }}
            </span>
            <span
              v-if="ranked.savedMs !== null && ranked.savedMs > 0"
              class="route-speed-chip-accent inline-flex items-center rounded-md px-2 py-0.5 text-xs font-medium tabular-nums"
            >
              {{ t('routeSpeed.recommendation.fasterBy', { ms: ranked.savedMs }) }}
            </span>
          </div>

          <div class="flex flex-wrap items-center gap-2.5">
            <h2 class="text-base font-semibold text-gray-900 dark:text-white">
              {{ bestCandidate.name }}
            </h2>
            <code class="route-speed-url-pill break-all rounded-md px-2 py-0.5 font-mono text-xs">
              {{ bestCandidate.baseUrl }}
            </code>
          </div>

          <p class="text-xs text-gray-500 dark:text-dark-400">
            {{
              reachableCount >= 2
                ? t('routeSpeed.recommendation.fastestTip', { avg: bestResult.avgMs })
                : t('routeSpeed.recommendation.singleAvailable')
            }}
          </p>
        </div>

        <div class="flex flex-wrap items-center gap-4 lg:shrink-0">
          <div class="flex items-baseline gap-1.5 tabular-nums sm:border-r sm:border-dashed sm:border-gray-200 sm:pr-4 dark:sm:border-dark-700">
            <span class="font-mono text-2xl font-bold leading-none" :class="gradeTextClass(bestResult.grade)">
              {{ bestResult.avgMs }}
            </span>
            <span class="text-xs text-gray-400 dark:text-dark-400">ms</span>
            <span
              class="ml-1 rounded-md px-1.5 py-0.5 text-[11px] font-medium"
              :class="gradeBadgeClass(bestResult.grade)"
            >
              {{ t(`routeSpeed.grades.${bestResult.grade ?? 'failed'}`) }}
            </span>
          </div>

          <div class="flex flex-wrap items-center gap-2">
            <button
              type="button"
              class="btn btn-primary btn-sm"
              @click="copyUrl(bestCandidate.baseUrl)"
            >
              <Icon :name="copiedKey === bestCandidate.baseUrl ? 'check' : 'copy'" size="xs" aria-hidden="true" />
              <span>{{ copiedKey === bestCandidate.baseUrl ? t('routeSpeed.actions.copied') : t('routeSpeed.actions.copyBaseUrl') }}</span>
            </button>
            <button
              type="button"
              class="btn btn-secondary btn-sm"
              @click="copyUrl(bestCandidate.apiV1Url)"
            >
              <Icon :name="copiedKey === bestCandidate.apiV1Url ? 'check' : 'copy'" size="xs" aria-hidden="true" />
              <span>{{ copiedKey === bestCandidate.apiV1Url ? t('routeSpeed.actions.copied') : t('routeSpeed.actions.copyV1Url') }}</span>
            </button>
          </div>
        </div>
      </div>
    </section>

    <section
      v-else-if="allCompleted && !isTestingAll && reachableCount === 0"
      data-testid="all-failed-banner"
      class="rounded-2xl border border-dashed border-rose-200 bg-rose-50/70 p-5 dark:border-rose-900/60 dark:bg-rose-950/30"
    >
      <h2 class="text-sm font-semibold text-rose-800 dark:text-rose-200">
        {{ t('routeSpeed.recommendation.allFailedTitle') }}
      </h2>
      <p class="mt-1 text-xs text-rose-700 dark:text-rose-300">
        {{ t('routeSpeed.recommendation.allFailedDesc') }}
      </p>
    </section>

    <!-- 2-Column Side-by-Side Route Comparison Grid -->
    <div class="grid grid-cols-1 gap-4 lg:grid-cols-2" data-testid="route-list">
      <article
        v-for="item in orderedCandidates"
        :key="item.id"
        :data-testid="`route-card-${item.id}`"
        class="route-speed-card flex flex-col justify-between gap-4 rounded-2xl border border-dashed border-gray-200 bg-white p-5 dark:border-dark-700 dark:bg-dark-800/50"
        :class="{
          'is-recommended': ranked.bestId === item.id && getResult(item.id).status === 'done'
        }"
      >
        <!-- Top: Endpoint meta + Latency visual -->
        <div class="flex items-start justify-between gap-4">
          <div class="min-w-0 flex-1 space-y-1.5">
            <div class="flex flex-wrap items-center gap-1.5">
              <h3 class="text-sm font-semibold text-gray-900 dark:text-white">{{ item.name }}</h3>
              <span
                v-if="ranked.bestId === item.id && getResult(item.id).status === 'done'"
                class="route-speed-chip-save rounded-md px-1.5 py-0.5 text-[11px] font-medium"
              >
                {{ t('routeSpeed.badges.recommended') }}
              </span>
              <span
                v-if="item.isDefault"
                class="route-speed-chip-accent rounded-md px-1.5 py-0.5 text-[11px] font-medium"
              >
                {{ t('routeSpeed.badges.default') }}
              </span>
              <span
                v-if="item.isCurrent"
                class="route-speed-chip-neutral rounded-md px-1.5 py-0.5 text-[11px] font-medium"
              >
                {{ t('routeSpeed.badges.current') }}
              </span>
              <span
                v-if="item.isCustomInput"
                class="route-speed-chip-amber rounded-md px-1.5 py-0.5 text-[11px] font-medium"
              >
                {{ t('routeSpeed.badges.custom') }}
              </span>
            </div>

            <code class="route-speed-url-pill inline-block max-w-full break-all rounded-md px-2 py-0.5 font-mono text-xs">
              {{ item.baseUrl }}
            </code>

            <p v-if="item.description" class="text-xs leading-relaxed text-gray-500 dark:text-dark-400">
              {{ item.description }}
            </p>
          </div>

          <!-- Latency callout -->
          <div class="shrink-0 text-right tabular-nums">
            <div v-if="getResult(item.id).status === 'testing'" class="flex items-center gap-2 pt-0.5 text-xs text-primary-600 dark:text-primary-400">
              <span class="h-2 w-2 animate-ping rounded-full bg-primary-500"></span>
              <span>{{ t('routeSpeed.testingProgress', { completed: getResult(item.id).completed, total: getResult(item.id).total }) }}</span>
            </div>
            <div v-else-if="getResult(item.id).status === 'idle'" class="pt-0.5 text-xs text-gray-400 dark:text-dark-500">
              {{ t('routeSpeed.waiting') }}
            </div>
            <div v-else-if="getResult(item.id).avgMs !== null">
              <div class="flex items-baseline justify-end gap-1">
                <span class="font-mono text-2xl font-bold leading-none" :class="gradeTextClass(getResult(item.id).grade)">
                  {{ getResult(item.id).avgMs }}
                </span>
                <span class="text-xs text-gray-400 dark:text-dark-400">ms</span>
              </div>
              <div class="mt-1.5 flex items-center justify-end gap-1.5">
                <span
                  class="rounded-md px-1.5 py-0.5 text-[11px] font-medium"
                  :class="gradeBadgeClass(getResult(item.id).grade)"
                >
                  {{ t(`routeSpeed.grades.${getResult(item.id).grade ?? 'failed'}`) }}
                </span>
              </div>
              <div class="mt-2 h-1.5 w-28 overflow-hidden rounded-full bg-gray-100 dark:bg-dark-700">
                <div
                  class="h-full rounded-full transition-all duration-300"
                  :class="gradeBarClass(getResult(item.id).grade)"
                  :style="{ width: `${latencyBarWidth(getResult(item.id).avgMs)}%` }"
                ></div>
              </div>
            </div>
            <div v-else class="max-w-[160px] text-right">
              <span class="inline-block rounded-md bg-rose-100 px-2 py-0.5 text-[11px] font-medium text-rose-700 dark:bg-rose-900/40 dark:text-rose-300">
                {{ t('routeSpeed.grades.failed') }}
              </span>
              <p class="mt-1 text-[11px] leading-snug text-rose-600 dark:text-rose-400">
                {{ formatProbeError(getResult(item.id)) }}
              </p>
            </div>
          </div>
        </div>

        <!-- Middle: Compact 4-Tile Metrics Grid -->
        <div
          v-if="getResult(item.id).status === 'done' && getResult(item.id).avgMs !== null"
          class="grid grid-cols-2 gap-2 text-xs tabular-nums sm:grid-cols-4"
        >
          <div class="route-speed-metric-tile rounded-xl px-3 py-2">
            <div class="text-[11px] text-gray-400 dark:text-dark-400">{{ t('routeSpeed.metrics.minMax') }}</div>
            <div class="mt-0.5 font-mono font-semibold text-gray-900 dark:text-white">
              {{ getResult(item.id).minMs }}/{{ getResult(item.id).maxMs }} ms
            </div>
          </div>
          <div class="route-speed-metric-tile rounded-xl px-3 py-2">
            <div class="text-[11px] text-gray-400 dark:text-dark-400">{{ t('routeSpeed.metrics.jitter') }}</div>
            <div class="mt-0.5 font-mono font-semibold text-gray-900 dark:text-white">
              {{ getResult(item.id).jitterMs ?? 0 }} ms
            </div>
          </div>
          <div class="route-speed-metric-tile rounded-xl px-3 py-2">
            <div class="text-[11px] text-gray-400 dark:text-dark-400">{{ t('routeSpeed.metrics.coldStart') }}</div>
            <div class="mt-0.5 font-mono font-semibold text-gray-900 dark:text-white">
              {{ getResult(item.id).coldMs !== null ? `${getResult(item.id).coldMs} ms` : '-' }}
            </div>
          </div>
          <div class="route-speed-metric-tile rounded-xl px-3 py-2">
            <div class="text-[11px] text-gray-400 dark:text-dark-400">{{ t('routeSpeed.metrics.successRate') }}</div>
            <div class="mt-0.5 font-mono font-semibold text-gray-900 dark:text-white">
              {{ getResult(item.id).successCount }}/{{ getResult(item.id).totalCount }}
              ({{ Math.round((getResult(item.id).successCount / Math.max(1, getResult(item.id).totalCount)) * 100) }}%)
            </div>
          </div>
        </div>

        <!-- Footer: Actions -->
        <div class="flex flex-wrap items-center justify-between gap-2 border-t border-dashed border-gray-200 pt-3 dark:border-dark-700/80">
          <div class="flex items-center gap-1.5">
            <button
              type="button"
              class="btn btn-ghost btn-xs"
              :disabled="getResult(item.id).status === 'testing'"
              @click="runSingleTest(item)"
            >
              {{ t('routeSpeed.retestSingle') }}
            </button>
            <button
              v-if="item.isCustomInput"
              type="button"
              class="btn btn-ghost btn-xs text-rose-600 hover:bg-rose-50 dark:text-rose-400 dark:hover:bg-rose-950/30"
              @click="removeCustomCandidate(item.id)"
            >
              {{ t('routeSpeed.actions.remove') }}
            </button>
          </div>
          <div class="flex flex-wrap items-center gap-1.5">
            <button
              type="button"
              class="btn btn-secondary btn-xs"
              @click="copyUrl(item.baseUrl)"
            >
              <Icon :name="copiedKey === item.baseUrl ? 'check' : 'copy'" size="xs" aria-hidden="true" />
              <span>{{ copiedKey === item.baseUrl ? t('routeSpeed.actions.copied') : t('routeSpeed.actions.copyBaseUrl') }}</span>
            </button>
            <button
              type="button"
              class="btn btn-secondary btn-xs"
              @click="copyUrl(item.apiV1Url)"
            >
              <Icon :name="copiedKey === item.apiV1Url ? 'check' : 'copy'" size="xs" aria-hidden="true" />
              <span>{{ copiedKey === item.apiV1Url ? t('routeSpeed.actions.copied') : t('routeSpeed.actions.copyV1Url') }}</span>
            </button>
          </div>
        </div>
      </article>
    </div>

    <!-- Bottom 2-Column Utility Row: Add Custom Domain + Tips -->
    <div class="grid grid-cols-1 gap-4 lg:grid-cols-12">
      <section class="route-speed-panel flex flex-col justify-between rounded-2xl border border-dashed border-gray-200 bg-white p-5 lg:col-span-5 dark:border-dark-700 dark:bg-dark-800/50">
        <div>
          <h3 class="text-sm font-semibold text-gray-900 dark:text-white">
            {{ t('routeSpeed.customInput.title') }}
          </h3>
          <form class="mt-3 flex flex-col gap-2.5 sm:flex-row" @submit.prevent="handleAddCustomEndpoint">
            <input
              v-model="customUrlInput"
              type="text"
              class="input flex-1 text-sm"
              :placeholder="t('routeSpeed.customInput.placeholder')"
              data-testid="custom-route-input"
            />
            <button type="submit" class="btn btn-secondary btn-sm shrink-0" data-testid="add-custom-route-btn">
              {{ t('routeSpeed.customInput.addAndTest') }}
            </button>
          </form>
          <p v-if="customInputError" class="mt-2 text-xs text-rose-600 dark:text-rose-400">
            {{ customInputError }}
          </p>
        </div>
      </section>

      <section class="route-speed-tips rounded-2xl border border-dashed border-gray-200 bg-gray-50/70 p-5 text-xs leading-6 text-gray-600 lg:col-span-7 dark:border-dark-700 dark:bg-dark-900/50 dark:text-dark-300">
        <div class="flex items-center gap-1.5 font-semibold text-gray-800 dark:text-gray-200">
          <Icon name="infoCircle" size="xs" class="h-3.5 w-3.5 text-primary-500 dark:text-primary-400" aria-hidden="true" />
          <h3>{{ t('routeSpeed.tips.title') }}</h3>
        </div>
        <ul class="mt-2 list-disc space-y-1 pl-4">
          <li>{{ t('routeSpeed.tips.item1') }}</li>
          <li>{{ t('routeSpeed.tips.item2') }}</li>
          <li>{{ t('routeSpeed.tips.item3') }}</li>
          <li v-if="isAdmin" class="font-medium text-primary-600 dark:text-primary-400">
            {{ t('routeSpeed.tips.adminHint') }}
          </li>
        </ul>
      </section>
    </div>
  </div>
</template>

<script setup lang="ts">
import { computed, onBeforeUnmount, onMounted, reactive, ref } from 'vue'
import { useI18n } from 'vue-i18n'
import Icon from '@/components/icons/Icon.vue'
import { useAppStore } from '@/stores/app'
import { useAuthStore } from '@/stores/auth'
import { useClipboard } from '@/composables/useClipboard'
import type { CustomEndpoint } from '@/types'
import {
  buildRouteCandidates,
  createIdleProbeResult,
  normalizeEndpointOrigin,
  probeRouteLatency,
  rankRouteResults,
  type RouteCandidate,
  type RouteLatencyGrade,
  type RouteProbeResult,
} from '@/utils/routeSpeedTest'

defineProps<{
  embedded?: boolean
}>()

const { t } = useI18n()
const appStore = useAppStore()
const authStore = useAuthStore()
const { copyToClipboard } = useClipboard()

const isAdmin = computed(() => authStore.isAdmin)
const settings = computed(() => appStore.cachedPublicSettings)

const customCandidates = ref<RouteCandidate[]>([])
const customUrlInput = ref('')
const customInputError = ref('')
const isTestingAll = ref(false)
const copiedKey = ref<string | null>(null)
const resultsById = reactive<Record<string, RouteProbeResult>>({})

let activeController: AbortController | null = null
let copyTimer: number | undefined

const builtinEndpoints = computed<CustomEndpoint[]>(() => [
  {
    name: t('routeSpeed.builtin.primaryName'),
    endpoint: 'https://proxy.thpvip.com',
    description: t('routeSpeed.builtin.primaryDesc'),
  },
  {
    name: t('routeSpeed.builtin.optimizedName'),
    endpoint: 'https://proxy-yh.thpvip.com:8443',
    description: t('routeSpeed.builtin.optimizedDesc'),
  },
])

const configuredCandidates = computed(() =>
  buildRouteCandidates({
    apiBaseUrl: settings.value?.api_base_url,
    customEndpoints: settings.value?.custom_endpoints,
    builtinEndpoints: builtinEndpoints.value,
    currentOrigin: typeof window !== 'undefined' ? window.location.origin : '',
    defaultLabel: t('routeSpeed.defaultEndpointName'),
    currentSiteLabel: t('routeSpeed.currentSiteName'),
  })
)

const allCandidates = computed<RouteCandidate[]>(() => {
  const seen = new Set<string>()
  const merged: RouteCandidate[] = []
  for (const item of [...configuredCandidates.value, ...customCandidates.value]) {
    if (seen.has(item.id)) continue
    seen.add(item.id)
    merged.push(item)
  }
  return merged
})

const ranked = computed(() => rankRouteResults(allCandidates.value, resultsById))

const orderedCandidates = computed(() => {
  const map = new Map(allCandidates.value.map((item) => [item.id, item]))
  return ranked.value.orderedIds
    .map((id) => map.get(id))
    .filter((item): item is RouteCandidate => Boolean(item))
})

const bestCandidate = computed(() => {
  if (!ranked.value.bestId) return null
  return allCandidates.value.find((item) => item.id === ranked.value.bestId) ?? null
})

const bestResult = computed(() => {
  if (!ranked.value.bestId) return null
  return resultsById[ranked.value.bestId] ?? null
})

const reachableCount = computed(
  () =>
    allCandidates.value.filter((item) => {
      const r = resultsById[item.id]
      return r && r.status === 'done' && r.successCount > 0 && r.avgMs !== null
    }).length
)

const hasAnyCompleted = computed(() =>
  allCandidates.value.some((item) => resultsById[item.id]?.status === 'done')
)

const allCompleted = computed(
  () =>
    allCandidates.value.length > 0 &&
    allCandidates.value.every((item) => resultsById[item.id]?.status === 'done')
)

const maxReachableAvgMs = computed(() => {
  let maxVal = 0
  for (const item of allCandidates.value) {
    const avg = resultsById[item.id]?.avgMs
    if (typeof avg === 'number' && avg > maxVal) {
      maxVal = avg
    }
  }
  return Math.max(maxVal, 200)
})

function getResult(id: string): RouteProbeResult {
  return resultsById[id] ?? createIdleProbeResult(id)
}

function latencyBarWidth(avgMs: number | null): number {
  if (avgMs === null) return 0
  return Math.min(100, Math.max(12, Math.round((avgMs / maxReachableAvgMs.value) * 100)))
}

function gradeTextClass(grade: RouteLatencyGrade | null): string {
  switch (grade) {
    case 'excellent':
      return 'text-emerald-600 dark:text-emerald-400'
    case 'good':
      return 'text-sky-600 dark:text-sky-400'
    case 'fair':
      return 'text-amber-600 dark:text-amber-400'
    case 'poor':
    case 'failed':
      return 'text-rose-600 dark:text-rose-400'
    default:
      return 'text-gray-700 dark:text-gray-200'
  }
}

function gradeBadgeClass(grade: RouteLatencyGrade | null): string {
  switch (grade) {
    case 'excellent':
      return 'route-speed-chip-save'
    case 'good':
      return 'bg-sky-50 text-sky-700 dark:bg-sky-900/30 dark:text-sky-300'
    case 'fair':
      return 'route-speed-chip-amber'
    default:
      return 'bg-rose-100 text-rose-700 dark:bg-rose-900/40 dark:text-rose-300'
  }
}

function gradeBarClass(grade: RouteLatencyGrade | null): string {
  switch (grade) {
    case 'excellent':
      return 'bg-emerald-500'
    case 'good':
      return 'bg-sky-500'
    case 'fair':
      return 'bg-amber-500'
    default:
      return 'bg-rose-500'
  }
}

function formatProbeError(result: RouteProbeResult): string {
  if (result.errorCode === 'timeout') {
    return t('routeSpeed.errors.timeout')
  }
  if (result.errorCode === 'http_error') {
    return t('routeSpeed.errors.http_error', { status: result.httpStatus ?? 0 })
  }
  return t('routeSpeed.errors.network')
}

async function runSingleTest(candidate: RouteCandidate, signal?: AbortSignal) {
  resultsById[candidate.id] = {
    ...createIdleProbeResult(candidate.id),
    status: 'testing',
  }
  try {
    const result = await probeRouteLatency(candidate, {
      signal,
      onProgress: (progress) => {
        const current = resultsById[candidate.id]
        if (current) {
          current.completed = progress.completed
          current.total = progress.total
        }
      },
    })
    resultsById[candidate.id] = result
  } catch {
    if (!signal?.aborted) {
      resultsById[candidate.id] = {
        ...createIdleProbeResult(candidate.id),
        status: 'done',
        grade: 'failed',
        errorCode: 'network',
        testedAt: Date.now(),
      }
    }
  }
}

async function runAllTests() {
  if (allCandidates.value.length === 0) return
  activeController?.abort()
  const controller = new AbortController()
  activeController = controller
  isTestingAll.value = true

  for (const candidate of allCandidates.value) {
    resultsById[candidate.id] = createIdleProbeResult(candidate.id)
  }

  try {
    // Probe sequentially so routes do not compete for browser sockets or bandwidth.
    for (const candidate of allCandidates.value) {
      if (controller.signal.aborted) break
      await runSingleTest(candidate, controller.signal)
    }
  } finally {
    if (activeController === controller) {
      isTestingAll.value = false
    }
  }
}

async function handleAddCustomEndpoint() {
  customInputError.value = ''
  const norm = normalizeEndpointOrigin(customUrlInput.value)
  if (!norm) {
    customInputError.value = t('routeSpeed.customInput.invalidUrl')
    return
  }
  const key = norm.origin.toLowerCase()
  if (allCandidates.value.some((item) => item.id === key)) {
    customInputError.value = t('routeSpeed.customInput.duplicateUrl')
    return
  }

  const candidate: RouteCandidate = {
    id: key,
    name: `${t('routeSpeed.customEndpointName')} (${norm.origin.replace(/^https?:\/\//i, '')})`,
    description: '',
    origin: norm.origin,
    baseUrl: norm.baseUrl,
    apiV1Url: norm.apiV1Url,
    probeUrl: norm.probeUrl,
    isDefault: false,
    isCurrent:
      typeof window !== 'undefined' &&
      normalizeEndpointOrigin(window.location.origin)?.origin.toLowerCase() === key,
    isCustomInput: true,
  }
  customCandidates.value = [...customCandidates.value, candidate]
  customUrlInput.value = ''
  await runSingleTest(candidate)
}

function removeCustomCandidate(id: string) {
  customCandidates.value = customCandidates.value.filter((item) => item.id !== id)
  delete resultsById[id]
}

async function copyUrl(url: string) {
  const ok = await copyToClipboard(url, t('routeSpeed.actions.copied'))
  if (!ok) return
  copiedKey.value = url
  if (copyTimer !== undefined) {
    window.clearTimeout(copyTimer)
  }
  copyTimer = window.setTimeout(() => {
    if (copiedKey.value === url) {
      copiedKey.value = null
    }
  }, 1800)
}

onMounted(async () => {
  await appStore.fetchPublicSettings()
  await runAllTests()
})

onBeforeUnmount(() => {
  activeController?.abort()
  if (copyTimer !== undefined) {
    window.clearTimeout(copyTimer)
  }
})
</script>
