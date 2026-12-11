<template>
  <Teleport to="body">
    <Transition name="plaza-drawer-fade">
      <div
        v-if="model && group"
        class="plaza-drawer-overlay fixed inset-0 z-50 flex justify-end bg-black/40 backdrop-blur-[2px]"
        role="dialog"
        aria-modal="true"
        :aria-label="t('modelPlaza.modal.title')"
        @click.self="$emit('close')"
      >
        <Transition name="plaza-drawer-slide" appear>
          <aside
            class="plaza-drawer-panel flex h-full w-full max-w-[660px] flex-col border-l border-gray-200 bg-white shadow-2xl dark:border-dark-700 dark:bg-dark-900"
          >
            <!-- Sticky Drawer Header -->
            <header
              class="plaza-drawer-header flex shrink-0 items-center justify-between gap-3 border-b border-dashed border-gray-200 px-6 py-4 dark:border-dark-700"
            >
              <div class="flex min-w-0 items-center gap-2.5">
                <PlatformIcon :platform="(model.platform || group.platform) as GroupPlatform" size="sm" />
                <div class="min-w-0">
                  <div class="flex items-center gap-2">
                    <h3 class="truncate font-mono text-sm font-semibold text-gray-900 dark:text-white">
                      {{ model.name }}
                    </h3>
                    <button
                      type="button"
                      class="btn btn-secondary btn-xs shrink-0"
                      @click="copyModelId"
                    >
                      <Icon :name="copiedId ? 'check' : 'copy'" size="xs" />
                      <span>{{ copiedId ? t('modelPlaza.actions.copied') : t('common.copy') }}</span>
                    </button>
                  </div>
                  <p class="mt-0.5 text-xs text-gray-500 dark:text-dark-400">
                    {{ t('modelPlaza.modal.title') }}
                  </p>
                </div>
              </div>
              <button
                type="button"
                class="plaza-card-icon-btn inline-flex h-8 w-8 shrink-0 items-center justify-center rounded-lg text-gray-400 transition-colors hover:bg-gray-100 hover:text-gray-700 dark:text-dark-400 dark:hover:bg-dark-800 dark:hover:text-white"
                :aria-label="t('common.close')"
                @click="$emit('close')"
              >
                <Icon name="x" size="sm" aria-hidden="true" />
              </button>
            </header>

            <!-- Scrollable Drawer Body -->
            <div class="plaza-drawer-body flex-1 space-y-5 overflow-y-auto px-6 py-5">
              <!-- Group & Rate Summary Strip -->
              <div class="plaza-detail-hero rounded-xl border border-dashed border-gray-200 bg-gray-50 p-4 dark:border-dark-700 dark:bg-dark-800/50">
                <div class="flex flex-wrap items-center gap-2 text-xs text-gray-500 dark:text-dark-400">
                  <span>
                    {{ t('modelPlaza.modal.group') }}:
                    <strong class="font-medium text-gray-900 dark:text-white">{{ group.name }}</strong>
                  </span>
                  <span>·</span>
                  <span>
                    {{ t('modelPlaza.modal.effectiveRate') }}:
                    <strong class="font-mono font-semibold text-primary-600 dark:text-primary-400">{{ modelRate }}x</strong>
                  </span>
                  <span
                    v-if="savingsPercent > 0"
                    class="plaza-chip-save inline-flex items-center rounded-md px-1.5 py-0.5 text-[11px] font-medium tabular-nums"
                  >
                    {{ t('modelPlaza.summary.savePercent', { percent: savingsPercent }) }}
                  </span>
                  <span
                    v-if="group.is_exclusive"
                    class="plaza-chip-accent inline-flex items-center gap-1 rounded-md px-1.5 py-0.5 text-[11px] font-medium"
                  >
                    <Icon name="shield" size="xs" class="h-3 w-3" />
                    {{ t('modelPlaza.badges.exclusive') }}
                  </span>
                  <span
                    v-for="([effort, multiplier]) in reasoningEffortMultipliers"
                    :key="effort"
                    class="plaza-chip-amber inline-flex items-center rounded-md px-1.5 py-0.5 text-[11px] font-medium"
                  >
                    {{ t('modelPlaza.table.reasoningMultiplierBadge', { effort, multiplier }) }}
                  </span>
                </div>
                <p
                  v-if="peakNote"
                  class="mt-2 inline-flex items-center gap-1 text-xs text-amber-600 dark:text-amber-400"
                >
                  <Icon name="clock" size="xs" class="h-3 w-3 shrink-0" />
                  <span>{{ peakNote }}</span>
                </p>
              </div>

              <!-- Compact Drawer-Optimized Pricing Breakdown -->
              <div class="space-y-2.5">
                <div class="flex items-center justify-between gap-2">
                  <h4 class="text-xs font-semibold uppercase tracking-wide text-gray-500 dark:text-dark-400">
                    {{ t('modelPlaza.modal.billingDetail') }}
                  </h4>
                  <span v-if="isTokenBilling" class="font-mono text-[11px] text-gray-400 dark:text-dark-500">
                    {{ t('modelPlaza.table.unitPerMillion') }}
                  </span>
                </div>

                <!-- Token billing: compact table fitting cleanly without horizontal scroll -->
                <template v-if="isTokenBilling">
                  <!-- Multi-tier long-context table -->
                  <div
                    v-if="tokenIntervals.length > 0"
                    class="plaza-detail-pricing-frame overflow-hidden rounded-xl border border-dashed border-gray-200 dark:border-dark-700"
                  >
                    <table class="w-full border-collapse text-xs tabular-nums">
                      <thead>
                        <tr class="border-b border-gray-200 bg-gray-50/80 text-left text-[11px] font-medium text-gray-500 dark:border-dark-700 dark:bg-dark-800/60 dark:text-dark-400">
                          <th class="px-3.5 py-2.5">{{ t('modelPlaza.table.input') }}</th>
                          <th class="px-3.5 py-2.5">{{ t('modelPlaza.table.output') }}</th>
                          <th class="px-3.5 py-2.5">{{ t('modelPlaza.table.cache') }}</th>
                        </tr>
                      </thead>
                      <tbody>
                        <tr
                          v-for="(iv, idx) in tokenIntervals"
                          :key="idx"
                          class="border-b border-gray-100 last:border-b-0 dark:border-dark-800"
                        >
                          <td class="px-3.5 py-2.5 align-top">
                            <span class="mr-1.5 text-[11px] text-gray-400 dark:text-dark-500">{{ tierLabel(iv) }}</span>
                            <span class="font-mono font-semibold text-gray-900 dark:text-white">{{ paidPerMillion(iv.input_price) }}</span>
                            <div v-if="officialIntervals[idx]?.input_price != null" class="mt-0.5 font-mono text-[11px] text-gray-400 dark:text-dark-500">
                              {{ t('modelPlaza.table.officialPrice') }} {{ officialPerMillion(officialIntervals[idx].input_price) }}
                            </div>
                          </td>
                          <td class="px-3.5 py-2.5 align-top">
                            <div class="font-mono font-semibold text-gray-900 dark:text-white">{{ paidPerMillion(iv.output_price) }}</div>
                            <div v-if="officialIntervals[idx]?.output_price != null" class="mt-0.5 font-mono text-[11px] text-gray-400 dark:text-dark-500">
                              {{ officialPerMillion(officialIntervals[idx].output_price) }}
                            </div>
                          </td>
                          <td class="px-3.5 py-2.5 align-top font-mono text-[11px] text-gray-600 dark:text-dark-300">
                            <div v-if="iv.cache_write_price != null || iv.cache_write_1h_price != null || iv.cache_write_12h_price != null">
                              <span class="font-sans text-gray-400 dark:text-dark-500">{{ t('modelPlaza.table.cacheWriteShort') }}</span>
                              {{ paidPerMillion(iv.cache_write_price ?? iv.cache_write_1h_price ?? iv.cache_write_12h_price) }}
                            </div>
                            <div v-if="iv.cache_read_price != null">
                              <span class="font-sans text-gray-400 dark:text-dark-500">{{ t('modelPlaza.table.cacheReadShort') }}</span>
                              {{ paidPerMillion(iv.cache_read_price) }}
                            </div>
                            <span v-if="iv.cache_write_price == null && iv.cache_write_1h_price == null && iv.cache_write_12h_price == null && iv.cache_read_price == null" class="text-gray-400">-</span>
                          </td>
                        </tr>
                      </tbody>
                    </table>
                  </div>

                  <!-- Standard flat token pricing -->
                  <div
                    v-else
                    class="plaza-detail-pricing-frame overflow-hidden rounded-xl border border-dashed border-gray-200 dark:border-dark-700"
                  >
                    <table class="w-full border-collapse text-xs tabular-nums">
                      <thead>
                        <tr class="border-b border-gray-200 bg-gray-50/80 text-left text-[11px] font-medium text-gray-500 dark:border-dark-700 dark:bg-dark-800/60 dark:text-dark-400">
                          <th class="px-3.5 py-2.5">{{ t('usage.type') }}</th>
                          <th class="plaza-drawer-paid-col px-3.5 py-2.5">{{ t('modelPlaza.table.paidPrice') }}</th>
                          <th class="px-3.5 py-2.5">{{ t('modelPlaza.table.officialPrice') }}</th>
                        </tr>
                      </thead>
                      <tbody>
                        <tr class="border-b border-gray-100 dark:border-dark-800">
                          <td class="px-3.5 py-2.5 text-gray-600 dark:text-dark-300">{{ t('modelPlaza.table.input') }}</td>
                          <td class="plaza-drawer-paid-col px-3.5 py-2.5 font-mono font-semibold text-gray-900 dark:text-white">
                            {{ paidPerMillion(model.pricing?.input_price) }}
                          </td>
                          <td class="px-3.5 py-2.5 font-mono text-gray-500 dark:text-dark-400">
                            {{ officialPerMillion(model.official_pricing?.input_price) }}
                          </td>
                        </tr>
                        <tr class="border-b border-gray-100 dark:border-dark-800">
                          <td class="px-3.5 py-2.5 text-gray-600 dark:text-dark-300">{{ t('modelPlaza.table.output') }}</td>
                          <td class="plaza-drawer-paid-col px-3.5 py-2.5 font-mono font-semibold text-gray-900 dark:text-white">
                            {{ paidPerMillion(model.pricing?.output_price) }}
                          </td>
                          <td class="px-3.5 py-2.5 font-mono text-gray-500 dark:text-dark-400">
                            {{ officialPerMillion(model.official_pricing?.output_price) }}
                          </td>
                        </tr>
                        <tr v-if="hasCacheWrite" class="border-b border-gray-100 dark:border-dark-800">
                          <td class="px-3.5 py-2.5 text-gray-600 dark:text-dark-300">{{ t('modelPlaza.table.cache') }} · {{ t('modelPlaza.table.cacheWrite') }}</td>
                          <td class="plaza-drawer-paid-col px-3.5 py-2.5 font-mono text-gray-900 dark:text-white">
                            {{ paidPerMillion(model.pricing?.cache_write_price) }}
                            <span v-if="model.pricing?.cache_write_1h_price != null" class="ml-1 text-[11px] text-gray-500 dark:text-dark-400">
                              (1h {{ paidPerMillion(model.pricing.cache_write_1h_price) }})
                            </span>
                            <span v-if="model.pricing?.cache_write_12h_price != null" class="ml-1 text-[11px] text-gray-500 dark:text-dark-400">
                              (12h {{ paidPerMillion(model.pricing.cache_write_12h_price) }})
                            </span>
                          </td>
                          <td class="px-3.5 py-2.5 font-mono text-gray-500 dark:text-dark-400">
                            {{ officialPerMillion(model.official_pricing?.cache_write_price) }}
                            <span v-if="model.official_pricing?.cache_write_1h_price != null" class="ml-1 text-[11px]">
                              (1h {{ officialPerMillion(model.official_pricing.cache_write_1h_price) }})
                            </span>
                            <span v-if="model.official_pricing?.cache_write_12h_price != null" class="ml-1 text-[11px]">
                              (12h {{ officialPerMillion(model.official_pricing.cache_write_12h_price) }})
                            </span>
                          </td>
                        </tr>
                        <tr v-if="hasCacheRead">
                          <td class="px-3.5 py-2.5 text-gray-600 dark:text-dark-300">{{ t('modelPlaza.table.cache') }} · {{ t('modelPlaza.table.cacheRead') }}</td>
                          <td class="plaza-drawer-paid-col px-3.5 py-2.5 font-mono text-gray-900 dark:text-white">
                            {{ paidPerMillion(model.pricing?.cache_read_price) }}
                          </td>
                          <td class="px-3.5 py-2.5 font-mono text-gray-500 dark:text-dark-400">
                            {{ officialPerMillion(model.official_pricing?.cache_read_price) }}
                          </td>
                        </tr>
                      </tbody>
                    </table>
                  </div>

                  <!-- Time-based discount periods -->
                  <div
                    v-if="timePeriods.length > 0"
                    class="space-y-1.5 rounded-xl border border-dashed border-gray-200 bg-gray-50/70 p-3 text-xs dark:border-dark-700 dark:bg-dark-800/40"
                  >
                    <div class="flex items-center justify-between text-[11px] font-medium text-gray-500 dark:text-dark-400">
                      <span>{{ t('modelPlaza.modal.timePricingCount', { count: timePeriods.length }) }}</span>
                      <span v-if="model.time_pricing?.timezone" class="font-mono">{{ model.time_pricing.timezone }}</span>
                    </div>
                    <div
                      v-for="(period, idx) in timePeriods"
                      :key="idx"
                      class="flex flex-wrap items-center justify-between gap-2 rounded-lg bg-white px-3 py-2 font-mono text-xs tabular-nums dark:bg-dark-900/70"
                    >
                      <div class="flex items-center gap-2">
                        <span class="plaza-chip-accent rounded px-1.5 py-0.5 text-[11px] font-medium">
                          <span v-if="model.time_pricing?.weekdays_only" class="mr-1 font-sans">{{ t('modelPlaza.table.timePricingWeekdays') }}</span>
                          {{ formatTimeWindow(period) }}
                        </span>
                        <span class="font-semibold text-primary-600 dark:text-primary-400">{{ periodRate(period) }}x</span>
                      </div>
                      <div class="flex items-center gap-3 text-gray-700 dark:text-dark-200">
                        <span>{{ t('modelPlaza.table.input') }} {{ paidPerMillion(model.pricing?.input_price, period) }}</span>
                        <span>{{ t('modelPlaza.table.output') }} {{ paidPerMillion(model.pricing?.output_price, period) }}</span>
                      </div>
                    </div>
                  </div>
                </template>

                <!-- Non-token billing (image / video / per-request) -->
                <div
                  v-else
                  class="plaza-detail-pricing-frame rounded-xl border border-dashed border-gray-200 px-4 py-3 text-xs dark:border-dark-700"
                >
                  <div v-if="requestIntervals.length > 0" class="flex flex-wrap gap-2">
                    <span
                      v-for="(iv, idx) in requestIntervals"
                      :key="idx"
                      class="inline-flex items-center gap-1 rounded-md bg-gray-100 px-2 py-1 font-mono text-gray-800 dark:bg-dark-800 dark:text-gray-200"
                    >
                      <span class="font-sans text-gray-400">{{ tierLabel(iv) }}</span>
                      {{ paidRequestPrice(iv.per_request_price) }}
                      <span class="font-sans text-gray-400">{{ perUnitSuffix }}</span>
                    </span>
                  </div>
                  <div v-else class="flex items-center justify-between">
                    <span class="text-gray-500 dark:text-dark-400">{{ billingModeLabel }}</span>
                    <span class="font-mono text-sm font-semibold text-gray-900 dark:text-white">
                      {{ model.pricing?.per_request_price != null ? `${paidRequestPrice(model.pricing.per_request_price)} ${perUnitSuffix}` : t('modelPlaza.detail.noPricing') }}
                    </span>
                  </div>
                </div>
              </div>

              <!-- Quick Connect Snippets -->
              <div class="space-y-2.5">
                <div class="flex flex-wrap items-center justify-between gap-2">
                  <h4 class="text-xs font-semibold uppercase tracking-wide text-gray-500 dark:text-dark-400">
                    {{ t('modelPlaza.modal.quickStart') }}
                  </h4>
                  <div class="flex flex-wrap items-center gap-2">
                    <div
                      class="plaza-view-switcher inline-flex items-center rounded-xl border border-gray-200 bg-gray-100/80 p-0.5 dark:border-dark-700 dark:bg-dark-900/80"
                      role="tablist"
                    >
                      <button
                        v-for="tab in snippetTabs"
                        :key="tab.id"
                        type="button"
                        role="tab"
                        :aria-selected="activeSnippet === tab.id"
                        class="plaza-view-btn rounded-[10px] px-2.5 py-1 text-xs font-medium transition-colors"
                        :class="{ 'is-active': activeSnippet === tab.id }"
                        @click="activeSnippet = tab.id"
                      >
                        {{ tab.label }}
                      </button>
                    </div>
                    <button type="button" class="btn btn-secondary btn-xs" @click="copySnippet">
                      <Icon :name="copiedCode ? 'check' : 'copy'" size="xs" />
                      <span>{{ copiedCode ? t('modelPlaza.actions.copied') : t('modelPlaza.actions.copyCode') }}</span>
                    </button>
                  </div>
                </div>
                <pre class="code-block overflow-x-auto p-4 font-mono text-xs leading-relaxed"><code>{{ currentSnippet }}</code></pre>
              </div>
            </div>

            <!-- Sticky Drawer Footer -->
            <footer
              class="plaza-drawer-footer flex shrink-0 items-center justify-end gap-2.5 border-t border-dashed border-gray-200 px-6 py-3.5 dark:border-dark-700"
            >
              <button type="button" class="btn btn-secondary btn-sm" @click="$emit('close')">
                {{ t('common.close') }}
              </button>
              <RouterLink
                v-if="isAuthenticated"
                to="/keys"
                class="btn btn-primary btn-sm"
                @click="$emit('close')"
              >
                {{ t('modelPlaza.modal.goCreateKey') }}
              </RouterLink>
            </footer>
          </aside>
        </Transition>
      </div>
    </Transition>
  </Teleport>
