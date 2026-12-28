<template>
  <div class="card overflow-hidden">
    <!-- Header -->
    <div class="flex flex-wrap items-center justify-between gap-3 border-b border-gray-200 px-5 py-4 dark:border-dark-700">
      <div>
        <h2 class="text-base font-semibold text-gray-900 dark:text-white">
          {{ t('trafficOverview.flow.title') }}
        </h2>
        <p class="mt-0.5 text-xs text-gray-500 dark:text-gray-400">
          {{ t('trafficOverview.flow.subtitle') }}
        </p>
      </div>
      <div class="flex flex-wrap items-center gap-2">
        <!-- Top N Selector -->
        <div class="inline-flex items-center rounded-lg bg-gray-100 p-0.5 dark:bg-dark-800" role="group">
          <span class="px-2 text-[11px] text-gray-500 dark:text-gray-400">
            {{ t('trafficOverview.flow.topNLabel') }}
          </span>
          <button
            v-for="n in topNOptions"
            :key="n"
            type="button"
            class="rounded-md px-2 py-1 text-xs font-medium transition-colors"
            :class="topN === n
              ? 'bg-white text-primary-600 shadow-sm dark:bg-dark-700 dark:text-primary-400'
              : 'text-gray-600 hover:text-gray-900 dark:text-gray-400 dark:hover:text-gray-200'"
            @click="emit('update:topN', n)"
          >
            Top {{ n }}
          </button>
        </div>

        <!-- Metric Selector -->
        <div class="inline-flex rounded-lg bg-gray-100 p-0.5 dark:bg-dark-800" role="group">
          <button
            v-for="m in metrics"
            :key="m"
            type="button"
            class="rounded-md px-2.5 py-1 text-xs font-medium transition-colors"
            :class="metric === m
              ? 'bg-white text-primary-600 shadow-sm dark:bg-dark-700 dark:text-primary-400'
              : 'text-gray-600 hover:text-gray-900 dark:text-gray-400 dark:hover:text-gray-200'"
            @click="emit('update:metric', m)"
          >
            {{ t(`trafficOverview.flow.metrics.${m}`) }}
          </button>
        </div>

        <button
          v-if="selection"
          type="button"
          class="btn btn-secondary btn-sm text-xs"
          @click="selection = null"
        >
          {{ t('trafficOverview.flow.clearSelection') }}
        </button>
      </div>
    </div>

    <!-- Selection Focus Banner -->
    <div
      v-if="selection && selectedSummary"
      class="flex flex-wrap items-center justify-between gap-2 border-b border-primary-100 bg-primary-50/70 px-5 py-2.5 text-xs dark:border-primary-900/40 dark:bg-primary-950/30"
    >
      <div class="font-medium text-primary-800 dark:text-primary-200">
        <template v-if="isOtherSelected">
          {{
            t('trafficOverview.flow.otherBucketBanner', {
              name: selectedSummary.name,
              paths: selectedSummary.pathCount,
              revenue: formatUsd(selectedSummary.actualCost),
              requests: selectedSummary.requests.toLocaleString(),
            })
          }}
        </template>
        <template v-else>
          {{
            t('trafficOverview.flow.selectedBanner', {
              name: selectedSummary.name,
              paths: selectedSummary.pathCount,
              revenue: formatUsd(selectedSummary.actualCost),
              cost: formatUsd(selectedSummary.accountCost),
              requests: selectedSummary.requests.toLocaleString(),
            })
          }}
        </template>
      </div>
      <div v-if="!isOtherSelected" class="flex items-center gap-2">
        <button
          v-if="selection.type === 'user' || selection.type === 'account'"
          type="button"
          class="rounded-md bg-white px-2.5 py-1 font-medium text-primary-700 shadow-sm ring-1 ring-primary-200 hover:bg-primary-50 dark:bg-dark-800 dark:text-primary-300 dark:ring-primary-800"
          @click="emitInspectSelected"
        >
          {{ t('trafficOverview.flow.inspectSelected') }}
        </button>
        <button
          type="button"
          class="rounded-md bg-primary-600 px-2.5 py-1 font-medium text-white shadow-sm hover:bg-primary-700"
          @click="emitViewLogsSelected"
        >
          {{ t('trafficOverview.flow.viewUsageLogs') }}
        </button>
      </div>
    </div>

    <!-- Empty / Loading State -->
    <div v-if="loading" class="flex h-72 items-center justify-center text-sm text-gray-500 dark:text-gray-400">
      {{ t('common.loading') }}
    </div>
    <div
      v-else-if="!hasFlowData"
      class="flex h-64 items-center justify-center text-sm text-gray-500 dark:text-gray-400"
    >
      {{ t('trafficOverview.flow.empty') }}
    </div>

    <!-- Interactive 3-Column SVG Sankey -->
    <div v-else class="relative overflow-x-auto px-4 py-4">
      <div class="min-w-[820px]">
        <!-- Column Headers -->
        <div class="mb-2 grid grid-cols-3 text-xs font-semibold uppercase tracking-wide text-gray-500 dark:text-gray-400">
          <div class="pl-2">
            {{ t('trafficOverview.flow.colUsers') }}
            ({{ visibleUserCount }}<span v-if="flow.other_users_count">&nbsp;{{ t('trafficOverview.flow.otherSuffix', { count: flow.other_users_count }) }}</span>)
          </div>
          <div class="text-center">{{ t('trafficOverview.flow.colGroups') }} ({{ flow.groups.length }})</div>
          <div class="pr-2 text-right">
            {{ t('trafficOverview.flow.colAccounts') }}
            ({{ visibleAccountCount }}<span v-if="flow.other_accounts_count">&nbsp;{{ t('trafficOverview.flow.otherSuffix', { count: flow.other_accounts_count }) }}</span>)
          </div>
        </div>

        <svg
          :viewBox="`0 0 ${svgWidth} ${svgHeight}`"
          class="w-full select-none overflow-visible"
          :style="{ height: `${svgHeight}px` }"
        >
          <!-- Ribbons: User -> Group -->
          <g>
            <path
              v-for="edge in ugRibbons"
              :key="`ug-${edge.key}`"
              :d="edge.d"
              fill="none"
              :stroke="edge.color"
              :stroke-width="edge.thickness"
              :stroke-opacity="edge.opacity"
              class="cursor-pointer transition-opacity duration-150"
              @mouseenter="showTooltip($event, edge.tooltip)"
              @mousemove="moveTooltip($event)"
              @mouseleave="hideTooltip"
              @click="toggleSelection('user', edge.userId)"
            />
          </g>

          <!-- Ribbons: Group -> Account -->
          <g>
            <path
              v-for="edge in gaRibbons"
              :key="`ga-${edge.key}`"
              :d="edge.d"
              fill="none"
              :stroke="edge.color"
              :stroke-width="edge.thickness"
              :stroke-opacity="edge.opacity"
              class="cursor-pointer transition-opacity duration-150"
              @mouseenter="showTooltip($event, edge.tooltip)"
              @mousemove="moveTooltip($event)"
              @mouseleave="hideTooltip"
              @click="toggleSelection('account', edge.accountId)"
            />
          </g>

          <!-- Column 1: User Nodes -->
          <g v-for="node in userNodes" :key="`u-${node.id}`">
            <g
              class="cursor-pointer"
              :opacity="node.dimmed ? 0.28 : 1"
              @click="toggleSelection('user', node.id)"
              @mouseenter="showTooltip($event, node.tooltip)"
              @mousemove="moveTooltip($event)"
              @mouseleave="hideTooltip"
            >
              <rect
                :x="node.x"
                :y="node.y"
                :width="nodeWidth"
                :height="node.h"
                rx="8"
                :stroke-dasharray="node.isOther ? '4 3' : undefined"
                :class="[
                  node.isOther
                    ? 'fill-slate-50 stroke-slate-300 dark:fill-dark-800/70 dark:stroke-slate-600'
                    : 'fill-white stroke-gray-200 dark:fill-dark-800 dark:stroke-dark-600',
                  node.selected ? '!stroke-blue-500 stroke-2' : '',
                ]"
              />
              <rect
                :x="node.x"
                :y="node.y"
                width="4"
                :height="node.h"
                rx="2"
                :fill="node.accent"
              />
              <text
                :x="node.x + 12"
                :y="node.y + Math.min(18, node.h / 2 + 4)"
                class="text-[12px] font-semibold"
                :class="node.isOther ? 'fill-slate-600 dark:fill-slate-300' : 'fill-gray-900 dark:fill-gray-100'"
              >
                {{ truncate(node.label, 20) }}
              </text>
              <text
                v-if="node.h >= 34"
                :x="node.x + 12"
                :y="node.y + 33"
                class="fill-gray-500 text-[11px] dark:fill-gray-400"
              >
                {{ node.metricText }} · {{ node.sharePct }}%
              </text>
            </g>
          </g>

          <!-- Column 2: Group Nodes -->
          <g v-for="node in groupNodes" :key="`g-${node.id}`">
            <g
              class="cursor-pointer"
              :opacity="node.dimmed ? 0.28 : 1"
              @click="toggleSelection('group', node.id)"
              @mouseenter="showTooltip($event, node.tooltip)"
              @mousemove="moveTooltip($event)"
              @mouseleave="hideTooltip"
            >
              <rect
                :x="node.x"
                :y="node.y"
                :width="nodeWidth"
                :height="node.h"
                rx="8"
                class="fill-white stroke-gray-200 dark:fill-dark-800 dark:stroke-dark-600"
                :class="node.selected ? '!stroke-indigo-500 stroke-2' : ''"
              />
              <rect
                :x="node.x"
                :y="node.y"
                width="4"
                :height="node.h"
                rx="2"
                fill="#6366f1"
              />
              <text
                :x="node.x + 12"
                :y="node.y + Math.min(18, node.h / 2 + 4)"
                class="fill-gray-900 text-[12px] font-semibold dark:fill-gray-100"
              >
                {{ truncate(node.label, 20) }}
              </text>
              <text
                v-if="node.h >= 34"
                :x="node.x + 12"
                :y="node.y + 33"
                class="fill-gray-500 text-[11px] dark:fill-gray-400"
              >
                {{ node.metricText }} · {{ node.subLabel }}
              </text>
            </g>
          </g>

          <!-- Column 3: Account Nodes -->
          <g v-for="node in accountNodes" :key="`a-${node.id}`">
            <g
              class="cursor-pointer"
              :opacity="node.dimmed ? 0.28 : 1"
              @click="toggleSelection('account', node.id)"
              @mouseenter="showTooltip($event, node.tooltip)"
              @mousemove="moveTooltip($event)"
              @mouseleave="hideTooltip"
            >
              <rect
                :x="node.x"
                :y="node.y"
                :width="nodeWidth"
                :height="node.h"
                rx="8"
                :stroke-dasharray="node.isOther ? '4 3' : undefined"
                :class="[
                  node.isOther
                    ? 'fill-slate-50 stroke-slate-300 dark:fill-dark-800/70 dark:stroke-slate-600'
                    : 'fill-white stroke-gray-200 dark:fill-dark-800 dark:stroke-dark-600',
                  node.selected ? '!stroke-emerald-500 stroke-2' : '',
                ]"
              />
              <rect
                :x="node.x + nodeWidth - 4"
                :y="node.y"
                width="4"
                :height="node.h"
                rx="2"
                :fill="node.accent"
              />
              <circle
                v-if="!node.isOther"
                :cx="node.x + 13"
                :cy="node.y + Math.min(14, node.h / 2)"
                r="4"
                :fill="node.healthColor"
              />
              <text
                :x="node.isOther ? node.x + 12 : node.x + 23"
                :y="node.y + Math.min(18, node.h / 2 + 4)"
                class="text-[12px] font-semibold"
                :class="node.isOther ? 'fill-slate-600 dark:fill-slate-300' : 'fill-gray-900 dark:fill-gray-100'"
              >
                {{ truncate(node.label, 18) }}
              </text>
              <text
                v-if="node.h >= 34"
                :x="node.isOther ? node.x + 12 : node.x + 23"
                :y="node.y + 33"
                class="fill-gray-500 text-[11px] dark:fill-gray-400"
              >
                {{ node.metricText }} · {{ node.sharePct }}%
              </text>
            </g>
          </g>
        </svg>
      </div>

      <!-- Floating Tooltip -->
      <div
        v-if="tooltip.visible"
        class="pointer-events-none fixed z-50 max-w-xs rounded-lg border border-gray-200 bg-white/95 px-3 py-2 text-xs shadow-lg backdrop-blur dark:border-dark-600 dark:bg-dark-900/95"
        :style="{ left: `${tooltip.x + 14}px`, top: `${tooltip.y + 14}px` }"
      >
        <div class="font-semibold text-gray-900 dark:text-white">{{ tooltip.title }}</div>
        <div v-for="(line, i) in tooltip.lines" :key="i" class="mt-0.5 text-gray-600 dark:text-gray-300">
          {{ line }}
        </div>
      </div>
    </div>
  </div>
