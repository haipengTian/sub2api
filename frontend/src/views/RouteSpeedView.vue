<template>
  <AppLayout v-if="isAuthenticated">
    <div class="route-speed-page">
      <RouteSpeedContent embedded />
    </div>
  </AppLayout>

  <!-- Public standalone view for unauthenticated visitors -->
  <div v-else class="route-speed-page min-h-screen bg-gray-50 text-gray-900 dark:bg-dark-950 dark:text-white">
    <header class="credit-public-nav glass sticky top-0 z-30 border-b border-gray-200/60 dark:border-dark-800/80">
      <div class="mx-auto flex max-w-7xl items-center justify-between gap-4 px-4 py-3 sm:px-6">
        <RouterLink to="/home" class="flex min-w-0 items-center gap-3">
          <span class="flex h-9 w-9 shrink-0 items-center justify-center overflow-hidden rounded-xl bg-white shadow-sm ring-1 ring-gray-200 dark:bg-dark-800 dark:ring-dark-700">
            <img :src="siteLogo || '/logo.svg'" alt="Logo" class="h-full w-full object-contain" />
          </span>
          <span class="truncate text-base font-semibold text-gray-900 dark:text-white">{{ siteName }}</span>
        </RouterLink>

        <div class="flex shrink-0 items-center gap-2">
          <LocaleSwitcher />
          <button
            type="button"
            class="header-theme-toggle inline-flex h-8 w-8 items-center justify-center rounded-lg border border-gray-200 bg-white text-gray-600 transition-colors hover:bg-gray-50 hover:text-gray-900 dark:border-dark-700 dark:bg-dark-800 dark:text-dark-300 dark:hover:bg-dark-700 dark:hover:text-white"
            :title="isDark ? t('nav.lightMode') : t('nav.darkMode')"
            :aria-label="isDark ? t('nav.lightMode') : t('nav.darkMode')"
            @click="toggleDark"
          >
            <Icon :name="isDark ? 'sun' : 'moon'" size="sm" aria-hidden="true" />
          </button>
          <RouterLink
            :to="{ path: '/login', query: { redirect: '/speed-test' } }"
            class="btn btn-primary btn-sm"
          >
            {{ t('home.login') }}
          </RouterLink>
        </div>
      </div>
    </header>

    <main class="credit-public-main mx-auto max-w-7xl px-4 py-6 sm:px-6 sm:py-8">
      <RouteSpeedContent />
    </main>
  </div>
</template>

<script setup lang="ts">
import { computed } from 'vue'
import { useI18n } from 'vue-i18n'
import { RouterLink } from 'vue-router'
import AppLayout from '@/components/layout/AppLayout.vue'
import LocaleSwitcher from '@/components/common/LocaleSwitcher.vue'
import Icon from '@/components/icons/Icon.vue'
import RouteSpeedContent from '@/components/custom/RouteSpeedContent.vue'
import { useAppearance } from '@/composables/useAppearance'
import { useAppStore } from '@/stores/app'
import { useAuthStore } from '@/stores/auth'
import { sanitizeUrl } from '@/utils/url'

const { t } = useI18n()
const appStore = useAppStore()
const authStore = useAuthStore()
const { isDark, toggleDark } = useAppearance()

const isAuthenticated = computed(() => authStore.isAuthenticated)
const settings = computed(() => appStore.cachedPublicSettings)
const siteName = computed(() => settings.value?.site_name || 'Sub2API')
const siteLogo = computed(() =>
  sanitizeUrl(settings.value?.site_logo || '', { allowRelative: true, allowDataUrl: true })
)
</script>
