import { computed, ref } from 'vue'
import { getTrafficOverview } from '@/api/admin/dashboard'
import type {
  TrafficAccountLedger,
  TrafficOverviewResponse,
  TrafficUserLedger,
} from '@/types/traffic'

export type TrafficPresetKey = 'today' | 'last24h' | 'last7d' | 'last30d' | 'custom'

function formatDate(d: Date): string {
  const y = d.getFullYear()
  const m = String(d.getMonth() + 1).padStart(2, '0')
  const day = String(d.getDate()).padStart(2, '0')
  return `${y}-${m}-${day}`
}

const now = new Date()
const activePreset = ref<TrafficPresetKey>('last7d')
const startDate = ref(formatDate(new Date(now.getTime() - 6 * 86400 * 1000)))
const endDate = ref(formatDate(now))
const selectedPlatform = ref('')
const selectedGroupId = ref(0)
const selectedModel = ref('')
const selectedUserId = ref(0)
const selectedAccountId = ref(0)
const topN = ref(8)

const loading = ref(false)
const overview = ref<TrafficOverviewResponse | null>(null)
const loadedOnce = ref(false)
const cachedUsers = ref<TrafficUserLedger[]>([])
const cachedAccounts = ref<TrafficAccountLedger[]>([])

export function useTrafficOverview() {
  function applyPreset(key: Exclude<TrafficPresetKey, 'custom'>) {
    activePreset.value = key
    const end = new Date()
    const start = new Date(end)
    if (key === 'last24h') start.setDate(end.getDate() - 1)
    else if (key === 'last7d') start.setDate(end.getDate() - 6)
    else if (key === 'last30d') start.setDate(end.getDate() - 29)
    startDate.value = formatDate(start)
    endDate.value = formatDate(end)
    return loadOverview()
  }

  function onCustomDateChange() {
    activePreset.value = 'custom'
    return loadOverview()
  }

  function clearFocus() {
    selectedUserId.value = 0
    selectedAccountId.value = 0
    return loadOverview()
  }

  function setTopN(n: number) {
    topN.value = n
    return loadOverview()
  }

  async function loadOverview() {
    loading.value = true
    try {
      const resp = await getTrafficOverview({
        start_date: startDate.value,
        end_date: endDate.value,
        timezone: Intl.DateTimeFormat().resolvedOptions().timeZone,
        platform: selectedPlatform.value || undefined,
        group_id: selectedGroupId.value || undefined,
        model: selectedModel.value || undefined,
        user_id: selectedUserId.value || undefined,
        account_id: selectedAccountId.value || undefined,
        top_users: topN.value,
        top_accounts: topN.value,
      })
      overview.value = resp
      if (!selectedUserId.value && resp.users.length > 0) {
        cachedUsers.value = resp.users
      } else if (cachedUsers.value.length === 0) {
        cachedUsers.value = resp.users
      }
      if (!selectedAccountId.value && resp.accounts.length > 0) {
        cachedAccounts.value = resp.accounts
      } else if (cachedAccounts.value.length === 0) {
        cachedAccounts.value = resp.accounts
      }
      loadedOnce.value = true
    } finally {
      loading.value = false
    }
  }

  async function ensureLoaded() {
    if (!loadedOnce.value && !loading.value) {
      await loadOverview()
    }
  }

  const models = computed(() => overview.value?.models || [])
  const groups = computed(() => overview.value?.groups || [])
  const accounts = computed(() => overview.value?.accounts || [])
  const users = computed(() => overview.value?.users || [])
  const allAccountsForSelect = computed(() =>
    cachedAccounts.value.length >= accounts.value.length ? cachedAccounts.value : accounts.value,
  )
  const allUsersForSelect = computed(() =>
    cachedUsers.value.length >= users.value.length ? cachedUsers.value : users.value,
  )

  return {
    activePreset,
    startDate,
    endDate,
    selectedPlatform,
    selectedGroupId,
    selectedModel,
    selectedUserId,
    selectedAccountId,
    topN,
    loading,
    overview,
    models,
    groups,
    accounts,
    users,
    allAccountsForSelect,
    allUsersForSelect,
    applyPreset,
    onCustomDateChange,
    clearFocus,
    setTopN,
    loadOverview,
    ensureLoaded,
  }
}