</template>

<script setup lang="ts">
import { computed, reactive, ref, watch } from 'vue'
import { useI18n } from 'vue-i18n'
import type {
  TrafficFlowGraph,
  TrafficMetricKey,
  AccountHealthStatus,
} from '@/types/traffic'

interface FlowSelection {
  type: 'user' | 'group' | 'account'
  id: number
}

interface TooltipData {
  title: string
  lines: string[]
}

const props = withDefaults(
  defineProps<{
    flow: TrafficFlowGraph
    metric: TrafficMetricKey
    topN?: number
    loading?: boolean
  }>(),
  {
    topN: 8,
    loading: false,
  },
)

const emit = defineEmits<{
  'update:metric': [value: TrafficMetricKey]
  'update:topN': [value: number]
  inspectUser: [userId: number]
  inspectAccount: [accountId: number]
  viewLogs: [query: { user_id?: number; group_id?: number; account_id?: number }]
}>()

const { t } = useI18n()
const metrics: TrafficMetricKey[] = ['actual_cost', 'account_cost', 'requests', 'tokens']
const topNOptions = [5, 8, 12]
const selection = ref<FlowSelection | null>(null)

watch(
  () => props.flow,
  () => {
    if (!selection.value) return
    const sel = selection.value
    const exists =
      (sel.type === 'user' && props.flow.users.some((u) => u.id === sel.id))
      || (sel.type === 'group' && props.flow.groups.some((g) => g.id === sel.id))
      || (sel.type === 'account' && props.flow.accounts.some((a) => a.id === sel.id))
    if (!exists) selection.value = null
  },
)

