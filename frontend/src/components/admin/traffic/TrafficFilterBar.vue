<template>
  <div class="card p-4">
    <div class="flex flex-wrap items-center gap-2.5">
      <div class="inline-flex rounded-lg bg-gray-100 p-0.5 dark:bg-dark-800" role="group">
        <button
          v-for="preset in timePresets"
          :key="preset.key"
          type="button"
          class="rounded-md px-2.5 py-1.5 text-xs font-medium transition-colors"
          :class="activePreset === preset.key
            ? 'bg-white text-primary-600 shadow-sm dark:bg-dark-700 dark:text-primary-400'
            : 'text-gray-600 hover:text-gray-900 dark:text-gray-400 dark:hover:text-gray-200'"
          @click="applyPreset(preset.key)"
        >
          {{ preset.label }}
        </button>
      </div>

      <DateRangePicker
        v-model:start-date="startDate"
        v-model:end-date="endDate"
        @change="onCustomDateChange"
      />

      <div class="w-32">
        <Select
          v-model="selectedPlatform"
          :options="platformOptions"
          @change="loadOverview"
        />
      </div>

      <div class="w-40">
        <Select
          v-model="selectedGroupId"
          :options="groupOptions"
          searchable="auto"
          @change="loadOverview"
        />
      </div>

      <div class="w-40">
        <Select
          v-model="selectedModel"
          :options="modelOptions"
          searchable="auto"
          @change="loadOverview"
        />
      </div>

      <div class="w-44">
        <Select
          v-model="selectedUserId"
          :options="userOptions"
          searchable="auto"
          @change="loadOverview"
        />
      </div>

      <div class="w-44">
        <Select
          v-model="selectedAccountId"
          :options="accountOptions"
          searchable="auto"
          @change="loadOverview"
        />
      </div>

      <button
        v-if="selectedUserId > 0 || selectedAccountId > 0"
        type="button"
        class="rounded-lg border border-primary-200 bg-primary-50 px-2.5 py-1.5 text-xs font-medium text-primary-700 hover:bg-primary-100 dark:border-primary-800 dark:bg-primary-950/40 dark:text-primary-300"
        @click="clearFocus"
      >
        {{ t('trafficOverview.filters.clearFocus') }}
      </button>

      <button
        type="button"
        class="btn btn-secondary btn-sm ml-auto"
        :disabled="loading"
        @click="loadOverview"
      >
        {{ loading ? t('common.loading') : t('common.refresh') }}
      </button>
    </div>
  </div>
</template>

<script setup lang="ts">
import { computed } from 'vue'
import { useI18n } from 'vue-i18n'
import DateRangePicker from '@/components/common/DateRangePicker.vue'
import Select from '@/components/common/Select.vue'
import { useTrafficOverview } from '@/composables/useTrafficOverview'

const { t } = useI18n()
const {
  activePreset,
  startDate,
  endDate,
  selectedPlatform,
  selectedGroupId,
  selectedModel,
  selectedUserId,
  selectedAccountId,
  loading,
  groups,
  models,
  allUsersForSelect,
  allAccountsForSelect,
  applyPreset,
  onCustomDateChange,
  clearFocus,
  loadOverview,
} = useTrafficOverview()

const timePresets = computed(() => [
  { key: 'today' as const, label: t('trafficOverview.presets.today') },
  { key: 'last24h' as const, label: t('trafficOverview.presets.last24h') },
  { key: 'last7d' as const, label: t('trafficOverview.presets.last7d') },
  { key: 'last30d' as const, label: t('trafficOverview.presets.last30d') },
])

const platformOptions = computed(() => [
  { value: '', label: t('trafficOverview.filters.allPlatforms') },
  { value: 'openai', label: 'OpenAI' },
  { value: 'anthropic', label: 'Anthropic' },
  { value: 'gemini', label: 'Gemini' },
  { value: 'antigravity', label: 'Antigravity' },
  { value: 'grok', label: 'Grok' },
])

const groupOptions = computed(() => [
  { value: 0, label: t('trafficOverview.filters.allGroups') },
  ...groups.value.map((g) => ({
    value: g.id,
    label: `${g.name} (${g.rate_multiplier}x)`,
  })),
])

const modelOptions = computed(() => [
  { value: '', label: t('trafficOverview.filters.allModels') },
  ...models.value.map((m) => ({ value: m, label: m })),
])

const userOptions = computed(() => [
  { value: 0, label: t('trafficOverview.filters.allUsers') },
  ...allUsersForSelect.value.map((u) => ({
    value: u.id,
    label: `${u.username || u.email} (#${u.id})`,
  })),
])

const accountOptions = computed(() => [
  { value: 0, label: t('trafficOverview.filters.allAccounts') },
  ...allAccountsForSelect.value.map((a) => ({
    value: a.id,
    label: `${a.name} (${a.platform})`,
  })),
])
</script>
