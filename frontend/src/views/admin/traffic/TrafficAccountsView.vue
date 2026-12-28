<template>
  <AppLayout>
    <div class="space-y-5">
      <TrafficFilterBar />

      <!-- Account KPI Strip -->
      <div v-if="overview" class="grid grid-cols-2 gap-4 lg:grid-cols-4">
        <div class="card p-4">
          <div class="text-xs font-medium text-gray-500 dark:text-gray-400">{{ t('trafficOverview.kpi.accountHealth') }}</div>
          <div class="mt-1.5 flex flex-wrap items-baseline gap-2">
            <span class="font-mono text-2xl font-bold text-gray-900 dark:text-white">
              {{ overview.summary.healthy_accounts }}/{{ overview.summary.total_accounts }}
            </span>
            <span
              v-if="overview.summary.warning_accounts > 0"
              class="rounded-full bg-rose-100 px-2 py-0.5 text-xs font-semibold text-rose-600 dark:bg-rose-900/40 dark:text-rose-300"
            >
              {{ overview.summary.warning_accounts }} 异常
            </span>
            <span
              v-if="(overview.summary.concentrated_accounts ?? 0) > 0"
              class="rounded-full bg-amber-100 px-2 py-0.5 text-xs font-semibold text-amber-700 dark:bg-amber-900/40 dark:text-amber-300"
            >
              {{ t('trafficOverview.kpi.concentratedHint', { count: overview.summary.concentrated_accounts }) }}
            </span>
          </div>
          <div class="mt-1 text-xs text-gray-500 dark:text-gray-400">
            {{
              t('trafficOverview.kpi.healthBreakdown', {
                healthy: overview.summary.healthy_accounts,
                warning: overview.summary.warning_accounts,
                idle: overview.summary.idle_accounts,
              })
            }}
          </div>
        </div>

        <div class="card p-4">
          <div class="text-xs font-medium text-gray-500 dark:text-gray-400">{{ t('trafficOverview.kpi.upstreamCost') }}</div>
          <div class="mt-1.5 font-mono text-2xl font-bold text-orange-600 dark:text-orange-400">
            ${{ overview.summary.total_account_cost.toFixed(2) }}
          </div>
          <div class="mt-1 text-xs text-gray-500 dark:text-gray-400">
            {{ formatTokens(overview.summary.total_tokens) }} Tokens
          </div>
        </div>

        <div class="card p-4">
          <div class="text-xs font-medium text-gray-500 dark:text-gray-400">{{ t('trafficOverview.kpi.grossProfit') }}</div>
          <div
            class="mt-1.5 font-mono text-2xl font-bold"
            :class="overview.summary.gross_profit >= 0 ? 'text-primary-600 dark:text-primary-400' : 'text-rose-600 dark:text-rose-400'"
          >
            {{ overview.summary.gross_profit >= 0 ? '+' : '' }}${{ overview.summary.gross_profit.toFixed(2) }}
          </div>
          <div class="mt-1 text-xs" :class="overview.summary.gross_margin_pct >= 0 ? 'text-emerald-600 dark:text-emerald-400' : 'text-rose-500'">
            毛利率 {{ overview.summary.gross_margin_pct }}%
          </div>
        </div>

        <div class="card p-4">
          <div class="text-xs font-medium text-gray-500 dark:text-gray-400">{{ t('trafficOverview.kpi.requestsAndSuccess') }}</div>
          <div class="mt-1.5 font-mono text-2xl font-bold text-gray-900 dark:text-white">
            {{ overview.summary.total_requests.toLocaleString() }}
          </div>
          <div class="mt-1 text-xs text-emerald-600 dark:text-emerald-400">
            成功率 {{ overview.summary.success_rate }}%
          </div>
        </div>
      </div>

      <!-- Account Alerts Only -->
      <div
        v-if="accountAlerts.length > 0"
        class="rounded-2xl border border-amber-200 bg-amber-50/70 p-4 dark:border-amber-900/50 dark:bg-amber-950/20"
      >
        <div class="mb-2 flex items-center gap-2 text-xs font-semibold text-amber-900 dark:text-amber-200">
          <span class="inline-block h-2 w-2 rounded-full bg-rose-500" />
          <span>{{ t('trafficOverview.alerts.accountTitle') }}</span>
          <span class="rounded-full bg-amber-200/80 px-2 py-0.5 text-[11px] dark:bg-amber-900/60">
            {{ accountAlerts.length }}
          </span>
        </div>
        <div class="flex flex-wrap gap-2">
          <button
            v-for="(alert, idx) in accountAlerts"
            :key="idx"
            type="button"
            class="inline-flex items-center gap-1.5 rounded-lg border px-2.5 py-1.5 text-left text-xs transition-colors"
            :class="alert.severity === 'critical'
              ? 'border-rose-200 bg-white text-rose-700 hover:bg-rose-50 dark:border-rose-800 dark:bg-dark-900 dark:text-rose-300'
              : 'border-amber-200 bg-white text-amber-800 hover:bg-amber-50 dark:border-amber-800 dark:bg-dark-900 dark:text-amber-200'"
            @click="openAccountDrawer(alert.entity_id)"
          >
            <span class="font-semibold">{{ alert.entity_name }}</span>
            <span class="text-gray-400">·</span>
            <span>{{ alert.message }}</span>
          </button>
        </div>
      </div>

      <!-- Account Ledger Table -->
      <div class="card overflow-hidden">
        <div class="flex flex-wrap items-center gap-3 border-b border-gray-200 px-4 py-3.5 dark:border-dark-700">
          <input
            v-model.trim="accountSearch"
            type="text"
            class="input h-9 w-72 text-xs"
            :placeholder="t('trafficOverview.filters.searchAccount')"
          />
          <label class="inline-flex cursor-pointer items-center gap-1.5 text-xs text-gray-600 dark:text-gray-300">
            <input v-model="onlyAbnormalAccounts" type="checkbox" class="rounded border-gray-300 text-primary-600" />
            <span>{{ t('trafficOverview.filters.onlyAbnormal') }}</span>
          </label>
        </div>

        <div class="overflow-x-auto">
          <table class="min-w-full divide-y divide-gray-200 text-xs dark:divide-dark-700">
            <thead class="bg-gray-50 text-left text-gray-500 dark:bg-dark-800/60 dark:text-gray-400">
              <tr>
                <th class="px-2 py-2.5">{{ t('trafficOverview.accountTable.account') }}</th>
                <th class="px-2 py-2.5">{{ t('trafficOverview.accountTable.health') }}</th>
                <th class="px-2 py-2.5">{{ t('trafficOverview.accountTable.loadUsers') }}</th>
                <th class="px-2 py-2.5">{{ t('trafficOverview.accountTable.requestsSuccess') }}</th>
                <th class="px-2 py-2.5">{{ t('trafficOverview.accountTable.latency') }}</th>
                <th class="px-2 py-2.5">{{ t('trafficOverview.accountTable.revenueVsCost') }}</th>
                <th class="px-2 py-2.5">{{ t('trafficOverview.accountTable.margin') }}</th>
                <th class="px-2 py-2.5">{{ t('trafficOverview.accountTable.topUsers') }}</th>
                <th class="px-2 py-2.5 text-right">{{ t('trafficOverview.accountTable.actions') }}</th>
              </tr>
            </thead>
            <tbody class="divide-y divide-gray-100 dark:divide-dark-800">
              <tr
                v-for="acc in filteredAccounts"
                :key="acc.id"
                class="cursor-pointer transition-colors hover:bg-gray-50 dark:hover:bg-dark-800/50"
                @click="openAccountDrawer(acc.id)"
              >
                <td class="max-w-[165px] px-2 py-2.5">
                  <div class="truncate font-semibold text-gray-900 dark:text-white" :title="acc.name">{{ acc.name }}</div>
                  <div class="mt-0.5 flex flex-wrap items-center gap-1 text-[11px] text-gray-500 dark:text-gray-400">
                    <span>{{ acc.platform }}·P{{ acc.priority }}/{{ acc.concurrency }}</span>
                    <span
                      v-for="g in acc.group_names.slice(0, 1)"
                      :key="g"
                      class="rounded bg-indigo-50 px-1 py-px text-indigo-700 dark:bg-indigo-900/30 dark:text-indigo-300"
                    >
                      {{ g }}
                    </span>
                  </div>
                </td>
                <td class="whitespace-nowrap px-2 py-2.5">
                  <span class="inline-flex rounded-full px-1.5 py-0.5 text-[11px] font-medium" :class="healthBadgeClass(acc.health_status)">
                    {{ t(`trafficOverview.health.${acc.health_status}`) }}
                  </span>
                  <div v-if="acc.health_reason" class="mt-0.5 max-w-[90px] truncate text-[10px] text-amber-600 dark:text-amber-400" :title="acc.health_reason">
                    {{ acc.health_reason }}
                  </div>
                </td>
                <td class="whitespace-nowrap px-2 py-2.5">
                  <div class="font-mono text-[11px] text-gray-800 dark:text-gray-200">
                    {{ acc.unique_users ?? 0 }}活 / <span class="text-indigo-600 dark:text-indigo-400">{{ acc.bound_user_count ?? 0 }}固</span>
                  </div>
                  <div class="mt-0.5 flex items-center gap-1 text-[11px]">
                    <span class="font-mono text-gray-500 dark:text-gray-400">{{ acc.group_share_pct ?? 0 }}%</span>
                    <span
                      v-if="acc.concentration_alert === 'high'"
                      class="rounded-full bg-amber-100 px-1.5 py-px text-[10px] font-semibold text-amber-700 dark:bg-amber-900/40 dark:text-amber-300"
                    >
                      {{ t('trafficOverview.accountTable.concentratedBadge') }}
                    </span>
                  </div>
                </td>
                <td class="whitespace-nowrap px-2 py-2.5 font-mono">
                  <div class="font-semibold text-gray-900 dark:text-white">{{ acc.requests.toLocaleString() }}</div>
                  <div class="text-[11px]" :class="acc.success_rate < 95 && acc.requests > 0 ? 'text-rose-500' : 'text-emerald-600 dark:text-emerald-400'">
                    {{ acc.requests > 0 ? `${acc.success_rate}%` : '-' }}
                  </div>
                </td>
                <td class="whitespace-nowrap px-2 py-2.5 font-mono text-[11px] text-gray-700 dark:text-gray-300">
                  <template v-if="acc.avg_first_token_ms > 0">
                    <div>{{ Math.round(acc.avg_first_token_ms) }}ms</div>
                    <div class="text-[10px]" :class="acc.p95_first_token_ms > 8000 ? 'font-semibold text-amber-600' : 'text-gray-400'">
                      P95 {{ Math.round(acc.p95_first_token_ms) }}ms
                    </div>
                  </template>
                  <span v-else class="text-gray-400">-</span>
                </td>
                <td class="whitespace-nowrap px-2 py-2.5 font-mono text-[11px]">
                  <div class="text-emerald-600 dark:text-emerald-400">${{ acc.actual_cost.toFixed(2) }}</div>
                  <div class="text-orange-500">${{ acc.account_cost.toFixed(2) }}</div>
                </td>
                <td class="whitespace-nowrap px-2 py-2.5 font-mono text-[11px]">
                  <div class="font-semibold" :class="acc.gross_profit >= 0 ? 'text-emerald-600 dark:text-emerald-400' : 'text-rose-600 dark:text-rose-400'">
                    {{ acc.gross_profit >= 0 ? '+' : '' }}${{ acc.gross_profit.toFixed(2) }}
                  </div>
                  <div class="text-gray-500 dark:text-gray-400">{{ acc.gross_margin_pct }}%</div>
                </td>
                <td class="max-w-[125px] px-2 py-2.5">
                  <div class="flex flex-col gap-1">
                    <button
                      v-for="u in acc.top_users.slice(0, 2)"
                      :key="u.user_id"
                      type="button"
                      class="truncate rounded bg-blue-50 px-1.5 py-px text-left text-[11px] text-blue-700 hover:bg-blue-100 dark:bg-blue-900/30 dark:text-blue-300"
                      @click.stop="openUserDrawer(u.user_id)"
                    >
                      {{ u.username || u.email }} {{ u.share_pct }}%
                    </button>
                    <span v-if="acc.top_users.length === 0" class="text-gray-400">-</span>
                  </div>
                </td>
                <td class="whitespace-nowrap px-2 py-2.5 text-right">
                  <button
                    type="button"
                    class="rounded px-1.5 py-1 text-primary-600 hover:bg-primary-50 dark:text-primary-400 dark:hover:bg-primary-900/30"
                    @click.stop="jumpToUsageLogs({ account_id: acc.id })"
                  >
                    {{ t('trafficOverview.accountTable.viewLogs') }}
                  </button>
                </td>
              </tr>
            </tbody>
          </table>
        </div>
      </div>

      <TrafficEntityDrawer
        :show="drawerAccount !== null || drawerUser !== null"
        :account="drawerAccount"
        :user="drawerUser"
        @close="closeDrawer"
        @switch-user="openUserDrawer"
        @switch-account="openAccountDrawer"
        @diagnose-user="goDiagnoseUser"
        @view-logs="jumpToUsageLogs"
      />
    </div>
  </AppLayout>