const svgWidth = 1040
const nodeWidth = 196
const colX = {
  user: 8,
  group: (svgWidth - nodeWidth) / 2,
  account: svgWidth - nodeWidth - 8,
}
const nodeGap = 10
const minNodeHeight = 44
const topPad = 8
const bottomPad = 12

const palette = ['#3b82f6', '#06b6d4', '#8b5cf6', '#10b981', '#f59e0b', '#ec4899', '#6366f1', '#14b8a6']

function metricValue(item: {
  actual_cost: number
  account_cost: number
  requests: number
  tokens: number
}): number {
  switch (props.metric) {
    case 'actual_cost':
      return item.actual_cost
    case 'account_cost':
      return item.account_cost
    case 'requests':
      return item.requests
    case 'tokens':
      return item.tokens
  }
}

function formatUsd(val: number): string {
  return `$${val.toFixed(val >= 10 ? 2 : 3)}`
}

function formatCompact(val: number): string {
  if (val >= 1_000_000) return `${(val / 1_000_000).toFixed(2)}M`
  if (val >= 1_000) return `${(val / 1_000).toFixed(1)}K`
  return String(Math.round(val))
}

function formatMetric(val: number): string {
  if (props.metric === 'actual_cost' || props.metric === 'account_cost') {
    return formatUsd(val)
  }
  if (props.metric === 'tokens') return `${formatCompact(val)} tok`
  return `${val.toLocaleString()} req`
}

