<template>
  <div class="plaza-card-grid grid grid-cols-1 gap-3 p-4 sm:grid-cols-2 xl:grid-cols-3">
    <article
      v-for="m in sortedModels"
      :key="`${m.platform}:${m.name}`"
      class="plaza-model-card group relative flex cursor-pointer flex-col justify-between gap-3 rounded-2xl border border-dashed border-gray-200 bg-gray-50/70 p-4 transition-colors hover:border-primary-400/60 dark:border-dark-700 dark:bg-dark-900/40"
      @click="$emit('inspect', m)"
    >
      <!-- Top: Model ID + Quick actions -->
      <div class="space-y-2">
        <div class="flex items-start justify-between gap-2">
          <div class="min-w-0 flex-1">
            <h3 class="plaza-model-name break-all font-mono text-[13px] font-semibold leading-snug text-gray-900 dark:text-white">
              {{ m.name }}
            </h3>
          </div>
          <div class="flex shrink-0 items-center gap-1" @click.stop>
            <button
              type="button"
              class="plaza-card-icon-btn inline-flex h-7 w-7 items-center justify-center rounded-md text-gray-500 transition-colors hover:bg-gray-200/70 hover:text-gray-900 dark:text-dark-300 dark:hover:bg-dark-700 dark:hover:text-white"
              :title="t('modelPlaza.table.copyModelId', { model: m.name })"
              :aria-label="t('modelPlaza.table.copyModelId', { model: m.name })"
              @click="handleCopy(m.name)"
            >
              <Icon :name="copiedModel === m.name ? 'check' : 'copy'" size="sm" aria-hidden="true" />
            </button>
            <button
              type="button"
              class="plaza-card-icon-btn inline-flex h-7 w-7 items-center justify-center rounded-md text-gray-500 transition-colors hover:bg-gray-200/70 hover:text-gray-900 dark:text-dark-300 dark:hover:bg-dark-700 dark:hover:text-white"
              :title="t('modelPlaza.actions.quickConnect')"
              :aria-label="t('modelPlaza.actions.quickConnect')"
              @click="$emit('inspect', m)"
            >
              <Icon name="terminal" size="sm" aria-hidden="true" />
            </button>
          </div>
        </div>

        <!-- Compact capability / pricing badges -->
        <div class="flex flex-wrap items-center gap-1.5">
          <span
            v-if="savingsPercent(m) > 0"
            class="plaza-chip-save inline-flex items-center rounded-md px-1.5 py-0.5 text-[11px] font-medium tabular-nums"
          >
            {{ t('modelPlaza.summary.savePercent', { percent: savingsPercent(m) }) }}
          </span>
          <span
            v-else
            class="plaza-chip-neutral inline-flex items-center rounded-md px-1.5 py-0.5 font-mono text-[11px] font-medium tabular-nums"
          >
            {{ modelRate(m) }}x
          </span>
          <span
            v-if="billingMode(m) !== BILLING_MODE_TOKEN"
            class="plaza-chip-neutral inline-flex items-center rounded-md px-1.5 py-0.5 text-[11px] font-medium"
          >
            {{ billingModeLabel(m) }}
          </span>
          <span
            v-if="tokenIntervals(m).length > 1"
            class="plaza-chip-neutral inline-flex items-center rounded-md px-1.5 py-0.5 text-[11px] font-medium"
          >
            {{ t('modelPlaza.modal.tiersCount', { count: tokenIntervals(m).length }) }}
          </span>
          <span
            v-if="(m.time_pricing?.periods?.length ?? 0) > 0"
            class="plaza-chip-accent inline-flex items-center rounded-md px-1.5 py-0.5 text-[11px] font-medium"
          >
            {{ t('modelPlaza.modal.timePricingCount', { count: m.time_pricing!.periods.length }) }}
          </span>
          <span
            v-for="([effort, multiplier]) in reasoningEffortMultipliers(m)"
            :key="effort"
            class="plaza-chip-amber inline-flex items-center rounded-md px-1.5 py-0.5 text-[11px] font-medium"
          >
            {{ t('modelPlaza.table.reasoningMultiplierBadge', { effort, multiplier }) }}
          </span>
        </div>
      </div>

      <!-- Pricing Block -->
      <div class="plaza-card-pricing space-y-2 rounded-xl border border-gray-200/70 bg-white px-3 py-2.5 tabular-nums dark:border-dark-700/80 dark:bg-dark-800/80">
        <!-- Token billing -->
        <template v-if="billingMode(m) === BILLING_MODE_TOKEN">
          <div class="grid grid-cols-2 gap-3">
            <div class="min-w-0">
              <div class="text-[11px] text-gray-500 dark:text-dark-400">
                {{ t('modelPlaza.table.input') }}
                <span class="opacity-70">/ 1M</span>
              </div>
              <div class="mt-0.5 flex items-baseline gap-1.5">
                <span class="font-mono text-sm font-semibold text-gray-900 dark:text-white">
                  {{ displayInputPaid(m) }}
                </span>
                <span
                  v-if="showOfficialStrike(firstInputChannelPrice(m), firstInputOfficialPrice(m))"
                  class="font-mono text-[11px] text-gray-400 line-through dark:text-dark-500"
                >
                  {{ officialPerMillion(firstInputOfficialPrice(m)) }}
                </span>
              </div>
            </div>
            <div class="min-w-0 border-l border-dashed border-gray-200 pl-3 dark:border-dark-700">
              <div class="text-[11px] text-gray-500 dark:text-dark-400">
                {{ t('modelPlaza.table.output') }}
                <span class="opacity-70">/ 1M</span>
              </div>
              <div class="mt-0.5 flex items-baseline gap-1.5">
                <span class="font-mono text-sm font-semibold text-gray-900 dark:text-white">
                  {{ displayOutputPaid(m) }}
                </span>
                <span
                  v-if="showOfficialStrike(firstOutputChannelPrice(m), firstOutputOfficialPrice(m))"
                  class="font-mono text-[11px] text-gray-400 line-through dark:text-dark-500"
                >
                  {{ officialPerMillion(firstOutputOfficialPrice(m)) }}
                </span>
              </div>
            </div>
          </div>

          <div
            v-if="cacheSummary(m)"
            class="flex flex-wrap items-center gap-x-3 gap-y-0.5 border-t border-dashed border-gray-200 pt-1.5 font-mono text-[11px] text-gray-500 dark:border-dark-700 dark:text-dark-400"
          >
            <span class="font-sans">{{ t('modelPlaza.table.cache') }}</span>
            <span v-if="cacheSummary(m)?.write">
              {{ t('modelPlaza.table.cacheWriteShort') }} {{ cacheSummary(m)?.write }}
            </span>
            <span v-if="cacheSummary(m)?.read">
              {{ t('modelPlaza.table.cacheReadShort') }} {{ cacheSummary(m)?.read }}
            </span>
          </div>
        </template>

        <!-- Per-request / Image / Video billing -->
        <template v-else>
          <div class="flex items-baseline justify-between gap-2">
            <span class="text-[11px] text-gray-500 dark:text-dark-400">{{ billingModeLabel(m) }}</span>
            <span class="font-mono text-sm font-semibold text-gray-900 dark:text-white">
              {{ displayNonTokenPrice(m) }}
            </span>
          </div>
        </template>
      </div>
    </article>
  </div>