</template>

<script setup lang="ts">
import { computed, onMounted, ref } from 'vue'
import { useI18n } from 'vue-i18n'
import { useRouter } from 'vue-router'
import AppLayout from '@/components/layout/AppLayout.vue'
import TrafficFilterBar from '@/components/admin/traffic/TrafficFilterBar.vue'
import TrafficEntityDrawer from '@/components/admin/traffic/TrafficEntityDrawer.vue'
import { useTrafficOverview } from '@/composables/useTrafficOverview'
import type { AccountHealthStatus } from '@/types/traffic'

const { t } = useI18n()
const router = useRouter()
const { startDate, endDate, overview, accounts, users, ensureLoaded } = useTrafficOverview()

const accountSearch = ref('')
const onlyAbnormalAccounts = ref(false)
const drawerAccountId = ref<number | null>(null)
const drawerUserId = ref<number | null>(null)

const drawerAccount = computed(() =>
  drawerAccountId.value ? accounts.value.find((a) => a.id === drawerAccountId.value) || null : null,
)
const drawerUser = computed(() =>
  drawerUserId.value ? users.value.find((u) => u.id === drawerUserId.value) || null : null,
)

const accountAlerts = computed(() =>
  (overview.value?.alerts || []).filter((a) => a.entity_type === 'account'),
)