function truncate(text: string, max: number): string {
  if (!text) return '-'
  return text.length > max ? `${text.slice(0, max - 1)}…` : text
}

function healthDotColor(status: AccountHealthStatus): string {
  switch (status) {
    case 'healthy':
      return '#10b981'
    case 'rate_limited':
    case 'overloaded':
    case 'temp_unschedulable':
      return '#f59e0b'
    case 'error':
      return '#ef4444'
    default:
      return '#9ca3af'
  }
}

const visibleUserCount = computed(() => props.flow.users.filter((u) => !u.is_other && u.id > 0).length)
const visibleAccountCount = computed(() => props.flow.accounts.filter((a) => !a.is_other && a.id > 0).length)

const hasFlowData = computed(
  () => props.flow.users.length > 0 && props.flow.accounts.length > 0 && props.flow.paths.length > 0,
)

const isOtherSelected = computed(() => selection.value !== null && selection.value.id < 0)

const activePaths = computed(() => {
  if (!selection.value) return props.flow.paths
  const sel = selection.value
  return props.flow.paths.filter((p) => {
    if (sel.type === 'user') return p.user_id === sel.id
    if (sel.type === 'group') return p.group_id === sel.id
    return p.account_id === sel.id
  })
})

const highlightedUserIds = computed(() => new Set(activePaths.value.map((p) => p.user_id)))
const highlightedGroupIds = computed(() => new Set(activePaths.value.map((p) => p.group_id)))
const highlightedAccountIds = computed(() => new Set(activePaths.value.map((p) => p.account_id)))
const highlightedUG = computed(() => new Set(activePaths.value.map((p) => `${p.user_id}:${p.group_id}`)))
const highlightedGA = computed(() => new Set(activePaths.value.map((p) => `${p.group_id}:${p.account_id}`)))

