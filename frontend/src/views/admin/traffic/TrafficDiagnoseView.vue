<template>
  <AppLayout>
    <div class="space-y-5">
      <div class="card overflow-hidden">
        <RouteDiagnosePanel
          :users="users"
          :groups="groups"
          :models="models"
          :initial-user-id="initialUserId"
          :initial-group-id="initialGroupId"
          :initial-model="initialModel"
          @inspect-account="openAccountDrawer"
        />
      </div>

      <TrafficEntityDrawer
        :show="drawerAccount !== null || drawerUser !== null"
        :account="drawerAccount"
        :user="drawerUser"
        @close="closeDrawer"
        @switch-user="openUserDrawer"
        @switch-account="openAccountDrawer"
        @diagnose-user="onSwitchDiagnoseUser"
        @view-logs="jumpToUsageLogs"
      />
    </div>
  </AppLayout>
</template>

<script setup lang="ts">
import { computed, onMounted, ref } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import AppLayout from '@/components/layout/AppLayout.vue'
import RouteDiagnosePanel from '@/components/admin/traffic/RouteDiagnosePanel.vue'
import TrafficEntityDrawer from '@/components/admin/traffic/TrafficEntityDrawer.vue'
import { useTrafficOverview } from '@/composables/useTrafficOverview'
import type { TrafficAccountLedger, TrafficUserLedger } from '@/types/traffic'

const route = useRoute()
const router = useRouter()
const { startDate, endDate, accounts, users, groups, models, ensureLoaded } = useTrafficOverview()

const drawerAccount = ref<TrafficAccountLedger | null>(null)
const drawerUser = ref<TrafficUserLedger | null>(null)

const initialUserId = computed(() => {
  const n = Number(route.query.user_id || 0)
  return Number.isFinite(n) && n > 0 ? n : 0
})
const initialGroupId = computed(() => {
  const n = Number(route.query.group_id || 0)
  return Number.isFinite(n) && n > 0 ? n : 0
})
const initialModel = computed(() => (typeof route.query.model === 'string' ? route.query.model : ''))

function openAccountDrawer(accountId: number) {
  drawerUser.value = null
  drawerAccount.value = accounts.value.find((a) => a.id === accountId) || null
}

function openUserDrawer(userId: number) {
  drawerAccount.value = null
  drawerUser.value = users.value.find((u) => u.id === userId) || null
}

function closeDrawer() {
  drawerAccount.value = null
  drawerUser.value = null
}

function onSwitchDiagnoseUser(userId: number) {
  closeDrawer()
  router.replace({ path: '/admin/traffic/diagnose', query: { user_id: String(userId) } })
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