</template>

<script setup lang="ts">
import { computed, onBeforeUnmount, ref } from 'vue'
import { useI18n } from 'vue-i18n'
import Icon from '@/components/icons/Icon.vue'
import { useClipboard } from '@/composables/useClipboard'
import {
  BILLING_MODE_IMAGE,
  BILLING_MODE_TOKEN,
  BILLING_MODE_VIDEO,
  REASONING_EFFORT_LEVELS,
  type BillingMode
} from '@/constants/channel'
import type { UserPricingInterval } from '@/api/channels'
import type { PlazaModel } from '@/api/modelPlaza'
import { formatScaled, resolveIntervalPrices } from '@/utils/pricing'

const props = defineProps<{
  models: PlazaModel[]
  rateMultiplier: number
  userRateMultiplier?: number | null
  imageRateIndependent?: boolean
  imageRateMultiplier?: number | null
  videoRateIndependent?: boolean
  videoRateMultiplier?: number | null
}>()

defineEmits<{
  inspect: [model: PlazaModel]
}>()

const { t } = useI18n()
const { copyToClipboard } = useClipboard()

const PER_MILLION = 1_000_000
const MIN_DECIMALS = 2

const copiedModel = ref<string | null>(null)
let copyTimer: ReturnType<typeof setTimeout> | null = null

async function handleCopy(name: string) {
  await copyToClipboard(name)
  copiedModel.value = name
  if (copyTimer) clearTimeout(copyTimer)
  copyTimer = setTimeout(() => {
    copiedModel.value = null
  }, 1600)
}

onBeforeUnmount(() => {
  if (copyTimer) clearTimeout(copyTimer)
})

const effectiveRate = computed(() => props.userRateMultiplier ?? props.rateMultiplier)

function billingMode(m: PlazaModel): BillingMode {
  return (m.pricing?.billing_mode || BILLING_MODE_TOKEN) as BillingMode
}

function billingModeLabel(m: PlazaModel): string {
  return billingMode(m) === BILLING_MODE_IMAGE
    ? t('modelPlaza.table.perImage')
    : t('modelPlaza.table.perRequest')
}

const sortedModels = computed(() => {
  return [...props.models].sort((a, b) => {
    const ta = billingMode(a) === BILLING_MODE_TOKEN
    const tb = billingMode(b) === BILLING_MODE_TOKEN
    if (ta !== tb) return ta ? -1 : 1
    const pa = a.official_pricing?.output_price ?? null
    const pb = b.official_pricing?.output_price ?? null
    if (pa != null && pb != null && pa !== pb) return pb - pa
    if (pa != null && pb == null) return -1
    if (pa == null && pb != null) return 1
    return b.name.localeCompare(a.name)
  })
})