const maxRows = computed(() =>
  Math.max(props.flow.users.length, props.flow.groups.length, props.flow.accounts.length, 1),
)

const svgHeight = computed(() => {
  const target = Math.max(320, maxRows.value * (minNodeHeight + nodeGap) + topPad + bottomPad)
  return Math.min(760, target)
})

function layoutColumn<T extends { id: number; actual_cost: number; account_cost: number; requests: number; tokens: number }>(
  items: T[],
): Map<number, { y: number; h: number; val: number; sharePct: string }> {
  const usable = svgHeight.value - topPad - bottomPad - Math.max(0, items.length - 1) * nodeGap
  const total = items.reduce((acc, it) => acc + Math.max(metricValue(it), 0.0001), 0)
  const rawHeights = items.map((it) => {
    const ratio = total > 0 ? Math.max(metricValue(it), 0.0001) / total : 1 / Math.max(items.length, 1)
    return Math.max(minNodeHeight, ratio * usable)
  })
  const sumRaw = rawHeights.reduce((a, b) => a + b, 0)
  const scale = sumRaw > usable && sumRaw > 0 ? usable / sumRaw : 1
  const totalHeight = sumRaw * scale + Math.max(0, items.length - 1) * nodeGap
  let y = topPad + Math.max(0, (svgHeight.value - topPad - bottomPad - totalHeight) / 2)

  const map = new Map<number, { y: number; h: number; val: number; sharePct: string }>()
  items.forEach((it, idx) => {
    const h = Math.max(26, rawHeights[idx] * scale)
    const val = metricValue(it)
    const sharePct = total > 0 ? ((val / total) * 100).toFixed(1) : '0.0'
    map.set(it.id, { y, h, val, sharePct })
    y += h + nodeGap
  })
  return map
}