</template>

<script setup lang="ts">
import { computed, onBeforeUnmount, onMounted, ref, watch } from 'vue'
import { useI18n } from 'vue-i18n'
import { RouterLink } from 'vue-router'
import Icon from '@/components/icons/Icon.vue'
import PlatformIcon from '@/components/common/PlatformIcon.vue'
import { useClipboard } from '@/composables/useClipboard'
import { useAppStore } from '@/stores/app'
import { useAuthStore } from '@/stores/auth'
import {
  BILLING_MODE_IMAGE,
  BILLING_MODE_TOKEN,
  BILLING_MODE_VIDEO,
  REASONING_EFFORT_LEVELS,
  type BillingMode
} from '@/constants/channel'
import { formatScaled, resolveIntervalPrices } from '@/utils/pricing'
import { hasPeakRate, formatPeakRateWindow, serverTimezoneLabel } from '@/utils/peak-rate'
import type { UserPricingInterval } from '@/api/channels'
import type { ModelPlazaGroup, PlazaModel, PlazaTimePricingPeriod } from '@/api/modelPlaza'
import type { GroupPlatform } from '@/types'

const props = defineProps<{
  model: PlazaModel | null
  group: ModelPlazaGroup | null
}>()

const emit = defineEmits<{
  close: []
}>()

