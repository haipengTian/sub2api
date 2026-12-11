<template>
  <div class="plaza-filters rounded-2xl border border-dashed border-gray-200 bg-white p-4 dark:border-dark-700 dark:bg-dark-800/50">
    <!-- 顶部主操作栏:搜索 + 重置筛选 + 视图切换 -->
    <div class="plaza-toolbar flex flex-wrap items-center justify-between gap-3">
      <div class="relative min-w-[220px] flex-1 sm:max-w-md">
        <Icon
          name="search"
          size="sm"
          class="pointer-events-none absolute left-3 top-1/2 -translate-y-1/2 text-gray-400 dark:text-dark-500"
        />
        <input
          :value="search"
          type="text"
          :placeholder="t('modelPlaza.filters.searchPlaceholder')"
          class="input plaza-search-input rounded-xl py-2 pl-9 pr-9 text-sm"
          @input="$emit('update:search', ($event.target as HTMLInputElement).value)"
        />
        <button
          v-if="search"
          type="button"
          class="absolute right-2.5 top-1/2 -translate-y-1/2 rounded p-0.5 text-gray-400 transition-colors hover:text-gray-600 dark:text-dark-500 dark:hover:text-gray-300"
          :aria-label="t('common.clear')"
          @click="$emit('update:search', '')"
        >
          <Icon name="x" size="xs" class="h-3.5 w-3.5" />
        </button>
      </div>

      <div class="flex flex-wrap items-center gap-2">
        <button
          v-if="hasActiveFilters"
          type="button"
          class="btn btn-ghost btn-sm text-xs"
          @click="$emit('reset')"
        >
          <Icon name="x" size="xs" class="h-3.5 w-3.5" aria-hidden="true" />
          <span>{{ t('modelPlaza.filters.reset') }}</span>
        </button>

        <div
          class="plaza-view-switcher inline-flex items-center rounded-xl border border-gray-200 bg-gray-100/80 p-0.5 dark:border-dark-700 dark:bg-dark-900/80"
          role="group"
        >
          <button
            type="button"
            class="plaza-view-btn inline-flex items-center gap-1.5 rounded-[10px] px-2.5 py-1.5 text-xs font-medium transition-colors"
            :class="{ 'is-active': viewMode === 'cards' }"
            :aria-pressed="viewMode === 'cards'"
            @click="$emit('update:viewMode', 'cards')"
          >
            <Icon name="grid" size="xs" class="h-3.5 w-3.5" aria-hidden="true" />
            <span>{{ t('modelPlaza.view.cards') }}</span>
          </button>
          <button
            type="button"
            class="plaza-view-btn inline-flex items-center gap-1.5 rounded-[10px] px-2.5 py-1.5 text-xs font-medium transition-colors"
            :class="{ 'is-active': viewMode === 'table' }"
            :aria-pressed="viewMode === 'table'"
            @click="$emit('update:viewMode', 'table')"
          >
            <Icon name="menu" size="xs" class="h-3.5 w-3.5" aria-hidden="true" />
            <span>{{ t('modelPlaza.view.table') }}</span>
          </button>
        </div>
      </div>
    </div>

    <!-- 精简分面筛选:平台 / 分组 / 倍率 -->
    <div
      v-if="platforms.length > 0 || groups.length > 0 || rates.length > 0"
      class="plaza-facets mt-3.5 space-y-2.5 border-t border-dashed border-gray-200 pt-3.5 dark:border-dark-700/80"
    >
      <!-- 一级:平台 -->
      <div v-if="platforms.length > 0" class="flex items-start gap-2.5">
        <span class="w-11 shrink-0 pt-1.5 text-[11px] font-semibold uppercase tracking-wider text-gray-400 dark:text-dark-500">
          {{ t('modelPlaza.filters.platformLabel') }}
        </span>
        <div class="flex flex-wrap items-center gap-1.5">
          <button
            v-for="p in ['all', ...platforms]"
            :key="`platform-${p}`"
            type="button"
            class="plaza-filter-chip inline-flex items-center gap-1.5 rounded-lg px-2.5 py-1 text-xs font-medium transition-colors disabled:cursor-not-allowed disabled:opacity-40"
            :class="{ 'is-active': platform === p }"
            :disabled="p !== 'all' && !platformEnabled(p)"
            @click="$emit('update:platform', p)"
          >
            <PlatformIcon v-if="p !== 'all'" :platform="p as GroupPlatform" size="xs" />
            <span>{{ p === 'all' ? t('modelPlaza.filters.all') : p }}</span>
          </button>
        </div>
      </div>

      <!-- 二级:分组 -->
      <div v-if="groups.length > 0" class="flex items-start gap-2.5">
        <span class="w-11 shrink-0 pt-1.5 text-[11px] font-semibold uppercase tracking-wider text-gray-400 dark:text-dark-500">
          {{ t('modelPlaza.filters.groupLabel') }}
        </span>
        <div class="flex flex-wrap items-center gap-1.5">
          <button
            type="button"
            class="plaza-filter-chip rounded-lg px-2.5 py-1 text-xs font-medium transition-colors"
            :class="{ 'is-active': groupId === 'all' }"
            @click="$emit('update:groupId', 'all')"
          >
            {{ t('modelPlaza.filters.all') }}
          </button>
          <button
            v-for="g in groups"
            :key="`group-${g.id}`"
            type="button"
            class="plaza-filter-chip rounded-lg px-2.5 py-1 text-xs font-medium transition-colors disabled:cursor-not-allowed disabled:opacity-40"
            :class="{ 'is-active': groupId === g.id }"
            :disabled="!groupEnabled(g)"
            @click="$emit('update:groupId', g.id)"
          >
            {{ g.name }}
          </button>
        </div>
      </div>

      <!-- 三级:倍率 -->
      <div v-if="rates.length > 0" class="flex items-start gap-2.5">
        <span class="w-11 shrink-0 pt-1.5 text-[11px] font-semibold uppercase tracking-wider text-gray-400 dark:text-dark-500">
          {{ t('modelPlaza.filters.rateLabel') }}
        </span>
        <div class="flex flex-wrap items-center gap-1.5">
          <button
            type="button"
            class="plaza-filter-chip rounded-lg px-2.5 py-1 text-xs font-medium transition-colors"
            :class="{ 'is-active': rate === 'all' }"
            @click="$emit('update:rate', 'all')"
          >
            {{ t('modelPlaza.filters.all') }}
          </button>
          <button
            v-for="r in rates"
            :key="`rate-${r}`"
            type="button"
            class="plaza-filter-chip rounded-lg px-2.5 py-1 font-mono text-xs font-medium tabular-nums transition-colors disabled:cursor-not-allowed disabled:opacity-40"
            :class="{ 'is-active': rate === r }"
            :disabled="!rateEnabled(r)"
            @click="$emit('update:rate', r)"
          >
            {{ r }}x
          </button>
        </div>
      </div>
    </div>
  </div>