const filteredAccounts = computed(() => {
  const q = accountSearch.value.toLowerCase()
  return accounts.value.filter((acc) => {
    if (
      onlyAbnormalAccounts.value
      && acc.health_status === 'healthy'
      && acc.gross_profit >= 0
      && acc.concentration_alert !== 'high'
    ) {
      return false
    }
    if (!q) return true
    return (
      acc.name.toLowerCase().includes(q)
      || acc.platform.toLowerCase().includes(q)
      || acc.group_names.some((g) => g.toLowerCase().includes(q))
    )
  })
})

function formatTokens(val: number): string {
  if (val >= 1_000_000_000) return `${(val / 1_000_000_000).toFixed(2)}B`
  if (val >= 1_000_000) return `${(val / 1_000_000).toFixed(2)}M`
  if (val >= 1_000) return `${(val / 1_000).toFixed(1)}K`
  return String(val)
}

function healthBadgeClass(status: AccountHealthStatus): string {
  switch (status) {
    case 'healthy':
      return 'bg-emerald-100 text-emerald-700 dark:bg-emerald-900/40 dark:text-emerald-300'
    case 'rate_limited':
    case 'overloaded':
    case 'temp_unschedulable':
      return 'bg-amber-100 text-amber-700 dark:bg-amber-900/40 dark:text-amber-300'
    case 'error':
      return 'bg-rose-100 text-rose-700 dark:bg-rose-900/40 dark:text-rose-300'
    default:
      return 'bg-gray-100 text-gray-600 dark:bg-dark-800 dark:text-gray-400'
  }
}

function openAccountDrawer(accountId: number) {
  drawerUserId.value = null
  drawerAccountId.value = accountId
}

function openUserDrawer(userId: number) {
  drawerAccountId.value = null
  drawerUserId.value = userId
}

function closeDrawer() {
  drawerAccountId.value = null
  drawerUserId.value = null
}

function goDiagnoseUser(userId: number) {
  closeDrawer()
  router.push({ path: '/admin/traffic/diagnose', query: { user_id: String(userId) } })
}

function jumpToUsageLogs(query: { user_id?: number; account_id?: number }) {
  closeDrawer()
  router.push({
    path: '/admin/usage',
    query: {
      start_date: startDate.value,
      end_date: endDate.value,
      ...(query.user_id ? { user_id: String(query.user_id) } : {}),
      ...(query.account_id ? { account_id: String(query.account_id) } : {}),
    },
  })
}

onMounted(() => {
  ensureLoaded()
})
</script>