const { t } = useI18n()
const { copyToClipboard } = useClipboard()
const appStore = useAppStore()
const authStore = useAuthStore()

const PER_MILLION = 1_000_000
const MIN_DECIMALS = 2

type SnippetTab = 'curl' | 'openai' | 'anthropic'
const activeSnippet = ref<SnippetTab>('curl')
const copiedId = ref(false)
const copiedCode = ref(false)
let idTimer: ReturnType<typeof setTimeout> | null = null
let codeTimer: ReturnType<typeof setTimeout> | null = null

const isAuthenticated = computed(() => authStore.isAuthenticated)
const isOpen = computed(() => Boolean(props.model && props.group))

const snippetTabs: Array<{ id: SnippetTab; label: string }> = [
  { id: 'curl', label: 'cURL' },
  { id: 'openai', label: 'OpenAI SDK' },
  { id: 'anthropic', label: 'Anthropic SDK' }
]

watch(
  () => props.model,
  (m) => {
    if (!m) return
    const p = (m.platform || props.group?.platform || '').toLowerCase()
    activeSnippet.value = p === 'anthropic' ? 'anthropic' : 'curl'
    copiedId.value = false
    copiedCode.value = false
  }
)

function handleKeydown(event: KeyboardEvent) {
  if (event.key === 'Escape' && isOpen.value) {
    emit('close')
  }
}