const userLayout = computed(() => layoutColumn(props.flow.users))
const groupLayout = computed(() => layoutColumn(props.flow.groups))
const accountLayout = computed(() => layoutColumn(props.flow.accounts))

const userNodes = computed(() =>
  props.flow.users.map((u, idx) => {
    const pos = userLayout.value.get(u.id)!
    const isOther = Boolean(u.is_other || u.id < 0)
    const label = u.username || u.email || `#${u.id}`
    const profit = u.actual_cost - u.account_cost
    return {
      id: u.id,
      isOther,
      x: colX.user,
      y: pos.y,
      h: pos.h,
      label,
      metricText: formatMetric(pos.val),
      sharePct: pos.sharePct,
      accent: isOther ? '#94a3b8' : palette[idx % palette.length],
      selected: selection.value?.type === 'user' && selection.value.id === u.id,
      dimmed: selection.value !== null && !highlightedUserIds.value.has(u.id),
      tooltip: {
        title: `${label}${u.email && u.username ? ` (${u.email})` : ''}`,
        lines: [
          `实收 ${formatUsd(u.actual_cost)} · 成本 ${formatUsd(u.account_cost)} · 毛利 ${formatUsd(profit)}`,
          `请求 ${u.requests.toLocaleString()} · Token ${formatCompact(u.tokens)}`,
        ],
      },
    }
  }),
)

const groupNodes = computed(() =>
  props.flow.groups.map((g) => {
    const pos = groupLayout.value.get(g.id)!
    const profit = g.actual_cost - g.account_cost
    return {
      id: g.id,
      x: colX.group,
      y: pos.y,
      h: pos.h,
      label: g.name,
      subLabel: `${g.rate_multiplier}x`,
      metricText: formatMetric(pos.val),
      selected: selection.value?.type === 'group' && selection.value.id === g.id,
      dimmed: selection.value !== null && !highlightedGroupIds.value.has(g.id),
      tooltip: {
        title: `${g.name} (${g.platform || 'multi'} · ${g.rate_multiplier}x)`,
        lines: [
          `实收 ${formatUsd(g.actual_cost)} · 成本 ${formatUsd(g.account_cost)} · 毛利 ${formatUsd(profit)}`,
          `请求 ${g.requests.toLocaleString()} · Token ${formatCompact(g.tokens)}`,
        ],
      },
    }
  }),
)

const accountNodes = computed(() =>
  props.flow.accounts.map((a, idx) => {
    const pos = accountLayout.value.get(a.id)!
    const isOther = Boolean(a.is_other || a.id < 0)
    const profit = a.actual_cost - a.account_cost
    return {
      id: a.id,
      isOther,
      x: colX.account,
      y: pos.y,
      h: pos.h,
      label: a.name,
      metricText: formatMetric(pos.val),
      sharePct: pos.sharePct,
      accent: isOther ? '#94a3b8' : palette[(idx + 3) % palette.length],
      healthColor: healthDotColor(a.health_status),
      selected: selection.value?.type === 'account' && selection.value.id === a.id,
      dimmed: selection.value !== null && !highlightedAccountIds.value.has(a.id),
      tooltip: {
        title: isOther ? a.name : `${a.name} (${a.platform} · ${a.type})`,
        lines: [
          ...(isOther ? [] : [`状态：${t(`trafficOverview.health.${a.health_status}`)}`]),
          `实收 ${formatUsd(a.actual_cost)} · 成本 ${formatUsd(a.account_cost)} · 毛利 ${formatUsd(profit)}`,
          `请求 ${a.requests.toLocaleString()} · Token ${formatCompact(a.tokens)}`,
        ],
      },
    }
  }),
)

