<template>
  <AppLayout>
    <div class="space-y-5">
      <TrafficFilterBar />

      <!-- Group Anti-Risk Affinity Policy & One-Click Rebalance Strip -->
      <div v-if="visiblePolicyGroups.length > 0" class="card p-4">
        <div class="flex flex-wrap items-start justify-between gap-2">
          <div>
            <h3 class="text-sm font-semibold text-gray-900 dark:text-white">
              {{ t('trafficOverview.affinity.title') }}
            </h3>
            <p class="mt-0.5 text-xs text-gray-500 dark:text-gray-400">
              {{ t('trafficOverview.affinity.subtitle') }}
            </p>
          </div>
          <div
            v-if="policyBanner"
            class="rounded-lg px-3 py-1.5 text-xs font-medium"
            :class="policyBanner.type === 'ok'
              ? 'bg-emerald-50 text-emerald-700 ring-1 ring-emerald-200 dark:bg-emerald-950/40 dark:text-emerald-300 dark:ring-emerald-900'
              : 'bg-rose-50 text-rose-700 ring-1 ring-rose-200 dark:bg-rose-950/40 dark:text-rose-300 dark:ring-rose-900'"
          >
            {{ policyBanner.text }}
          </div>
        </div>

        <div class="mt-3 grid grid-cols-1 gap-2.5 sm:grid-cols-2 2xl:grid-cols-4">
          <div
            v-for="g in visiblePolicyGroups"
            :key="g.id"
            class="flex flex-col justify-between gap-2.5 rounded-xl border p-3 transition-colors"
            :class="g.affinity_enabled
              ? 'border-emerald-200 bg-emerald-50/40 dark:border-emerald-900/50 dark:bg-emerald-950/20'
              : 'border-gray-200 bg-gray-50/60 dark:border-dark-700 dark:bg-dark-800/40'"
          >
            <div class="flex items-center justify-between gap-2">
              <div class="min-w-0">
                <div class="truncate text-xs font-semibold text-gray-900 dark:text-white">
                  {{ g.name }}
                </div>
                <div class="mt-0.5 text-[11px] text-gray-500 dark:text-gray-400">
                  {{ g.platform }} · {{ g.rate_multiplier }}x ·
                  {{ t('trafficOverview.affinity.boundCount', { count: g.bound_users_count ?? 0 }) }}
                </div>
              </div>
              <span
                class="shrink-0 rounded-full px-2 py-0.5 text-[11px] font-medium"
                :class="g.affinity_enabled
                  ? 'bg-emerald-100 text-emerald-700 dark:bg-emerald-900/50 dark:text-emerald-300'
                  : 'bg-gray-200 text-gray-600 dark:bg-dark-700 dark:text-gray-400'"
              >
                {{ g.affinity_enabled ? t('trafficOverview.affinity.enabled') : t('trafficOverview.affinity.disabled') }}
              </span>
            </div>

            <div class="flex items-center gap-2">
              <button
                type="button"
                class="flex-1 whitespace-nowrap rounded-lg px-2.5 py-1.5 text-xs font-medium transition-colors disabled:opacity-50"
                :class="g.affinity_enabled
                  ? 'border border-gray-300 bg-white text-gray-700 hover:bg-gray-100 dark:border-dark-600 dark:bg-dark-800 dark:text-gray-200 dark:hover:bg-dark-700'
                  : 'bg-primary-600 text-white hover:bg-primary-700'"
                :disabled="busyGroupId === g.id"
                @click="toggleGroupAffinity(g)"
              >
                {{ g.affinity_enabled ? t('trafficOverview.affinity.toggleDisable') : t('trafficOverview.affinity.toggleEnable') }}
              </button>
              <button
                type="button"
                class="whitespace-nowrap rounded-lg border border-indigo-200 bg-white px-2.5 py-1.5 text-xs font-medium text-indigo-700 hover:bg-indigo-50 disabled:opacity-50 dark:border-indigo-800 dark:bg-dark-800 dark:text-indigo-300 dark:hover:bg-indigo-950/40"
                :disabled="busyGroupId === g.id"
                @click="rebalanceGroup(g)"
              >
                {{ busyGroupId === g.id ? t('trafficOverview.affinity.rebalancing') : t('trafficOverview.affinity.rebalance') }}
              </button>
            </div>
          </div>
        </div>
      </div>

      <!-- Interactive 3-Column Flow Diagram -->
      <TrafficFlowSankey
        :flow="overview?.flow || emptyFlow"
        v-model:metric="flowMetric"
        :top-n="topN"
        :loading="loading"
        @update:top-n="setTopN"
        @inspect-user="openUserDrawer"
        @inspect-account="openAccountDrawer"
        @view-logs="jumpToUsageLogs"
      />

      <!-- Straightforward Paginated User -> Group -> Account Route Breakdown Table -->
      <div class="card overflow-hidden">
        <div class="flex flex-wrap items-center justify-between gap-2 border-b border-gray-200 px-5 py-3.5 dark:border-dark-700">
          <div>
            <h3 class="text-sm font-semibold text-gray-900 dark:text-white">
              {{ t('trafficOverview.routingTable.title') }}
            </h3>
            <p class="mt-0.5 text-xs text-gray-500 dark:text-gray-400">
              {{ t('trafficOverview.routingTable.subtitle') }}
            </p>
          </div>
          <input
            v-model.trim="pathSearch"
            type="text"
            class="input h-8 w-64 text-xs"
            :placeholder="t('trafficOverview.routingTable.searchPlaceholder')"
          />
        </div>

        <div class="overflow-x-auto">
          <table class="min-w-full divide-y divide-gray-200 text-xs dark:divide-dark-700">
            <thead class="bg-gray-50 text-left text-gray-500 dark:bg-dark-800/60 dark:text-gray-400">
              <tr>
                <th class="px-4 py-2.5">{{ t('trafficOverview.routingTable.user') }}</th>
                <th class="px-4 py-2.5">{{ t('trafficOverview.routingTable.group') }}</th>
                <th class="px-4 py-2.5">{{ t('trafficOverview.routingTable.account') }}</th>
                <th class="px-4 py-2.5">{{ t('trafficOverview.routingTable.requests') }}</th>
                <th class="px-4 py-2.5">{{ t('trafficOverview.routingTable.share') }}</th>
                <th class="px-4 py-2.5">{{ t('trafficOverview.routingTable.revenueCost') }}</th>
                <th class="px-4 py-2.5 text-right">{{ t('trafficOverview.accountTable.actions') }}</th>
              </tr>
            </thead>
            <tbody class="divide-y divide-gray-100 dark:divide-dark-800">
              <tr
                v-for="row in pagedPathRows"
                :key="row.key"
                class="transition-colors hover:bg-gray-50 dark:hover:bg-dark-800/50"
              >
                <td class="px-4 py-2.5">
                  <button
                    type="button"
                    class="font-medium text-blue-600 hover:underline dark:text-blue-400"
                    @click="openUserDrawer(row.userId)"
                  >
                    {{ row.userName }}
                  </button>
                </td>
                <td class="px-4 py-2.5">
                  <span class="rounded bg-indigo-50 px-2 py-0.5 font-medium text-indigo-700 dark:bg-indigo-900/30 dark:text-indigo-300">
                    {{ row.groupName }}
                  </span>
                </td>
                <td class="px-4 py-2.5">
                  <button
                    type="button"
                    class="font-medium text-emerald-700 hover:underline dark:text-emerald-400"
                    @click="openAccountDrawer(row.accountId)"
                  >
                    {{ row.accountName }}
                  </button>
                </td>
                <td class="whitespace-nowrap px-4 py-2.5 font-mono text-gray-800 dark:text-gray-200">
                  {{ row.requests.toLocaleString() }}
                </td>
                <td class="whitespace-nowrap px-4 py-2.5">
                  <div class="flex items-center gap-2">
                    <div class="h-1.5 w-20 overflow-hidden rounded-full bg-gray-100 dark:bg-dark-700">
                      <div class="h-full rounded-full bg-primary-500" :style="{ width: `${Math.max(3, row.sharePct)}%` }" />
                    </div>
                    <span class="font-mono text-gray-600 dark:text-gray-300">{{ row.sharePct }}%</span>
                  </div>
                </td>
                <td class="whitespace-nowrap px-4 py-2.5 font-mono">
                  <span class="text-emerald-600 dark:text-emerald-400">${{ row.actualCost.toFixed(2) }}</span>
                  <span class="mx-1 text-gray-400">/</span>
                  <span class="text-orange-500">${{ row.accountCost.toFixed(2) }}</span>
                </td>
                <td class="whitespace-nowrap px-4 py-2.5 text-right">
                  <button
                    type="button"
                    class="rounded px-2 py-1 text-primary-600 hover:bg-primary-50 dark:text-primary-400 dark:hover:bg-primary-900/30"
                    @click="jumpToUsageLogs({ user_id: row.userId, group_id: row.groupId || undefined, account_id: row.accountId })"
                  >
                    {{ t('trafficOverview.accountTable.viewLogs') }}
                  </button>
                </td>
              </tr>
              <tr v-if="pagedPathRows.length === 0">
                <td colspan="7" class="px-4 py-8 text-center text-gray-400">{{ t('common.noData') }}</td>
              </tr>
            </tbody>
          </table>
        </div>

        <!-- Pagination Footer -->
        <div
          v-if="filteredPathRows.length > pageSize"
          class="flex items-center justify-between border-t border-gray-200 px-5 py-2.5 text-xs text-gray-600 dark:border-dark-700 dark:text-gray-400"
        >
          <span>
            {{
              t('trafficOverview.routingTable.pageSummary', {
                page: currentPage,
                totalPages,
                total: filteredPathRows.length,
              })
            }}
          </span>
          <div class="flex items-center gap-2">
            <button
              type="button"
              class="rounded-md border border-gray-200 px-2.5 py-1 hover:bg-gray-50 disabled:opacity-40 dark:border-dark-600 dark:hover:bg-dark-800"
              :disabled="currentPage <= 1"
              @click="currentPage--"
            >
              {{ t('trafficOverview.routingTable.prevPage') }}
            </button>
            <button
              type="button"
              class="rounded-md border border-gray-200 px-2.5 py-1 hover:bg-gray-50 disabled:opacity-40 dark:border-dark-600 dark:hover:bg-dark-800"
              :disabled="currentPage >= totalPages"
              @click="currentPage++"
            >
              {{ t('trafficOverview.routingTable.nextPage') }}
            </button>
          </div>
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
import { computed, onMounted, ref, watch } from 'vue'
import { useI18n } from 'vue-i18n'
import { useRouter } from 'vue-router'
import AppLayout from '@/components/layout/AppLayout.vue'
import TrafficFilterBar from '@/components/admin/traffic/TrafficFilterBar.vue'
import TrafficFlowSankey from '@/components/admin/traffic/TrafficFlowSankey.vue'
import TrafficEntityDrawer from '@/components/admin/traffic/TrafficEntityDrawer.vue'
import {
  rebalanceGroupAffinities,
  setGroupAffinityPolicy,
} from '@/api/admin/dashboard'
import { useTrafficOverview } from '@/composables/useTrafficOverview'
import type {
  TrafficFlowGraph,
  TrafficGroupOption,
  TrafficMetricKey,
} from '@/types/traffic'