watch(
  isOpen,
  (open) => {
    if (typeof document === 'undefined') return
    document.body.style.overflow = open ? 'hidden' : ''
  },
  { immediate: true }
)

onMounted(() => {
  if (typeof window !== 'undefined') {
    window.addEventListener('keydown', handleKeydown)
  }
})

onBeforeUnmount(() => {
  if (typeof window !== 'undefined') {
    window.removeEventListener('keydown', handleKeydown)
  }
  if (typeof document !== 'undefined') {
    document.body.style.overflow = ''
  }
  if (idTimer) clearTimeout(idTimer)
  if (codeTimer) clearTimeout(codeTimer)
})

const billingMode = computed<BillingMode>(() =>
  ((props.model?.pricing?.billing_mode || BILLING_MODE_TOKEN) as BillingMode)
)

const isTokenBilling = computed(() => billingMode.value === BILLING_MODE_TOKEN)

const billingModeLabel = computed(() =>
  billingMode.value === BILLING_MODE_IMAGE
    ? t('modelPlaza.table.perImage')
    : t('modelPlaza.table.perRequest')
)

const perUnitSuffix = computed(() =>
  billingMode.value === BILLING_MODE_IMAGE
    ? t('modelPlaza.table.perUnitImage')
    : t('modelPlaza.table.perUnitRequest')
)

