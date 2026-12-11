<template>
  <section
    class="plaza-group-panel overflow-hidden rounded-2xl border border-dashed border-gray-200 bg-white dark:border-dark-700 dark:bg-dark-800/50"
  >
    <!-- 分组头部:名称/平台/倍率/省比/模型数 + 快捷操作与折叠 -->
    <header
      class="plaza-group-header px-5 py-4"
      :class="{ 'border-b border-dashed border-gray-200 dark:border-dark-700/80': !collapsed }"
    >
      <div class="flex flex-wrap items-center justify-between gap-3">
        <div class="flex min-w-0 flex-wrap items-center gap-2">
          <GroupBadge
            :name="group.name"
            :platform="group.platform as GroupPlatform"
            :subscription-type="(group.subscription_type || 'standard') as SubscriptionType"
            :rate-multiplier="group.rate_multiplier"
            :user-rate-multiplier="group.user_rate_multiplier ?? null"
            :peak-rate-enabled="group.peak_rate_enabled"
            :peak-start="group.peak_start"
            :peak-end="group.peak_end"
            :peak-rate-multiplier="group.peak_rate_multiplier"
            always-show-rate
          />
          <span
            v-if="savingsPercent > 0"
            class="plaza-chip-save inline-flex items-center rounded-md px-2 py-0.5 text-xs font-medium tabular-nums"
          >
            {{ t('modelPlaza.summary.savePercent', { percent: savingsPercent }) }}
          </span>
          <span
            v-if="group.is_exclusive"
            class="plaza-chip-accent inline-flex items-center gap-1 rounded-md px-2 py-0.5 text-xs font-medium"
          >
            <Icon name="shield" size="xs" class="h-3 w-3" />
            {{ t('modelPlaza.badges.exclusive') }}
          </span>
          <span
            v-if="group.subscription_type === 'subscription'"
            class="plaza-chip-accent inline-flex items-center rounded-md px-2 py-0.5 text-xs font-medium"
          >
            {{ t('modelPlaza.badges.subscription') }}
          </span>
          <span
            class="plaza-chip-neutral inline-flex items-center rounded-md px-2 py-0.5 text-xs font-medium tabular-nums"
          >
            {{ t('modelPlaza.summary.modelCount', { count: group.models.length }) }}
          </span>
        </div>

        <div class="flex shrink-0 items-center gap-2">
          <RouterLink
            v-if="canCreateKey"
            to="/keys"
            class="btn btn-secondary btn-xs inline-flex items-center gap-1"
          >
            <Icon name="key" size="xs" class="h-3.5 w-3.5" aria-hidden="true" />
            <span>{{ t('modelPlaza.actions.createKey') }}</span>
          </RouterLink>
          <button
            type="button"
            class="plaza-group-toggle inline-flex h-7 w-7 items-center justify-center rounded-lg border border-gray-200 bg-white text-gray-500 transition-colors hover:bg-gray-50 hover:text-gray-900 dark:border-dark-700 dark:bg-dark-800 dark:text-dark-300 dark:hover:bg-dark-700 dark:hover:text-white"
            :title="collapsed ? t('modelPlaza.actions.expandGroup') : t('modelPlaza.actions.collapseGroup')"
            :aria-label="collapsed ? t('modelPlaza.actions.expandGroup') : t('modelPlaza.actions.collapseGroup')"
            :aria-expanded="!collapsed"
            @click="collapsed = !collapsed"
          >
            <Icon
              name="chevronDown"
              size="sm"
              class="transition-transform duration-150"
              :class="{ '-rotate-90': collapsed }"
              aria-hidden="true"
            />
          </button>
        </div>
      </div>

      <p v-if="group.description" class="mt-2 text-sm text-gray-500 dark:text-dark-400">
        {{ group.description }}
      </p>
      <p
        v-if="peakNote"
        class="mt-1.5 inline-flex items-center gap-1 text-xs text-amber-600 dark:text-amber-400"
      >
        <Icon name="clock" size="xs" class="h-3 w-3" />
        {{ peakNote }}
      </p>
      <p
        v-if="longContextNote"
        class="mt-1.5 flex items-center gap-1 text-xs text-gray-500 dark:text-dark-400"
      >
        <Icon name="infoCircle" size="xs" class="h-3 w-3" />
        {{ longContextNote }}
      </p>
    </header>

    <!-- 模型内容区:卡片网格或完整价目表 -->
    <div v-show="!collapsed">
      <template v-if="group.models.length > 0">
        <PlazaModelCardGrid
          v-if="viewMode === 'cards'"
          :models="group.models"
          :rate-multiplier="group.rate_multiplier"
          :user-rate-multiplier="group.user_rate_multiplier ?? null"
          :image-rate-independent="group.image_rate_independent"
          :image-rate-multiplier="group.image_rate_multiplier"
          :video-rate-independent="group.video_rate_independent"
          :video-rate-multiplier="group.video_rate_multiplier"
          @inspect="$emit('inspect', $event)"
        />
        <PlazaModelPricingTable
          v-else
          :models="group.models"
          :platform="group.platform"
          :rate-multiplier="group.rate_multiplier"
          :user-rate-multiplier="group.user_rate_multiplier ?? null"
          :image-rate-independent="group.image_rate_independent"
          :image-rate-multiplier="group.image_rate_multiplier"
          :video-rate-independent="group.video_rate_independent"
          :video-rate-multiplier="group.video_rate_multiplier"
          :peak-window="peakWindow"
          :peak-rate-multiplier="group.peak_rate_multiplier"
          @inspect="$emit('inspect', $event)"
        />
      </template>
      <p v-else class="px-5 py-6 text-center text-sm text-gray-400 dark:text-dark-500">
        {{ t('modelPlaza.detail.noModels') }}
      </p>
    </div>
  </section>