const userNameMap = computed(() => {
  const m = new Map<number, string>()
  props.flow.users.forEach((u) => m.set(u.id, u.username || u.email || `#${u.id}`))
  return m
})
const groupNameMap = computed(() => {
  const m = new Map<number, string>()
  props.flow.groups.forEach((g) => m.set(g.id, g.name))
  return m
})
const accountNameMap = computed(() => {
  const m = new Map<number, string>()
  props.flow.accounts.forEach((a) => m.set(a.id, a.name))
  return m
})

function buildCurve(x1: number, y1: number, x2: number, y2: number): string {
  const cx = (x1 + x2) / 2
  return `M ${x1} ${y1} C ${cx} ${y1}, ${cx} ${y2}, ${x2} ${y2}`
}

const ugRibbons = computed(() => {
  const maxVal = Math.max(...props.flow.user_group_links.map((l) => metricValue(l)), 0.0001)
  const srcOffset = new Map<number, number>()
  const dstOffset = new Map<number, number>()
  const userIndexMap = new Map<number, number>()
  props.flow.users.forEach((u, i) => userIndexMap.set(u.id, i))

  return [...props.flow.user_group_links]
    .sort((a, b) => metricValue(b) - metricValue(a))
    .map((link) => {
      const src = userLayout.value.get(link.user_id)
      const dst = groupLayout.value.get(link.group_id)
      if (!src || !dst) return null
      const val = metricValue(link)
      const thickness = Math.max(2, Math.min(22, (val / maxVal) * 20))
      const sy = src.y + Math.min(src.h - 4, 8 + (srcOffset.get(link.user_id) ?? 0))
      const dy = dst.y + Math.min(dst.h - 4, 8 + (dstOffset.get(link.group_id) ?? 0))
      srcOffset.set(link.user_id, (srcOffset.get(link.user_id) ?? 0) + Math.min(thickness, 8))
      dstOffset.set(link.group_id, (dstOffset.get(link.group_id) ?? 0) + Math.min(thickness, 6))

      const key = `${link.user_id}:${link.group_id}`
      const isActive = selection.value === null || highlightedUG.value.has(key)
      const color = link.user_id < 0
        ? '#94a3b8'
        : palette[(userIndexMap.get(link.user_id) ?? 0) % palette.length]
      return {
        key,
        userId: link.user_id,
        d: buildCurve(colX.user + nodeWidth, sy, colX.group, dy),
        thickness,
        color,
        opacity: selection.value === null ? 0.32 : isActive ? 0.72 : 0.06,
        tooltip: {
          title: `${userNameMap.value.get(link.user_id) || link.user_id} → ${groupNameMap.value.get(link.group_id) || link.group_id}`,
          lines: [
            `实收 ${formatUsd(link.actual_cost)} · 成本 ${formatUsd(link.account_cost)}`,
            `请求 ${link.requests.toLocaleString()} · Token ${formatCompact(link.tokens)}`,
          ],
        },
      }
    })
    .filter((item): item is NonNullable<typeof item> => item !== null)
})