const effectiveRate = computed(() => {
  if (!props.group) return 1
  return props.group.user_rate_multiplier ?? props.group.rate_multiplier
})

const modelRate = computed(() => {
  if (billingMode.value === BILLING_MODE_VIDEO && props.group?.video_rate_independent === true) {
    return Math.max(0, props.group.video_rate_multiplier ?? 1)
  }
  if (billingMode.value === BILLING_MODE_IMAGE && props.group?.image_rate_independent === true) {
    return props.group.image_rate_multiplier ?? 1
  }
  return effectiveRate.value
})

const savingsPercent = computed(() => {
  if (modelRate.value <= 0 || modelRate.value >= 1) return 0
  return Math.round((1 - modelRate.value) * 100)
})

const peakWindow = computed(() => {
  if (!props.group || !hasPeakRate(props.group)) return ''
  return formatPeakRateWindow(
    props.group,
    serverTimezoneLabel(appStore.cachedPublicSettings?.server_utc_offset)
  )
})

const peakNote = computed(() => {
  if (!peakWindow.value || !props.group) return ''
  return t('modelPlaza.detail.peakNote', {
    window: peakWindow.value,
    multiplier: props.group.peak_rate_multiplier
  })
})

const reasoningEffortMultipliers = computed<Array<[string, number]>>(() => {
  const multipliers = props.model?.pricing?.reasoning_effort_multipliers
  return REASONING_EFFORT_LEVELS.flatMap((effort) => {
    const multiplier = multipliers?.[effort]
    return typeof multiplier === 'number' && Number.isFinite(multiplier) && multiplier > 0
      ? [[effort, multiplier] as [string, number]]
      : []
  })
})