const { t } = useI18n()
const router = useRouter()
const {
  startDate,
  endDate,
  selectedGroupId,
  topN,
  loading,
  overview,
  groups,
  accounts,
  users,
  setTopN,
  loadOverview,
  ensureLoaded,
} = useTrafficOverview()

const flowMetric = ref<TrafficMetricKey>('actual_cost')
const pathSearch = ref('')
const currentPage = ref(1)
const pageSize = 15

const drawerAccountId = ref<number | null>(null)
const drawerUserId = ref<number | null>(null)
const busyGroupId = ref<number | null>(null)
const policyBanner = ref<{ type: 'ok' | 'err'; text: string } | null>(null)

const drawerAccount = computed(() =>
  drawerAccountId.value ? accounts.value.find((a) => a.id === drawerAccountId.value) || null : null,
)
const drawerUser = computed(() =>
  drawerUserId.value ? users.value.find((u) => u.id === drawerUserId.value) || null : null,
)

const visiblePolicyGroups = computed(() => {
  if (selectedGroupId.value > 0) {
    return groups.value.filter((g) => g.id === selectedGroupId.value)
  }
  return groups.value
})

const emptyFlow: TrafficFlowGraph = {
  users: [],
  groups: [],
  accounts: [],
  user_group_links: [],
  group_account_links: [],
  paths: [],
  all_paths: [],
}

