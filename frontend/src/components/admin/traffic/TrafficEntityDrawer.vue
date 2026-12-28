<template>
  <Teleport to="body">
    <div v-if="show" class="fixed inset-0 z-50 flex justify-end bg-black/40 backdrop-blur-[1px]" @click.self="emit('close')">
      <div class="flex h-full w-full max-w-xl flex-col bg-white shadow-2xl dark:bg-dark-900">
        <!-- Header -->
        <div class="flex items-center justify-between border-b border-gray-200 px-5 py-4 dark:border-dark-700">
          <div>
            <div class="text-xs font-medium uppercase tracking-wide text-primary-600 dark:text-primary-400">
              {{ account ? t('trafficOverview.drawer.accountTitle') : t('trafficOverview.drawer.userTitle') }}
            </div>
            <h3 class="mt-0.5 text-lg font-bold text-gray-900 dark:text-white">
              <template v-if="account">{{ account.name }}</template>
              <template v-else-if="user">{{ user.username || user.email }}</template>
            </h3>
          </div>
          <button
            type="button"
            class="rounded-lg p-1.5 text-gray-400 hover:bg-gray-100 hover:text-gray-600 dark:hover:bg-dark-800 dark:hover:text-gray-200"
            @click="emit('close')"
          >
            ✕
          </button>
        </div>

        <!-- Inline feedback -->
        <div
          v-if="feedback"
          class="border-b px-5 py-2 text-xs font-medium"
          :class="feedback.type === 'ok'
            ? 'border-emerald-200 bg-emerald-50 text-emerald-700 dark:border-emerald-900/50 dark:bg-emerald-950/30 dark:text-emerald-300'
            : 'border-rose-200 bg-rose-50 text-rose-700 dark:border-rose-900/50 dark:bg-rose-950/30 dark:text-rose-300'"
        >
          {{ feedback.text }}
        </div>

        <!-- Body -->
        <div class="flex-1 space-y-5 overflow-y-auto p-5 text-sm">
          <!-- ACCOUNT VIEW -->
          <template v-if="account">
            <div class="flex flex-wrap items-center gap-2 text-xs">
              <span class="rounded-full px-2.5 py-0.5 font-medium" :class="healthBadgeClass(account.health_status)">
                {{ t(`trafficOverview.health.${account.health_status}`) }}
              </span>
              <span class="rounded bg-gray-100 px-2 py-0.5 text-gray-700 dark:bg-dark-800 dark:text-gray-300">
                {{ account.platform }} / {{ account.type }}
              </span>
              <span class="rounded bg-gray-100 px-2 py-0.5 text-gray-700 dark:bg-dark-800 dark:text-gray-300">
                P{{ account.priority }} · 并发 {{ account.concurrency }}
              </span>
              <span class="rounded bg-gray-100 px-2 py-0.5 text-gray-700 dark:bg-dark-800 dark:text-gray-300">
                {{ t('trafficOverview.drawer.rateMultiplier') }} {{ account.rate_multiplier }}x
              </span>
              <span
                v-if="(account.group_share_pct ?? 0) > 0"
                class="rounded px-2 py-0.5 font-medium"
                :class="account.concentration_alert === 'high'
                  ? 'bg-amber-100 text-amber-800 dark:bg-amber-900/40 dark:text-amber-300'
                  : 'bg-slate-100 text-slate-700 dark:bg-dark-800 dark:text-slate-300'"
              >
                {{ t('trafficOverview.accountTable.groupShareLabel', { pct: account.group_share_pct }) }}
              </span>
            </div>

            <div
              v-if="account.health_reason"
              class="rounded-lg border border-amber-200 bg-amber-50 px-3 py-2 text-xs text-amber-800 dark:border-amber-900/50 dark:bg-amber-950/30 dark:text-amber-200"
            >
              {{ account.health_reason }}
            </div>

            <div class="grid grid-cols-2 gap-3">
              <div class="rounded-xl border border-gray-200 p-3 dark:border-dark-700">
                <div class="text-xs text-gray-500 dark:text-gray-400">{{ t('trafficOverview.accountTable.revenueVsCost') }}</div>
                <div class="mt-1 font-mono text-base font-bold text-gray-900 dark:text-white">
                  ${{ account.actual_cost.toFixed(2) }} / <span class="text-orange-500">${{ account.account_cost.toFixed(2) }}</span>
                </div>
                <div class="mt-0.5 text-xs" :class="account.gross_profit >= 0 ? 'text-emerald-600' : 'text-rose-500'">
                  毛利 ${{ account.gross_profit.toFixed(2) }} ({{ account.gross_margin_pct }}%)
                </div>
              </div>
              <div class="rounded-xl border border-gray-200 p-3 dark:border-dark-700">
                <div class="text-xs text-gray-500 dark:text-gray-400">{{ t('trafficOverview.accountTable.latency') }}</div>
                <div class="mt-1 font-mono text-base font-bold text-gray-900 dark:text-white">
                  {{ Math.round(account.avg_first_token_ms) }}ms / {{ Math.round(account.p95_first_token_ms) }}ms
                </div>
                <div class="mt-0.5 text-xs text-gray-500 dark:text-gray-400">
                  请求 {{ account.requests.toLocaleString() }} · 成功率 {{ account.success_rate }}%
                </div>
              </div>
            </div>

            <div v-if="account.group_names.length > 0">
              <div class="mb-1.5 text-xs font-semibold text-gray-600 dark:text-gray-300">
                {{ t('trafficOverview.drawer.groupsBound') }}
              </div>
              <div class="flex flex-wrap gap-1.5">
                <span
                  v-for="g in account.group_names"
                  :key="g"
                  class="rounded-md bg-indigo-50 px-2 py-0.5 text-xs font-medium text-indigo-700 dark:bg-indigo-900/40 dark:text-indigo-300"
                >
                  {{ g }}
                </span>
              </div>
            </div>

            <!-- Bound / Pinned Users Management -->
            <div class="rounded-xl border border-indigo-100 bg-indigo-50/40 p-3.5 dark:border-indigo-900/40 dark:bg-indigo-950/20">
              <div class="mb-2 flex items-center justify-between text-xs font-semibold text-indigo-900 dark:text-indigo-200">
                <span>{{ t('trafficOverview.affinity.boundUsersTitle') }}</span>
                <span class="rounded-full bg-indigo-100 px-2 py-0.5 text-[11px] dark:bg-indigo-900/60">
                  {{ account.bound_users?.length || 0 }}
                </span>
              </div>
              <div v-if="!account.bound_users || account.bound_users.length === 0" class="text-xs text-gray-500 dark:text-gray-400">
                {{ t('trafficOverview.affinity.boundUsersEmpty') }}
              </div>
              <div v-else class="space-y-2">
                <div
                  v-for="b in account.bound_users"
                  :key="`${b.group_id}-${b.user_id}`"
                  class="rounded-lg border border-white/80 bg-white p-2.5 text-xs shadow-sm dark:border-dark-700 dark:bg-dark-900"
                >
                  <div class="flex items-center justify-between gap-2">
                    <button
                      type="button"
                      class="font-semibold text-blue-600 hover:underline dark:text-blue-400"
                      @click="emit('switchUser', b.user_id)"
                    >
                      {{ b.username || b.email }} <span class="font-normal text-gray-400">#{{ b.user_id }}</span>
                    </button>
                    <div class="flex items-center gap-1.5">
                      <span class="rounded bg-indigo-50 px-1.5 py-0.5 text-[11px] text-indigo-700 dark:bg-indigo-900/40 dark:text-indigo-300">
                        {{ b.group_name }}
                      </span>
                      <span
                        class="rounded px-1.5 py-0.5 text-[11px]"
                        :class="b.assigned_by === 'manual'
                          ? 'bg-purple-50 text-purple-700 dark:bg-purple-900/40 dark:text-purple-300'
                          : 'bg-gray-100 text-gray-600 dark:bg-dark-800 dark:text-gray-400'"
                      >
                        {{ b.assigned_by === 'manual' ? t('trafficOverview.affinity.assignedManual') : t('trafficOverview.affinity.assignedAuto') }}
                      </span>
                    </div>
                  </div>
                  <div class="mt-2 flex items-center gap-2">
                    <div class="flex-1">
                      <Select
                        v-model="migrateTargets[`${b.group_id}:${b.user_id}`]"
                        :options="getOtherAccountOptions(b.group_name, account.id)"
                        :placeholder="t('trafficOverview.affinity.selectTargetAccount')"
                        searchable="auto"
                      />
                    </div>
                    <button
                      type="button"
                      class="rounded-md bg-primary-600 px-2.5 py-1.5 text-[11px] font-medium text-white hover:bg-primary-700 disabled:opacity-50"
                      :disabled="busy || !migrateTargets[`${b.group_id}:${b.user_id}`]"
                      @click="handlePinUser(b.user_id, b.group_id, migrateTargets[`${b.group_id}:${b.user_id}`])"
                    >
                      {{ t('trafficOverview.affinity.migrateButton') }}
                    </button>
                    <button
                      type="button"
                      class="rounded-md border border-gray-200 px-2 py-1.5 text-[11px] font-medium text-gray-600 hover:bg-gray-100 disabled:opacity-50 dark:border-dark-600 dark:text-gray-300 dark:hover:bg-dark-800"
                      :disabled="busy"
                      @click="handleUnbindUser(b.user_id, b.group_id)"
                    >
                      {{ t('trafficOverview.affinity.unbindButton') }}
                    </button>
                  </div>
                </div>
              </div>
            </div>

            <div>
              <div class="mb-2 text-xs font-semibold text-gray-600 dark:text-gray-300">
                {{ t('trafficOverview.drawer.topUsersTitle') }}
              </div>
              <div v-if="account.top_users.length === 0" class="text-xs text-gray-400">{{ t('common.noData') }}</div>
              <div v-else class="space-y-2.5">
                <div
                  v-for="u in account.top_users"
                  :key="u.user_id"
                  class="cursor-pointer rounded-lg border border-gray-100 p-2.5 hover:bg-gray-50 dark:border-dark-800 dark:hover:bg-dark-800/50"
                  @click="emit('switchUser', u.user_id)"
                >
                  <div class="flex items-center justify-between text-xs">
                    <span class="font-medium text-gray-900 dark:text-white">
                      {{ u.username || u.email }} <span class="text-gray-400">#{{ u.user_id }}</span>
                    </span>
                    <span class="font-mono font-semibold text-primary-600 dark:text-primary-400">
                      ${{ u.actual_cost.toFixed(2) }} ({{ u.share_pct }}%)
                    </span>
                  </div>
                  <div class="mt-1.5 h-1.5 w-full overflow-hidden rounded-full bg-gray-100 dark:bg-dark-700">
                    <div class="h-full rounded-full bg-blue-500" :style="{ width: `${Math.max(3, u.share_pct)}%` }" />
                  </div>
                </div>
              </div>
            </div>

            <div>
              <div class="mb-2 text-xs font-semibold text-gray-600 dark:text-gray-300">
                {{ t('trafficOverview.drawer.topModelsTitle') }}
              </div>
              <div class="space-y-1.5 text-xs">
                <div
                  v-for="m in account.top_models"
                  :key="m.model"
                  class="flex items-center justify-between rounded-lg bg-gray-50 px-3 py-2 dark:bg-dark-800/60"
                >
                  <span class="font-mono font-medium text-gray-800 dark:text-gray-200">{{ m.model }}</span>
                  <span class="text-gray-500 dark:text-gray-400">
                    {{ m.requests.toLocaleString() }} req · ${{ m.actual_cost.toFixed(2) }}
                  </span>
                </div>
              </div>
            </div>
          </template>

          <!-- USER VIEW -->
          <template v-else-if="user">
            <div class="flex flex-wrap items-center gap-2 text-xs text-gray-500 dark:text-gray-400">
              <span>{{ user.email }} · #{{ user.id }}</span>
              <span
                v-if="user.stability_status"
                class="rounded-full px-2 py-0.5 font-medium"
                :class="stabilityBadgeClass(user.stability_status)"
              >
                {{ stabilityLabel(user.stability_status) }}
                <template v-if="(user.distinct_accounts ?? 0) > 0">
                  · {{ t('trafficOverview.userTable.accountCountHint', { count: user.distinct_accounts, pct: user.primary_account_share_pct ?? 100 }) }}
                </template>
              </span>
            </div>

            <div class="grid grid-cols-2 gap-3">
              <div class="rounded-xl border border-gray-200 p-3 dark:border-dark-700">
                <div class="text-xs text-gray-500 dark:text-gray-400">{{ t('trafficOverview.userTable.balanceRunway') }}</div>
                <div class="mt-1 font-mono text-base font-bold text-gray-900 dark:text-white">
                  ${{ user.balance.toFixed(2) }}
                </div>
                <div class="mt-0.5 text-xs" :class="runwayClass(user.balance_alert)">
                  {{ t('trafficOverview.drawer.dailyAvg7d') }} ${{ user.daily_avg_cost_7d.toFixed(2) }}
                  <template v-if="user.estimated_days_left != null">
                    · {{ t('trafficOverview.userTable.daysLeft', { days: user.estimated_days_left }) }}
                  </template>
                </div>
              </div>
              <div class="rounded-xl border border-gray-200 p-3 dark:border-dark-700">
                <div class="text-xs text-gray-500 dark:text-gray-400">{{ t('trafficOverview.userTable.revenueVsCost') }}</div>
                <div class="mt-1 font-mono text-base font-bold text-gray-900 dark:text-white">
                  ${{ user.actual_cost.toFixed(2) }} / <span class="text-orange-500">${{ user.account_cost.toFixed(2) }}</span>
                </div>
                <div class="mt-0.5 text-xs" :class="user.gross_profit >= 0 ? 'text-emerald-600' : 'text-rose-500'">
                  毛利 ${{ user.gross_profit.toFixed(2) }} ({{ user.gross_margin_pct }}%)
                </div>
              </div>
            </div>

            <!-- Pinned Primary Account per Group -->
            <div class="rounded-xl border border-indigo-100 bg-indigo-50/40 p-3.5 dark:border-indigo-900/40 dark:bg-indigo-950/20">
              <div class="text-xs font-semibold text-indigo-900 dark:text-indigo-200">
                {{ t('trafficOverview.affinity.pinnedAccountsTitle') }}
              </div>
              <p class="mt-0.5 text-[11px] text-gray-500 dark:text-gray-400">
                {{ t('trafficOverview.affinity.pinnedAccountsHint') }}
              </p>

              <div class="mt-2.5 space-y-2.5">
                <div
                  v-for="row in userGroupPinRows"
                  :key="row.groupId"
                  class="rounded-lg border border-white/80 bg-white p-2.5 text-xs shadow-sm dark:border-dark-700 dark:bg-dark-900"
                >
                  <div class="flex items-center justify-between gap-2">
                    <span class="rounded bg-indigo-50 px-2 py-0.5 font-medium text-indigo-700 dark:bg-indigo-900/40 dark:text-indigo-300">
                      {{ row.groupName }}
                    </span>
                    <span v-if="row.pinnedAccountName" class="text-[11px] font-medium text-emerald-700 dark:text-emerald-400">
                      {{ row.pinnedAccountName }}
                      ({{ row.assignedBy === 'manual' ? t('trafficOverview.affinity.assignedManual') : t('trafficOverview.affinity.assignedAuto') }})
                    </span>
                    <span v-else class="text-[11px] text-gray-400">
                      {{ t('trafficOverview.affinity.unpinned') }}
                    </span>
                  </div>
                  <div class="mt-2 flex items-center gap-2">
                    <div class="flex-1">
                      <Select
                        v-model="userPinTargets[row.groupId]"
                        :options="getGroupAccountOptions(row.groupName)"
                        :placeholder="t('trafficOverview.affinity.selectTargetAccount')"
                        searchable="auto"
                      />
                    </div>
                    <button
                      type="button"
                      class="rounded-md bg-primary-600 px-2.5 py-1.5 text-[11px] font-medium text-white hover:bg-primary-700 disabled:opacity-50"
                      :disabled="busy || !userPinTargets[row.groupId]"
                      @click="handlePinUser(user.id, row.groupId, userPinTargets[row.groupId])"
                    >
                      {{ t('trafficOverview.affinity.pinButton') }}
                    </button>
                    <button
                      v-if="row.pinnedAccountId"
                      type="button"
                      class="rounded-md border border-gray-200 px-2 py-1.5 text-[11px] font-medium text-gray-600 hover:bg-gray-100 disabled:opacity-50 dark:border-dark-600 dark:text-gray-300 dark:hover:bg-dark-800"
                      :disabled="busy"
                      @click="handleUnbindUser(user.id, row.groupId)"
                    >
                      {{ t('trafficOverview.affinity.unbindButton') }}
                    </button>
                  </div>
                </div>

                <!-- Optional: add another group -->
                <div v-if="extraGroupOptions.length > 0" class="flex items-center gap-2 pt-1">
                  <div class="flex-1">
                    <Select
                      v-model="newGroupToAdd"
                      :options="extraGroupOptions"
                      :placeholder="t('trafficOverview.affinity.addGroupPlaceholder')"
                      searchable="auto"
                      @change="addExtraGroup"
                    />
                  </div>
                </div>
              </div>
            </div>

            <div>
              <div class="mb-2 text-xs font-semibold text-gray-600 dark:text-gray-300">
                {{ t('trafficOverview.drawer.apiKeysTitle') }}
              </div>
              <div v-if="user.api_keys.length === 0" class="text-xs text-gray-400">
                {{ t('trafficOverview.drawer.noApiKeys') }}
              </div>
              <div v-else class="space-y-1.5">
                <div
                  v-for="k in user.api_keys"
                  :key="k.id"
                  class="flex items-center justify-between rounded-lg bg-gray-50 px-3 py-2 text-xs dark:bg-dark-800/60"
                >
                  <span class="font-medium text-gray-900 dark:text-white">{{ k.name }}</span>
                  <span class="rounded bg-indigo-50 px-2 py-0.5 text-indigo-700 dark:bg-indigo-900/40 dark:text-indigo-300">
                    {{ k.group_name || '未绑定分组' }}
                  </span>
                </div>
              </div>
            </div>

            <div>
              <div class="mb-2 text-xs font-semibold text-gray-600 dark:text-gray-300">
                {{ t('trafficOverview.drawer.topAccountsTitle') }}
              </div>
              <div v-if="user.top_accounts.length === 0" class="text-xs text-gray-400">{{ t('common.noData') }}</div>
              <div v-else class="space-y-2.5">
                <div
                  v-for="a in user.top_accounts"
                  :key="a.account_id"
                  class="cursor-pointer rounded-lg border border-gray-100 p-2.5 hover:bg-gray-50 dark:border-dark-800 dark:hover:bg-dark-800/50"
                  @click="emit('switchAccount', a.account_id)"
                >
                  <div class="flex items-center justify-between text-xs">
                    <span class="font-medium text-gray-900 dark:text-white">
                      {{ a.account_name }} <span class="text-gray-400">({{ a.platform }})</span>
                    </span>
                    <span class="font-mono font-semibold text-emerald-600 dark:text-emerald-400">
                      ${{ a.actual_cost.toFixed(2) }} ({{ a.share_pct }}%)
                    </span>
                  </div>
                  <div class="mt-1.5 h-1.5 w-full overflow-hidden rounded-full bg-gray-100 dark:bg-dark-700">
                    <div class="h-full rounded-full bg-emerald-500" :style="{ width: `${Math.max(3, a.share_pct)}%` }" />
                  </div>
                </div>
              </div>
            </div>

            <div>
              <div class="mb-2 text-xs font-semibold text-gray-600 dark:text-gray-300">
                {{ t('trafficOverview.drawer.topModelsTitle') }}
              </div>
              <div class="space-y-1.5 text-xs">
                <div
                  v-for="m in user.top_models"
                  :key="m.model"
                  class="flex items-center justify-between rounded-lg bg-gray-50 px-3 py-2 dark:bg-dark-800/60"
                >
                  <span class="font-mono font-medium text-gray-800 dark:text-gray-200">{{ m.model }}</span>
                  <span class="text-gray-500 dark:text-gray-400">
                    {{ m.requests.toLocaleString() }} req · ${{ m.actual_cost.toFixed(2) }}
                  </span>
                </div>
              </div>
            </div>
          </template>
        </div>

        <!-- Footer Actions -->
        <div class="flex items-center justify-end gap-2 border-t border-gray-200 px-5 py-3.5 dark:border-dark-700">
          <button
            v-if="user"
            type="button"
            class="btn btn-secondary btn-sm"
            @click="emit('diagnoseUser', user.id)"
          >
            {{ t('trafficOverview.drawer.openDiagnose') }}
          </button>
          <button
            type="button"
            class="btn btn-primary btn-sm"
            @click="openLogs"
          >
            {{ t('trafficOverview.drawer.openUsageLogs') }}
          </button>
        </div>
      </div>
    </div>
  </Teleport>