const tokenIntervals = computed<UserPricingInterval[]>(() => {
  const m = props.model
  if (!m?.pricing?.intervals?.length) return []
  return [...m.pricing.intervals]
    .sort((a, b) => a.min_tokens - b.min_tokens)
    .map((iv) => resolveIntervalPrices(iv, m.pricing!))
})

const officialIntervals = computed<UserPricingInterval[]>(() => {
  return [...(props.model?.official_pricing?.intervals ?? [])].sort(
    (a, b) => a.min_tokens - b.min_tokens
  )
})

const requestIntervals = computed<UserPricingInterval[]>(() =>
  (props.model?.pricing?.intervals ?? []).filter((iv) => iv.per_request_price != null)
)

const timePeriods = computed<PlazaTimePricingPeriod[]>(() => props.model?.time_pricing?.periods ?? [])

const hasCacheWrite = computed(() => {
  const p = props.model?.pricing
  const o = props.model?.official_pricing
  return (
    p?.cache_write_price != null ||
    p?.cache_write_1h_price != null ||
    p?.cache_write_12h_price != null ||
    o?.cache_write_price != null ||
    o?.cache_write_1h_price != null ||
    o?.cache_write_12h_price != null
  )
})

const hasCacheRead = computed(() => {
  return props.model?.pricing?.cache_read_price != null || props.model?.official_pricing?.cache_read_price != null
})

function periodRate(period: PlazaTimePricingPeriod): number {
  return Math.round(effectiveRate.value * period.multiplier * 1000) / 1000
}

function paidPerMillion(value: number | null | undefined, period: PlazaTimePricingPeriod | null = null): string {
  if (value == null) return '-'
  const rate = period ? periodRate(period) : effectiveRate.value
  return formatScaled(value * rate, PER_MILLION, MIN_DECIMALS)
}

function officialPerMillion(value: number | null | undefined): string {
  if (value == null) return '-'
  return formatScaled(value, PER_MILLION, MIN_DECIMALS)
}

