<template>
  <AppLayout>
    <div class="mx-auto max-w-5xl space-y-6">
      <!-- Unified Wallet Hero Cards -->
      <div class="grid grid-cols-1 gap-4 md:grid-cols-3">
        <div
          class="relative overflow-hidden rounded-2xl bg-gradient-to-br from-emerald-600 to-teal-700 p-6 text-white shadow-sm md:col-span-2"
        >
          <div class="flex flex-wrap items-center justify-between gap-4">
            <div>
              <p class="text-xs font-medium text-emerald-100">
                {{ t('wallet.availableBalance') }}
              </p>
              <p class="mt-2 font-mono text-4xl font-bold tracking-tight">
                ${{ (user?.balance ?? 0).toFixed(2) }}
              </p>
            </div>
            <button
              v-if="paymentEnabled"
              type="button"
              class="rounded-xl bg-white px-4 py-2 text-sm font-semibold text-emerald-700 shadow-sm transition-colors hover:bg-emerald-50"
              @click="selectTab('recharge')"
            >
              + {{ t('wallet.tabs.recharge') }}
            </button>
          </div>
        </div>

        <div
          v-if="affiliateEnabled"
          class="card flex flex-col justify-between p-6"
        >
          <div>
            <p class="text-xs font-medium text-gray-500 dark:text-dark-400">
              {{ t('wallet.affiliateBalance') }}
            </p>
            <p class="mt-2 font-mono text-2xl font-bold text-gray-900 dark:text-white">
              ${{ affiliateQuota.toFixed(2) }}
            </p>
          </div>
          <button
            type="button"
            class="mt-3 text-left text-xs font-medium text-primary-600 hover:underline dark:text-primary-400"
            @click="selectTab('affiliate')"
          >
            {{ t('wallet.affiliateHint') }} →
          </button>
        </div>
      </div>

      <!-- Unified Wallet Tab Bar -->
      <div class="flex flex-wrap items-center gap-1.5 border-b border-gray-200 pb-3 dark:border-dark-700">
        <button
          v-for="tab in visibleTabs"
          :key="tab.key"
          type="button"
          class="rounded-lg px-4 py-2 text-sm font-medium transition-colors"
          :class="activeTab === tab.key
            ? 'bg-primary-600 text-white shadow-sm'
            : 'bg-gray-100 text-gray-600 hover:bg-gray-200 hover:text-gray-900 dark:bg-dark-800 dark:text-gray-300 dark:hover:bg-dark-700 dark:hover:text-white'"
          @click="selectTab(tab.key)"
        >
          {{ tab.label }}
        </button>
      </div>

      <!-- Active Tab Content -->
      <div>
        <PaymentView v-if="activeTab === 'recharge'" embedded />
        <RedeemView v-else-if="activeTab === 'redeem'" embedded />
        <UserOrdersView
          v-else-if="activeTab === 'orders'"
          embedded
          @switch-recharge="selectTab('recharge')"
        />
        <AffiliateView
          v-else-if="activeTab === 'affiliate'"
          embedded
          @transferred="loadAffiliateQuota"
        />
      </div>
    </div>
  </AppLayout>
</template>

<script setup lang="ts">
import { computed, onMounted, ref, watch } from 'vue'
import { useI18n } from 'vue-i18n'
import { useRoute, useRouter } from 'vue-router'
import AppLayout from '@/components/layout/AppLayout.vue'
import PaymentView from '@/views/user/PaymentView.vue'
import RedeemView from '@/views/user/RedeemView.vue'
import UserOrdersView from '@/views/user/UserOrdersView.vue'
import AffiliateView from '@/views/user/AffiliateView.vue'
import { getAffiliateDetail } from '@/api/user'
import { useAppStore } from '@/stores/app'
import { useAuthStore } from '@/stores/auth'
import { FeatureFlags, resolveFeatureFlag } from '@/utils/featureFlags'

type WalletTabKey = 'recharge' | 'redeem' | 'orders' | 'affiliate'

const { t } = useI18n()
const route = useRoute()
const router = useRouter()
const appStore = useAppStore()
const authStore = useAuthStore()

const user = computed(() => authStore.user)
const paymentEnabled = computed(() => resolveFeatureFlag(appStore.cachedPublicSettings, FeatureFlags.payment) !== false)
const affiliateEnabled = computed(() => resolveFeatureFlag(appStore.cachedPublicSettings, FeatureFlags.affiliate) !== false)

const affiliateQuota = ref(0)

const visibleTabs = computed(() => {
  const list: Array<{ key: WalletTabKey; label: string }> = []
  if (paymentEnabled.value) {
    list.push({ key: 'recharge', label: t('wallet.tabs.recharge') })
  }
  list.push({ key: 'redeem', label: t('wallet.tabs.redeem') })
  if (paymentEnabled.value) {
    list.push({ key: 'orders', label: t('wallet.tabs.orders') })
  }
  if (affiliateEnabled.value) {
    list.push({ key: 'affiliate', label: t('wallet.tabs.affiliate') })
  }
  return list
})

function resolveTabFromQuery(): WalletTabKey {
  const raw = String(route.query.tab || '').toLowerCase()
  if (visibleTabs.value.some((item) => item.key === raw)) {
    return raw as WalletTabKey
  }
  return visibleTabs.value[0]?.key || 'redeem'
}

const activeTab = ref<WalletTabKey>(resolveTabFromQuery())

function selectTab(key: WalletTabKey) {
  activeTab.value = key
  if (route.query.tab !== key) {
    router.replace({ path: '/wallet', query: { ...route.query, tab: key } })
  }
}

watch(
  () => [route.query.tab, visibleTabs.value.length],
  () => {
    const target = resolveTabFromQuery()
    if (activeTab.value !== target) {
      activeTab.value = target
    }
  },
)

async function loadAffiliateQuota() {
  if (!affiliateEnabled.value) {
    affiliateQuota.value = 0
    return
  }
  try {
    const aff = await getAffiliateDetail()
    affiliateQuota.value = Number(aff.aff_quota) || 0
  } catch {
    affiliateQuota.value = 0
  }
}

watch(
  affiliateEnabled,
  (enabled) => {
    if (enabled) {
      void loadAffiliateQuota()
    } else {
      affiliateQuota.value = 0
    }
  },
  { immediate: true },
)

onMounted(async () => {
  await authStore.refreshUser().catch(() => {})
})
</script>