const gaRibbons = computed(() => {
  const maxVal = Math.max(...props.flow.group_account_links.map((l) => metricValue(l)), 0.0001)
  const srcOffset = new Map<number, number>()
  const dstOffset = new Map<number, number>()
  const accIndexMap = new Map<number, number>()
  props.flow.accounts.forEach((a, i) => accIndexMap.set(a.id, i))

  return [...props.flow.group_account_links]
    .sort((a, b) => metricValue(b) - metricValue(a))
    .map((link) => {
      const src = groupLayout.value.get(link.group_id)
      const dst = accountLayout.value.get(link.account_id)
      if (!src || !dst) return null
      const val = metricValue(link)
      const thickness = Math.max(2, Math.min(22, (val / maxVal) * 20))
      const sy = src.y + Math.min(src.h - 4, 8 + (srcOffset.get(link.group_id) ?? 0))
      const dy = dst.y + Math.min(dst.h - 4, 8 + (dstOffset.get(link.account_id) ?? 0))
      srcOffset.set(link.group_id, (srcOffset.get(link.group_id) ?? 0) + Math.min(thickness, 6))
      dstOffset.set(link.account_id, (dstOffset.get(link.account_id) ?? 0) + Math.min(thickness, 8))

      const key = `${link.group_id}:${link.account_id}`
      const isActive = selection.value === null || highlightedGA.value.has(key)
      const color = link.account_id < 0
        ? '#94a3b8'
        : palette[((accIndexMap.get(link.account_id) ?? 0) + 3) % palette.length]
      return {
        key,
        accountId: link.account_id,
        d: buildCurve(colX.group + nodeWidth, sy, colX.account, dy),
        thickness,
        color,
        opacity: selection.value === null ? 0.32 : isActive ? 0.72 : 0.06,
        tooltip: {
          title: `${groupNameMap.value.get(link.group_id) || link.group_id} → ${accountNameMap.value.get(link.account_id) || link.account_id}`,
          lines: [
            `实收 ${formatUsd(link.actual_cost)} · 成本 ${formatUsd(link.account_cost)}`,
            `请求 ${link.requests.toLocaleString()} · Token ${formatCompact(link.tokens)}`,
          ],
        },
      }
    })
    .filter((item): item is NonNullable<typeof item> => item !== null)
})

const selectedSummary = computed(() => {
  if (!selection.value) return null
  const sel = selection.value
  let name = `#${sel.id}`
  if (sel.type === 'user') name = userNameMap.value.get(sel.id) || name
  if (sel.type === 'group') name = groupNameMap.value.get(sel.id) || name
  if (sel.type === 'account') name = accountNameMap.value.get(sel.id) || name
  const actualCost = activePaths.value.reduce((s, p) => s + p.actual_cost, 0)
  const accountCost = activePaths.value.reduce((s, p) => s + p.account_cost, 0)
  const requests = activePaths.value.reduce((s, p) => s + p.requests, 0)
  return { name, pathCount: activePaths.value.length, actualCost, accountCost, requests }
})

function toggleSelection(type: FlowSelection['type'], id: number) {
  if (selection.value && selection.value.type === type && selection.value.id === id) {
    selection.value = null
  } else {
    selection.value = { type, id }
  }
}

function emitInspectSelected() {
  if (!selection.value || selection.value.id < 0) return
  if (selection.value.type === 'user') emit('inspectUser', selection.value.id)
  if (selection.value.type === 'account') emit('inspectAccount', selection.value.id)
}

function emitViewLogsSelected() {
  if (!selection.value || selection.value.id < 0) return
  if (selection.value.type === 'user') emit('viewLogs', { user_id: selection.value.id })
  if (selection.value.type === 'group') emit('viewLogs', { group_id: selection.value.id })
  if (selection.value.type === 'account') emit('viewLogs', { account_id: selection.value.id })
}

const tooltip = reactive({
  visible: false,
  x: 0,
  y: 0,
  title: '',
  lines: [] as string[],
})

function showTooltip(e: MouseEvent, data: TooltipData) {
  tooltip.visible = true
  tooltip.x = e.clientX
  tooltip.y = e.clientY
  tooltip.title = data.title
  tooltip.lines = data.lines
}

function moveTooltip(e: MouseEvent) {
  tooltip.x = e.clientX
  tooltip.y = e.clientY
}

function hideTooltip() {
  tooltip.visible = false
}
</script>