function paidRequestPrice(value: number | null | undefined): string {
  if (value == null) return '-'
  return formatScaled(value * modelRate.value, 1, MIN_DECIMALS)
}

function formatTimeWindow(p: PlazaTimePricingPeriod): string {
  const clock = (v: string) => v.replace(/^(\d{2}:\d{2}):00$/, '$1')
  return `${clock(p.start_time)}–${clock(p.end_time)}`
}

function formatTokenCount(n: number): string {
  if (n >= 1_000_000) return `${Math.round((n / 1_000_000) * 100) / 100}M`
  if (n >= 1_000) return `${Math.round((n / 1_000) * 100) / 100}K`
  return String(n)
}

function tierLabel(iv: UserPricingInterval): string {
  if (iv.tier_label) return iv.tier_label
  return iv.max_tokens == null ? `>${formatTokenCount(iv.min_tokens)}` : `≤${formatTokenCount(iv.max_tokens)}`
}

const baseUrl = computed(() => {
  if (typeof window !== 'undefined' && window.location?.origin) {
    return window.location.origin
  }
  return 'https://your-gateway.example.com'
})

const currentSnippet = computed(() => {
  const modelName = props.model?.name ?? ''
  const keyPlaceholder = t('modelPlaza.modal.apiKeyPlaceholder')
  const p = (props.model?.platform || props.group?.platform || '').toLowerCase()

  if (activeSnippet.value === 'anthropic') {
    return [
      'import Anthropic from "@anthropic-ai/sdk";',
      '',
      'const client = new Anthropic({',
      `  baseURL: "${baseUrl.value}",`,
      `  apiKey: "${keyPlaceholder}",`,
      '});',
      '',
      'const message = await client.messages.create({',
      `  model: "${modelName}",`,
      '  max_tokens: 1024,',
      '  messages: [{ role: "user", content: "Hello!" }],',
      '});'
    ].join('\n')
  }

  if (activeSnippet.value === 'openai') {
    return [
      'import OpenAI from "openai";',
      '',
      'const client = new OpenAI({',
      `  baseURL: "${baseUrl.value}/v1",`,
      `  apiKey: "${keyPlaceholder}",`,
      '});',
      '',
      'const response = await client.chat.completions.create({',
      `  model: "${modelName}",`,
      '  messages: [{ role: "user", content: "Hello!" }],',
      '});'
    ].join('\n')
  }

  if (p === 'anthropic') {
    return [
      `curl ${baseUrl.value}/v1/messages \\`,
      `  -H "x-api-key: ${keyPlaceholder}" \\`,
      '  -H "anthropic-version: 2023-06-01" \\',
      '  -H "content-type: application/json" \\',
      '  -d \'{',
      `    "model": "${modelName}",`,
      '    "max_tokens": 1024,',
      '    "messages": [{"role": "user", "content": "Hello!"}]',
      '  }\''
    ].join('\n')
  }

  return [
    `curl ${baseUrl.value}/v1/chat/completions \\`,
    `  -H "Authorization: Bearer ${keyPlaceholder}" \\`,
    '  -H "Content-Type: application/json" \\',
    '  -d \'{',
    `    "model": "${modelName}",`,
    '    "messages": [{"role": "user", "content": "Hello!"}]',
    '  }\''
  ].join('\n')
})

async function copyModelId() {
  if (!props.model) return
  await copyToClipboard(props.model.name)
  copiedId.value = true
  if (idTimer) clearTimeout(idTimer)
  idTimer = setTimeout(() => {
    copiedId.value = false
  }, 1600)
}

async function copySnippet() {
  await copyToClipboard(currentSnippet.value)
  copiedCode.value = true
  if (codeTimer) clearTimeout(codeTimer)
  codeTimer = setTimeout(() => {
    copiedCode.value = false
  }, 1600)
}
</script>

<style scoped>
.plaza-drawer-fade-enter-active,
.plaza-drawer-fade-leave-active {
  transition: opacity 200ms ease;
}

.plaza-drawer-fade-enter-from,
.plaza-drawer-fade-leave-to {
  opacity: 0;
}

.plaza-drawer-slide-enter-active,
.plaza-drawer-slide-leave-active {
  transition: transform 240ms cubic-bezier(0.16, 1, 0.3, 1);
}

.plaza-drawer-slide-enter-from,
.plaza-drawer-slide-leave-to {
  transform: translateX(100%);
}
</style>