</template>

<script setup lang="ts">
import { computed, reactive, ref, watch } from 'vue'
import { useI18n } from 'vue-i18n'
import Select from '@/components/common/Select.vue'
import {
  deleteUserGroupAccountAffinity,
  setUserGroupAccountAffinity,
} from '@/api/admin/dashboard'
import { useTrafficOverview } from '@/composables/useTrafficOverview'
import type {
  AccountHealthStatus,
  BalanceAlertLevel,
  StabilityStatus,
  TrafficAccountLedger,
  TrafficUserLedger,
} from '@/types/traffic'

const props = defineProps<{
  show: boolean
  account: TrafficAccountLedger | null
  user: TrafficUserLedger | null
}>()

const emit = defineEmits<{
  close: []
  switchUser: [userId: number]
  switchAccount: [accountId: number]
  diagnoseUser: [userId: number]
  viewLogs: [query: { user_id?: number; account_id?: number }]
  updated: []
}>()

const { t } = useI18n()
const { groups, allAccountsForSelect, loadOverview } = useTrafficOverview()

const busy = ref(false)
const feedback = ref<{ type: 'ok' | 'err'; text: string } | null>(null)
const migrateTargets = reactive<Record<string, number>>({})
const userPinTargets = reactive<Record<number, number>>({})
const addedGroupIds = ref<number[]>([])
const newGroupToAdd = ref<number | null>(null)