const pathRows = computed(() => {
  const flow = overview.value?.flow
  if (!flow) return []
  const rawPaths = flow.all_paths && flow.all_paths.length > 0 ? flow.all_paths : flow.paths

  const uMap = new Map<number, string>()
  users.value.forEach((u) => uMap.set(u.id, u.username || u.email || `#${u.id}`))
  flow.users.forEach((u) => {
    if (!uMap.has(u.id)) uMap.set(u.id, u.username || u.email || `#${u.id}`)
  })

  const gMap = new Map<number, string>()
  groups.value.forEach((g) => gMap.set(g.id, g.name))
  flow.groups.forEach((g) => {
    if (!gMap.has(g.id)) gMap.set(g.id, g.name)
  })

  const aMap = new Map<number, string>()
  accounts.value.forEach((a) => aMap.set(a.id, a.name))
  flow.accounts.forEach((a) => {
    if (!aMap.has(a.id)) aMap.set(a.id, a.name)
  })

  const totalCost = rawPaths.reduce((s, p) => s + p.actual_cost, 0)
  const totalReqs = rawPaths.reduce((s, p) => s + p.requests, 0)

  return [...rawPaths]
    .filter((p) => p.user_id > 0 && p.account_id > 0)
    .sort((a, b) => b.actual_cost - a.actual_cost || b.requests - a.requests)
    .map((p) => {
      const sharePct = totalCost > 0
        ? Math.round((p.actual_cost / totalCost) * 1000) / 10
        : totalReqs > 0
          ? Math.round((p.requests / totalReqs) * 1000) / 10
          : 0
      return {
        key: `${p.user_id}-${p.group_id}-${p.account_id}`,
        userId: p.user_id,
        groupId: p.group_id,
        accountId: p.account_id,
        userName: uMap.get(p.user_id) || `#${p.user_id}`,
        groupName: gMap.get(p.group_id) || '未分组',
        accountName: aMap.get(p.account_id) || `#${p.account_id}`,
        requests: p.requests,
        actualCost: p.actual_cost,
        accountCost: p.account_cost,
        sharePct,
      }
    })
})

