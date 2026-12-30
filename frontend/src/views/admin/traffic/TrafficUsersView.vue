<template>
  <AppLayout>
    <div class="space-y-5">
      <TrafficFilterBar />

      <!-- Admin Daily Check-In Blind-Box Policy Bar -->
      <div class="card p-4">
        <div class="flex flex-wrap items-center gap-3">
          <div class="text-xs font-semibold text-gray-900 dark:text-white">
            {{ t('engagement.checkin.adminTitle') }}
          </div>
          <label class="inline-flex cursor-pointer items-center gap-1.5 text-xs text-gray-700 dark:text-gray-300">
            <input v-model="checkinPolicy.enabled" type="checkbox" class="rounded border-gray-300 text-primary-600" />
            <span>{{ t('engagement.checkin.adminEnabled') }}</span>
          </label>
          <div class="flex items-center gap-1.5 text-xs text-gray-600 dark:text-gray-400">
            <span>{{ t('engagement.checkin.adminMinReward') }}</span>
            <input v-model.number="checkinPolicy.min_reward" type="number" min="0.01" step="0.01" class="input h-8 w-20 font-mono text-xs" />
          </div>
          <div class="flex items-center gap-1.5 text-xs text-gray-600 dark:text-gray-400">
            <span>{{ t('engagement.checkin.adminMaxReward') }}</span>
            <input v-model.number="checkinPolicy.max_reward" type="number" min="0.01" step="0.01" class="input h-8 w-20 font-mono text-xs" />
          </div>
          <div class="flex items-center gap-1.5 text-xs text-gray-600 dark:text-gray-400">
            <span>{{ t('engagement.checkin.adminStreak7Bonus') }}</span>
            <input v-model.number="checkinPolicy.streak7_bonus" type="number" min="0" step="0.05" class="input h-8 w-20 font-mono text-xs" />
          </div>
          <button
            type="button"
            class="btn btn-primary btn-sm"
            :disabled="savingCheckinPolicy"
            @click="saveCheckinPolicy"
          >
            {{ savingCheckinPolicy ? t('common.saving') : t('engagement.checkin.adminSave') }}
          </button>
          <span
            v-if="checkinPolicyMsg"
            class="text-xs font-medium"
            :class="checkinPolicyMsg.type === 'ok' ? 'text-emerald-600 dark:text-emerald-400' : 'text-rose-500'"
          >
            {{ checkinPolicyMsg.text }}
          </span>
        </div>
      </div>

      <!-- User KPI Strip -->
      <div v-if="overview" class="grid grid-cols-2 gap-4 lg:grid-cols-4">
        <div class="card p-4">
          <div class="text-xs font-medium text-gray-500 dark:text-gray-400">{{ t('trafficOverview.kpi.revenue') }}</div>
          <div class="mt-1.5 font-mono text-2xl font-bold text-emerald-600 dark:text-emerald-400">
            ${{ overview.summary.total_actual_cost.toFixed(2) }}
          </div>
          <div class="mt-1 text-xs text-gray-500 dark:text-gray-400">
            {{
              t('trafficOverview.kpi.activeUsersHint', {
                active: overview.summary.active_users,
                total: overview.summary.total_users,
              })
            }}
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
          <div class="mt-1 text-xs text-gray-500 dark:text-gray-400">
            {{ formatTokens(overview.summary.total_tokens) }} Tokens
            <span v-if="overview.summary.total_images > 0">
              · {{ t('trafficOverview.kpi.imagesHint', { count: overview.summary.total_images }) }}
            </span>
          </div>
        </div>

        <div class="card p-4">
          <div class="text-xs font-medium text-gray-500 dark:text-gray-400">{{ t('trafficOverview.alerts.userTitle') }}</div>
          <div class="mt-1.5 flex items-baseline gap-2">
            <span
              class="font-mono text-2xl font-bold"
              :class="overview.summary.low_balance_users > 0 || (overview.summary.drifting_users ?? 0) > 0 ? 'text-rose-600 dark:text-rose-400' : 'text-emerald-600 dark:text-emerald-400'"
            >
              {{ overview.summary.low_balance_users }} / {{ overview.summary.drifting_users ?? 0 }}
            </span>
          </div>
          <div class="mt-1 text-xs text-gray-500 dark:text-gray-400">
            {{ t('trafficOverview.kpi.lowBalanceHint', { count: overview.summary.low_balance_users }) }} ·
            {{ t('trafficOverview.kpi.driftingUsersHint', { count: overview.summary.drifting_users ?? 0 }) }}
          </div>
        </div>
      </div>

      <!-- Low-Balance & Drifting User Alerts -->
      <div
        v-if="userAlerts.length > 0"
        class="rounded-2xl border border-rose-200 bg-rose-50/60 p-4 dark:border-rose-900/50 dark:bg-rose-950/20"
      >
        <div class="mb-2 flex items-center gap-2 text-xs font-semibold text-rose-800 dark:text-rose-200">
          <span class="inline-block h-2 w-2 rounded-full bg-rose-500" />
          <span>{{ t('trafficOverview.alerts.userTitle') }}</span>
        </div>
        <div class="flex flex-wrap gap-2">
          <button
            v-for="(alert, idx) in userAlerts"
            :key="idx"
            type="button"
            class="inline-flex items-center gap-1.5 rounded-lg border px-2.5 py-1.5 text-left text-xs transition-colors"
            :class="alert.kind === 'user_drifting'
              ? 'border-amber-200 bg-white text-amber-800 hover:bg-amber-50 dark:border-amber-800 dark:bg-dark-900 dark:text-amber-300'
              : 'border-rose-200 bg-white text-rose-700 hover:bg-rose-50 dark:border-rose-800 dark:bg-dark-900 dark:text-rose-300'"
            @click="openUserDrawer(alert.entity_id)"
          >
            <span class="font-semibold">{{ alert.entity_name }}</span>
            <span class="text-gray-400">·</span>
            <span>{{ alert.message }}</span>
          </button>
        </div>
      </div>

      <!-- User Ledger Table -->
      <div class="card overflow-hidden">
        <div class="flex flex-wrap items-center gap-4 border-b border-gray-200 px-4 py-3.5 dark:border-dark-700">
          <input
            v-model.trim="userSearch"
            type="text"
            class="input h-9 w-72 text-xs"
            :placeholder="t('trafficOverview.filters.searchUser')"
          />
          <label class="inline-flex cursor-pointer items-center gap-1.5 text-xs text-gray-600 dark:text-gray-300">
            <input v-model="onlyLowBalanceUsers" type="checkbox" class="rounded border-gray-300 text-primary-600" />
            <span>{{ t('trafficOverview.filters.onlyLowBalance') }}</span>
          </label>
          <label class="inline-flex cursor-pointer items-center gap-1.5 text-xs text-gray-600 dark:text-gray-300">
            <input v-model="onlyDriftingUsers" type="checkbox" class="rounded border-gray-300 text-primary-600" />
            <span>{{ t('trafficOverview.filters.onlyDrifting') }}</span>
          </label>
        </div>

        <div class="overflow-x-auto">
          <table class="min-w-full divide-y divide-gray-200 text-xs dark:divide-dark-700">
            <thead class="bg-gray-50 text-left text-gray-500 dark:bg-dark-800/60 dark:text-gray-400">
              <tr>
                <th class="px-2.5 py-2.5">{{ t('trafficOverview.userTable.user') }}</th>
                <th class="px-2.5 py-2.5">{{ t('trafficOverview.userTable.balanceRunway') }}</th>
                <th class="px-2.5 py-2.5">{{ t('trafficOverview.userTable.stability') }}</th>
                <th class="px-2.5 py-2.5">{{ t('trafficOverview.userTable.usage') }}</th>
                <th class="px-2.5 py-2.5">{{ t('trafficOverview.userTable.revenueVsCost') }}</th>
                <th class="px-2.5 py-2.5">{{ t('trafficOverview.userTable.margin') }}</th>
                <th class="px-2.5 py-2.5">{{ t('trafficOverview.userTable.topAccounts') }}</th>
                <th class="px-2.5 py-2.5 text-right">{{ t('trafficOverview.userTable.actions') }}</th>
              </tr>
            </thead>
            <tbody class="divide-y divide-gray-100 dark:divide-dark-800">
              <tr
                v-for="u in filteredUsers"
                :key="u.id"
                class="cursor-pointer transition-colors hover:bg-gray-50 dark:hover:bg-dark-800/50"
                @click="openUserDrawer(u.id)"
              >
                <td class="px-2.5 py-3">
                  <div class="font-semibold text-gray-900 dark:text-white">
                    {{ u.username || u.email }}
                    <span class="font-normal text-gray-400">#{{ u.id }}</span>
                  </div>
                  <div class="text-[11px] text-gray-500 dark:text-gray-400">{{ u.email }}</div>
                </td>
                <td class="whitespace-nowrap px-2.5 py-3 font-mono">
                  <div class="font-semibold text-gray-900 dark:text-white">${{ u.balance.toFixed(2) }}</div>
                  <span class="mt-0.5 inline-flex rounded-full px-2 py-px text-[11px] font-medium" :class="runwayBadgeClass(u.balance_alert)">
                    <template v-if="u.estimated_days_left != null">
                      {{ t('trafficOverview.userTable.daysLeft', { days: u.estimated_days_left }) }}
                    </template>
                    <template v-else-if="u.balance <= 0">
                      {{ t('trafficOverview.userTable.depleted') }}
                    </template>
                    <template v-else>
                      {{ t('trafficOverview.userTable.unlimited') }}
                    </template>
                  </span>
                </td>
                <td class="px-2.5 py-3">
                  <div class="flex flex-wrap items-center gap-1.5">
                    <span
                      class="inline-flex rounded-full px-2 py-0.5 text-[11px] font-medium"
                      :class="stabilityBadgeClass(u.stability_status || 'stable')"
                    >
                      {{ stabilityLabel(u.stability_status || 'stable') }}
                    </span>
                    <span v-if="(u.distinct_accounts ?? 0) > 0" class="font-mono text-[11px] text-gray-500 dark:text-gray-400">
                      {{ t('trafficOverview.userTable.accountCountHint', { count: u.distinct_accounts, pct: u.primary_account_share_pct ?? 100 }) }}
                    </span>
                  </div>
                  <div v-if="u.pinned_accounts && u.pinned_accounts.length > 0" class="mt-1 flex flex-wrap gap-1">
                    <span
                      v-for="p in u.pinned_accounts.slice(0, 2)"
                      :key="`${p.group_id}-${p.account_id}`"
                      class="rounded bg-indigo-50 px-1.5 py-px text-[11px] font-medium text-indigo-700 dark:bg-indigo-900/30 dark:text-indigo-300"
                    >
                      {{ t('trafficOverview.userTable.pinnedPrefix') }} {{ p.account_name }}
                    </span>
                  </div>
                </td>
                <td class="whitespace-nowrap px-2.5 py-3 font-mono">
                  <div class="font-semibold text-gray-900 dark:text-white">{{ u.requests.toLocaleString() }} req</div>
                  <div class="text-[11px] text-gray-500 dark:text-gray-400">
                    {{ formatTokens(u.tokens) }}
                    <span v-if="u.images > 0">· {{ u.images }} img</span>
                  </div>
                </td>
                <td class="whitespace-nowrap px-2.5 py-3 font-mono">
                  <div class="text-emerald-600 dark:text-emerald-400">${{ u.actual_cost.toFixed(2) }}</div>
                  <div class="text-[11px] text-orange-500">${{ u.account_cost.toFixed(2) }}</div>
                </td>
                <td class="whitespace-nowrap px-2.5 py-3 font-mono">
                  <div class="font-semibold" :class="u.gross_profit >= 0 ? 'text-emerald-600 dark:text-emerald-400' : 'text-rose-600 dark:text-rose-400'">
                    {{ u.gross_profit >= 0 ? '+' : '' }}${{ u.gross_profit.toFixed(2) }}
                  </div>
                  <div class="text-[11px] text-gray-500 dark:text-gray-400">{{ u.gross_margin_pct }}%</div>
                </td>
                <td class="px-2.5 py-3">
                  <div class="flex flex-wrap gap-1">
                    <button
                      v-for="a in u.top_accounts.slice(0, 2)"
                      :key="a.account_id"
                      type="button"
                      class="rounded bg-emerald-50 px-1.5 py-0.5 text-[11px] text-emerald-700 hover:bg-emerald-100 dark:bg-emerald-900/30 dark:text-emerald-300"
                      @click.stop="openAccountDrawer(a.account_id)"
                    >
                      {{ a.account_name }} {{ a.share_pct }}%
                    </button>
                    <span v-if="u.top_accounts.length === 0" class="text-gray-400">-</span>
                  </div>
                </td>
                <td class="whitespace-nowrap px-2.5 py-3 text-right space-x-1">
                  <button
                    type="button"
                    class="rounded px-2 py-1 text-indigo-600 hover:bg-indigo-50 dark:text-indigo-400 dark:hover:bg-indigo-900/30"
                    @click.stop="goDiagnoseUser(u.id)"
                  >
                    {{ t('trafficOverview.accountTable.diagnose') }}
                  </button>
                  <button
                    type="button"
                    class="rounded px-2 py-1 text-primary-600 hover:bg-primary-50 dark:text-primary-400 dark:hover:bg-primary-900/30"
                    @click.stop="jumpToUsageLogs({ user_id: u.id })"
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
import { computed, onMounted, reactive, ref } from 'vue'
import { useI18n } from 'vue-i18n'
import { useRouter } from 'vue-router'
import AppLayout from '@/components/layout/AppLayout.vue'
import TrafficFilterBar from '@/components/admin/traffic/TrafficFilterBar.vue'
import TrafficEntityDrawer from '@/components/admin/traffic/TrafficEntityDrawer.vue'
import {
  adminGetDailyCheckinPolicy,
  adminUpdateDailyCheckinPolicy,
  type DailyCheckinPolicy,
} from '@/api/user'
import { useTrafficOverview } from '@/composables/useTrafficOverview'
import type { BalanceAlertLevel, StabilityStatus } from '@/types/traffic'