</template>

<script setup lang="ts">
import { computed, ref } from 'vue'
import { useI18n } from 'vue-i18n'
import { RouterLink } from 'vue-router'
import Icon from '@/components/icons/Icon.vue'
import GroupBadge from '@/components/common/GroupBadge.vue'
import PlazaModelCardGrid from './PlazaModelCardGrid.vue'
import PlazaModelPricingTable from './PlazaModelPricingTable.vue'
import type { ModelPlazaGroup, PlazaModel } from '@/api/modelPlaza'
import type { GroupPlatform, SubscriptionType } from '@/types'
import { hasPeakRate, formatPeakRateWindow, serverTimezoneLabel } from '@/utils/peak-rate'
import { useAppStore } from '@/stores/app'

const props = withDefaults(
  defineProps<{
    group: ModelPlazaGroup
    viewMode?: 'cards' | 'table'
    canCreateKey?: boolean
  }>(),
  {
    viewMode: 'table',
    canCreateKey: false
  }
)

defineEmits<{
  inspect: [model: PlazaModel]
}>()

const { t } = useI18n()
const appStore = useAppStore()
const collapsed = ref(false)

const effectiveRate = computed(() => props.group.user_rate_multiplier ?? props.group.rate_multiplier)

const savingsPercent = computed(() => {
  if (effectiveRate.value <= 0 || effectiveRate.value >= 1) return 0
  return Math.round((1 - effectiveRate.value) * 100)
})

/** 高峰窗口描述(含倍率与服务器时区标注);分组未启用高峰为空串。 */
const peakWindow = computed(() => {
  if (!hasPeakRate(props.group)) return ''
  return formatPeakRateWindow(
    props.group,
    serverTimezoneLabel(appStore.cachedPublicSettings?.server_utc_offset)
  )
})

const peakNote = computed(() => {
  if (!peakWindow.value) return ''
  return t('modelPlaza.detail.peakNote', {
    window: peakWindow.value,
    multiplier: props.group.peak_rate_multiplier
  })
})

/**
 * 分组关闭了长上下文阶梯、但组内有模型官方带阶梯时提示:实付列只展示基础档,
 * 官方阶梯仅供参考。字段缺失(旧后端)不提示。
 */
const longContextNote = computed(() => {
  if (props.group.long_context_pricing_enabled !== false) return ''
  const hasOfficialLadder = props.group.models.some(
    (m) => (m.official_pricing?.intervals?.length ?? 0) > 1
  )
  return hasOfficialLadder ? t('modelPlaza.detail.longContextDisabledNote') : ''
})
</script>