</template>

<script setup lang="ts">
import { useI18n } from 'vue-i18n'
import Icon from '@/components/icons/Icon.vue'
import PlatformIcon from '@/components/common/PlatformIcon.vue'
import type { GroupPlatform } from '@/types'

const props = withDefaults(
  defineProps<{
    /** 数据中出现的平台(去重排序后)。 */
    platforms: string[]
    /** 全量分组(含平台与生效倍率),三个维度的置灰联动由此推导。 */
    groups: Array<{ id: number; name: string; platform: string; rate: number }>
    /** 全量生效倍率去重升序。 */
    rates: number[]
    platform: string
    groupId: number | 'all'
    rate: number | 'all'
    /** 模型名或分组名搜索词(纯前端过滤)。 */
    search: string
    /** 视图模式:卡片网格 / 完整价目表。 */
    viewMode?: 'cards' | 'table'
    /** 是否有任意激活筛选条件,用于展示重置按钮。 */
    hasActiveFilters?: boolean
  }>(),
  {
    viewMode: 'cards',
    hasActiveFilters: false
  }
)

defineEmits<{
  'update:platform': [value: string]
  'update:groupId': [value: number | 'all']
  'update:rate': [value: number | 'all']
  'update:search': [value: string]
  'update:viewMode': [value: 'cards' | 'table']
  reset: []
}>()

const { t } = useI18n()

/**
 * 三个维度互为约束(faceted):某选项可点 ⟺ 在「其他两维」当前选择下仍有分组命中。
 * 「全部」永远可点,作为解除本维约束的出口;可点项组合恒有结果,无需选择修正。
 */
function platformEnabled(p: string): boolean {
  return props.groups.some(
    (g) =>
      g.platform === p &&
      (props.groupId === 'all' || g.id === props.groupId) &&
      (props.rate === 'all' || g.rate === props.rate)
  )
}

function groupEnabled(g: { platform: string; rate: number }): boolean {
  return (
    (props.platform === 'all' || g.platform === props.platform) &&
    (props.rate === 'all' || g.rate === props.rate)
  )
}

function rateEnabled(r: number): boolean {
  return props.groups.some(
    (g) =>
      g.rate === r &&
      (props.platform === 'all' || g.platform === props.platform) &&
      (props.groupId === 'all' || g.id === props.groupId)
  )
}
</script>