const { t } = useI18n()
const router = useRouter()
const { startDate, endDate, overview, accounts, users, ensureLoaded } = useTrafficOverview()

const userSearch = ref('')
const onlyLowBalanceUsers = ref(false)
const onlyDriftingUsers = ref(false)
const drawerAccountId = ref<number | null>(null)
const drawerUserId = ref<number | null>(null)

const checkinPolicy = reactive<DailyCheckinPolicy>({
  enabled: true,
  min_reward: 0.05,
  max_reward: 0.2,
  streak7_bonus: 0.5,
})
const savingCheckinPolicy = ref(false)
const checkinPolicyMsg = ref<{ type: 'ok' | 'err'; text: string } | null>(null)

async function loadCheckinPolicy() {
  try {
    const p = await adminGetDailyCheckinPolicy()
    checkinPolicy.enabled = p.enabled
    checkinPolicy.min_reward = p.min_reward
    checkinPolicy.max_reward = p.max_reward
    checkinPolicy.streak7_bonus = p.streak7_bonus
  } catch {
    // Keep defaults
  }
}

async function saveCheckinPolicy() {
  savingCheckinPolicy.value = true
  checkinPolicyMsg.value = null
  try {
    const saved = await adminUpdateDailyCheckinPolicy({ ...checkinPolicy })
    checkinPolicy.enabled = saved.enabled
    checkinPolicy.min_reward = saved.min_reward
    checkinPolicy.max_reward = saved.max_reward
    checkinPolicy.streak7_bonus = saved.streak7_bonus
    checkinPolicyMsg.value = { type: 'ok', text: t('engagement.checkin.adminSaved') }
  } catch {
    checkinPolicyMsg.value = { type: 'err', text: t('engagement.checkin.adminSaveFailed') }
  } finally {
    savingCheckinPolicy.value = false
  }
}