watch(
  () => [props.account?.id, props.user?.id, props.show],
  () => {
    feedback.value = null
    addedGroupIds.value = []
    newGroupToAdd.value = null
    Object.keys(userPinTargets).forEach((k) => delete userPinTargets[Number(k)])
    if (props.user?.pinned_accounts) {
      props.user.pinned_accounts.forEach((p) => {
        userPinTargets[p.group_id] = p.account_id
      })
    }
  },
  { immediate: true },
)

const userGroupPinRows = computed(() => {
  if (!props.user) return []
  const map = new Map<
    number,
    {
      groupId: number
      groupName: string
      pinnedAccountId?: number
      pinnedAccountName?: string
      assignedBy?: string
    }
  >()
  for (const p of props.user.pinned_accounts || []) {
    map.set(p.group_id, {
      groupId: p.group_id,
      groupName: p.group_name,
      pinnedAccountId: p.account_id,
      pinnedAccountName: p.account_name,
      assignedBy: p.assigned_by,
    })
  }
  for (const k of props.user.api_keys || []) {
    if (k.group_id && !map.has(k.group_id)) {
      map.set(k.group_id, {
        groupId: k.group_id,
        groupName: k.group_name || `#${k.group_id}`,
      })
    }
  }
  for (const gid of addedGroupIds.value) {
    if (!map.has(gid)) {
      const g = groups.value.find((item) => item.id === gid)
      if (g) {
        map.set(gid, { groupId: g.id, groupName: g.name })
      }
    }
  }
  return Array.from(map.values())
})