function modelRate(m: PlazaModel): number {
  if (billingMode(m) === BILLING_MODE_VIDEO && props.videoRateIndependent === true) {
    return Math.max(0, props.videoRateMultiplier ?? 1)
  }
  if (billingMode(m) === BILLING_MODE_IMAGE && props.imageRateIndependent === true) {
    return props.imageRateMultiplier ?? 1
  }
  return effectiveRate.value
}

function savingsPercent(m: PlazaModel): number {
  const rate = modelRate(m)
  if (rate <= 0 || rate >= 1) return 0
  return Math.round((1 - rate) * 100)
}

function tokenIntervals(m: PlazaModel): UserPricingInterval[] {
  const list = [...(m.pricing?.intervals ?? [])].sort((a, b) => a.min_tokens - b.min_tokens)
  return m.pricing ? list.map((iv) => resolveIntervalPrices(iv, m.pricing!)) : []
}

function paidPerMillion(value: number | null | undefined): string {
  if (value == null) return '-'
  return formatScaled(value * effectiveRate.value, PER_MILLION, MIN_DECIMALS)
}

function officialPerMillion(value: number | null | undefined): string {
  if (value == null) return '-'
  return formatScaled(value, PER_MILLION, MIN_DECIMALS)
}

function officialIntervals(m: PlazaModel): UserPricingInterval[] {
  return [...(m.official_pricing?.intervals ?? [])].sort((a, b) => a.min_tokens - b.min_tokens)
}

function firstInputChannelPrice(m: PlazaModel): number | null | undefined {
  const ivs = tokenIntervals(m)
  return ivs.length > 0 ? ivs[0].input_price : m.pricing?.input_price
}

function firstOutputChannelPrice(m: PlazaModel): number | null | undefined {
  const ivs = tokenIntervals(m)
  return ivs.length > 0 ? ivs[0].output_price : m.pricing?.output_price
}

function firstInputOfficialPrice(m: PlazaModel): number | null | undefined {
  const ivs = officialIntervals(m)
  return ivs.length > 0 ? ivs[0].input_price : m.official_pricing?.input_price
}

function firstOutputOfficialPrice(m: PlazaModel): number | null | undefined {
  const ivs = officialIntervals(m)
  return ivs.length > 0 ? ivs[0].output_price : m.official_pricing?.output_price
}

function displayInputPaid(m: PlazaModel): string {
  return paidPerMillion(firstInputChannelPrice(m))
}

function displayOutputPaid(m: PlazaModel): string {
  return paidPerMillion(firstOutputChannelPrice(m))
}

function showOfficialStrike(
  channelPrice: number | null | undefined,
  officialPrice: number | null | undefined
): boolean {
  if (channelPrice == null || officialPrice == null) return false
  const paid = channelPrice * effectiveRate.value
  return Math.abs(paid - officialPrice) > 1e-12
}

function cacheSummary(m: PlazaModel): { write: string | null; read: string | null } | null {
  const ivs = tokenIntervals(m)
  const src = ivs.length > 0 ? ivs[0] : m.pricing
  if (!src) return null
  const writeRaw = src.cache_write_price ?? src.cache_write_1h_price ?? src.cache_write_12h_price
  const readRaw = src.cache_read_price
  if (writeRaw == null && readRaw == null) return null
  return {
    write: writeRaw != null ? paidPerMillion(writeRaw) : null,
    read: readRaw != null ? paidPerMillion(readRaw) : null
  }
}

function displayNonTokenPrice(m: PlazaModel): string {
  const suffix =
    billingMode(m) === BILLING_MODE_IMAGE
      ? t('modelPlaza.table.perUnitImage')
      : t('modelPlaza.table.perUnitRequest')
  const reqIntervals = (m.pricing?.intervals ?? []).filter((iv) => iv.per_request_price != null)
  const rate = modelRate(m)
  if (reqIntervals.length > 0) {
    const prices = reqIntervals.map((iv) => (iv.per_request_price ?? 0) * rate)
    const min = Math.min(...prices)
    const max = Math.max(...prices)
    if (Math.abs(min - max) < 1e-12) {
      return `${formatScaled(min, 1, MIN_DECIMALS)} ${suffix}`
    }
    return `${formatScaled(min, 1, MIN_DECIMALS)}–${formatScaled(max, 1, MIN_DECIMALS)} ${suffix}`
  }
  if (m.pricing?.per_request_price != null) {
    return `${formatScaled(m.pricing.per_request_price * rate, 1, MIN_DECIMALS)} ${suffix}`
  }
  return t('modelPlaza.detail.noPricing')
}

function reasoningEffortMultipliers(m: PlazaModel): Array<[string, number]> {
  const multipliers = m.pricing?.reasoning_effort_multipliers
  return REASONING_EFFORT_LEVELS.flatMap((effort) => {
    const multiplier = multipliers?.[effort]
    return typeof multiplier === 'number' && Number.isFinite(multiplier) && multiplier > 0
      ? [[effort, multiplier] as [string, number]]
      : []
  })
}
</script>