const drawerAccount = computed(() =>
  drawerAccountId.value ? accounts.value.find((a) => a.id === drawerAccountId.value) || null : null,
)
const drawerUser = computed(() =>
  drawerUserId.value ? users.value.find((u) => u.id === drawerUserId.value) || null : null,
)

const userAlerts = computed(() =>
  (overview.value?.alerts || []).filter((a) => a.entity_type === 'user'),
)

const filteredUsers = computed(() => {
  const q = userSearch.value.toLowerCase()
  return users.value.filter((u) => {
    if (onlyLowBalanceUsers.value && u.balance_alert === 'ok') return false
    if (onlyDriftingUsers.value && (u.stability_status || 'stable') === 'stable') return false
    if (!q) return true
    return (
      u.username.toLowerCase().includes(q)
      || u.email.toLowerCase().includes(q)
      || u.top_models.some((m) => m.model.toLowerCase().includes(q))
      || u.top_accounts.some((a) => a.account_name.toLowerCase().includes(q))
      || (u.pinned_accounts || []).some((p) => p.account_name.toLowerCase().includes(q))
    )
  })
})

function formatTokens(val: number): string {
  if (val >= 1_000_000_000) return `${(val / 1_000_000_000).toFixed(2)}B`
  if (val >= 1_000_000) return `${(val / 1_000_000).toFixed(2)}M`
  if (val >= 1_000) return `${(val / 1_000).toFixed(1)}K`
  return String(val)
}

function runwayBadgeClass(level: BalanceAlertLevel): string {
  if (level === 'critical') return 'bg-rose-100 text-rose-700 dark:bg-rose-900/40 dark:text-rose-300'
  if (level === 'warning') return 'bg-amber-100 text-amber-700 dark:bg-amber-900/40 dark:text-amber-300'
  return 'bg-emerald-100 text-emerald-700 dark:bg-emerald-900/40 dark:text-emerald-300'
}

function stabilityBadgeClass(status: StabilityStatus): string {
  if (status === 'scattered') return 'bg-rose-100 text-rose-700 dark:bg-rose-900/40 dark:text-rose-300'
  if (status === 'drifting') return 'bg-amber-100 text-amber-700 dark:bg-amber-900/40 dark:text-amber-300'
  return 'bg-emerald-100 text-emerald-700 dark:bg-emerald-900/40 dark:text-emerald-300'
}

function stabilityLabel(status: StabilityStatus): string {
  if (status === 'scattered') return t('trafficOverview.userTable.stabilityScattered')
  if (status === 'drifting') return t('trafficOverview.userTable.stabilityDrifting')
  return t('trafficOverview.userTable.stabilityStable')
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
  void loadCheckinPolicy()
})
</script>