const extraGroupOptions = computed(() => {
  const existing = new Set(userGroupPinRows.value.map((r) => r.groupId))
  return groups.value
    .filter((g) => !existing.has(g.id))
    .map((g) => ({ value: g.id, label: `${g.name} (${g.platform})` }))
})

function addExtraGroup() {
  if (newGroupToAdd.value && !addedGroupIds.value.includes(newGroupToAdd.value)) {
    addedGroupIds.value = [...addedGroupIds.value, newGroupToAdd.value]
  }
  newGroupToAdd.value = null
}

function getGroupAccountOptions(groupName: string) {
  const inGroup = allAccountsForSelect.value.filter(
    (a) => a.group_names.includes(groupName) && a.status === 'active',
  )
  const pool = inGroup.length > 0 ? inGroup : allAccountsForSelect.value
  return pool.map((a) => ({
    value: a.id,
    label: `${a.name} (${a.bound_user_count ?? 0}人固定 · ${t(`trafficOverview.health.${a.health_status}`)})`,
  }))
}

function getOtherAccountOptions(groupName: string, currentAccountId: number) {
  return getGroupAccountOptions(groupName).filter((opt) => opt.value !== currentAccountId)
}

async function handlePinUser(userId: number, groupId: number, accountId: number) {
  if (!accountId) return
  busy.value = true
  feedback.value = null
  try {
    await setUserGroupAccountAffinity({ user_id: userId, group_id: groupId, account_id: accountId })
    await loadOverview()
    feedback.value = { type: 'ok', text: t('trafficOverview.affinity.bindSuccess') }
    emit('updated')
  } catch {
    feedback.value = { type: 'err', text: t('trafficOverview.affinity.actionFailed') }
  } finally {
    busy.value = false
  }
}

async function handleUnbindUser(userId: number, groupId: number) {
  busy.value = true
  feedback.value = null
  try {
    await deleteUserGroupAccountAffinity({ user_id: userId, group_id: groupId })
    await loadOverview()
    feedback.value = { type: 'ok', text: t('trafficOverview.affinity.unbindSuccess') }
    emit('updated')
  } catch {
    feedback.value = { type: 'err', text: t('trafficOverview.affinity.actionFailed') }
  } finally {
    busy.value = false
  }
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

function runwayClass(level: BalanceAlertLevel): string {
  if (level === 'critical') return 'font-semibold text-rose-600 dark:text-rose-400'
  if (level === 'warning') return 'font-medium text-amber-600 dark:text-amber-400'
  return 'text-gray-500 dark:text-gray-400'
}

function openLogs() {
  if (props.account) emit('viewLogs', { account_id: props.account.id })
  else if (props.user) emit('viewLogs', { user_id: props.user.id })
}
</script>