const filteredPathRows = computed(() => {
  const q = pathSearch.value.toLowerCase()
  if (!q) return pathRows.value
  return pathRows.value.filter(
    (r) =>
      r.userName.toLowerCase().includes(q)
      || r.groupName.toLowerCase().includes(q)
      || r.accountName.toLowerCase().includes(q),
  )
})

const totalPages = computed(() => Math.max(1, Math.ceil(filteredPathRows.value.length / pageSize)))

const pagedPathRows = computed(() => {
  const start = (currentPage.value - 1) * pageSize
  return filteredPathRows.value.slice(start, start + pageSize)
})

watch([pathSearch, () => overview.value], () => {
  currentPage.value = 1
})

async function toggleGroupAffinity(group: TrafficGroupOption) {
  busyGroupId.value = group.id
  policyBanner.value = null
  try {
    await setGroupAffinityPolicy({
      group_id: group.id,
      enabled: !group.affinity_enabled,
      max_users_per_account: group.max_users_per_account || 0,
    })
    await loadOverview()
    policyBanner.value = {
      type: 'ok',
      text: t('trafficOverview.affinity.policyUpdated', { group: group.name }),
    }
  } catch {
    policyBanner.value = { type: 'err', text: t('trafficOverview.affinity.actionFailed') }
  } finally {
    busyGroupId.value = null
  }
}

async function rebalanceGroup(group: TrafficGroupOption) {
  busyGroupId.value = group.id
  policyBanner.value = null
  try {
    const res = await rebalanceGroupAffinities({ group_id: group.id, preserve_manual: true })
    await loadOverview()
    policyBanner.value = {
      type: 'ok',
      text: t('trafficOverview.affinity.rebalanceResult', {
        group: group.name,
        accounts: res.healthy_accounts,
        total: res.total_users_balanced,
        reassigned: res.reassigned_count,
        preserved: res.preserved_manual,
      }),
    }
  } catch {
    policyBanner.value = { type: 'err', text: t('trafficOverview.affinity.actionFailed') }
  } finally {
    busyGroupId.value = null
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

function jumpToUsageLogs(query: { user_id?: number; group_id?: number; account_id?: number }) {
  closeDrawer()
  router.push({
    path: '/admin/usage',
    query: {
      start_date: startDate.value,
      end_date: endDate.value,
      ...(query.user_id ? { user_id: String(query.user_id) } : {}),
      ...(query.group_id ? { group_id: String(query.group_id) } : {}),
      ...(query.account_id ? { account_id: String(query.account_id) } : {}),
    },
  })
}

onMounted(() => {
  ensureLoaded()
})
</script>
