<template>
  <div class="model-plaza-content space-y-5">
    <!-- 页头(独立形态下展示标题;后台形态 AppHeader 已有页面标题) -->
    <div v-if="!embedded" class="flex flex-wrap items-end justify-between gap-3">
      <div>
        <h1 class="text-2xl font-bold tracking-tight text-gray-900 dark:text-white sm:text-3xl">
          {{ t('modelPlaza.title') }}
        </h1>
        <p class="mt-1.5 text-sm text-gray-500 dark:text-dark-400">
          {{ t('modelPlaza.description') }}
        </p>
      </div>
    </div>

    <!-- 全局价格说明(管理员配置,Markdown,支持折叠) -->
    <div
      v-if="descriptionHtml"
      class="plaza-description-card rounded-2xl border border-dashed border-gray-200 bg-white dark:border-dark-700 dark:bg-dark-800/50"
    >
      <div class="flex items-center justify-between gap-3 px-5 py-3">
        <div class="flex items-center gap-2 text-xs font-medium text-gray-600 dark:text-dark-300">
          <Icon name="infoCircle" size="sm" class="text-primary-500 dark:text-primary-400" aria-hidden="true" />
          <span>{{ t('modelPlaza.noticeTitle') }}</span>
        </div>
        <button
          type="button"
          class="btn btn-ghost btn-xs text-xs"
          @click="noticeCollapsed = !noticeCollapsed"
        >
          {{ noticeCollapsed ? t('modelPlaza.actions.expandNotice') : t('modelPlaza.actions.collapseNotice') }}
        </button>
      </div>
      <div
        v-show="!noticeCollapsed"
        class="plaza-description border-t border-dashed border-gray-200 px-5 py-4 text-sm dark:border-dark-700/80"
        v-html="descriptionHtml"
      ></div>
    </div>

    <!-- 加载/错误/主内容 -->
    <div v-if="loading" class="flex min-h-[240px] items-center justify-center">
      <div class="h-8 w-8 animate-spin rounded-full border-2 border-primary-600/25 border-t-primary-600 dark:border-primary-400/25 dark:border-t-primary-400"></div>
    </div>
    <div
      v-else-if="error"
      class="rounded-2xl border border-red-200 bg-red-50 px-5 py-8 text-center text-sm text-red-600 dark:border-red-500/30 dark:bg-red-500/10 dark:text-red-300"
    >
      {{ t('modelPlaza.loadFailed') }}
    </div>
    <template v-else>
      <!-- 顶部概览条:分组/模型计数 + 最低倍率 + 未登录提示 -->
      <div class="plaza-summary-bar flex flex-wrap items-center justify-between gap-2 text-xs">
        <div class="flex flex-wrap items-center gap-2">
          <span class="plaza-chip-neutral inline-flex items-center rounded-lg px-2.5 py-1 font-medium tabular-nums">
            {{ t('modelPlaza.summary.groups', { count: visibleGroupCount }) }}
          </span>
          <span class="plaza-chip-neutral inline-flex items-center rounded-lg px-2.5 py-1 font-medium tabular-nums">
            {{ t('modelPlaza.summary.models', { count: visibleModelCount }) }}
          </span>
          <span
            v-if="lowestVisibleRate !== null"
            class="plaza-chip-save inline-flex items-center rounded-lg px-2.5 py-1 font-mono font-medium tabular-nums"
          >
            {{ t('modelPlaza.summary.lowestRate', { rate: lowestVisibleRate }) }}
          </span>
        </div>

        <p
          v-if="!isAuthenticated"
          class="flex items-center gap-1.5 text-xs text-gray-500 dark:text-dark-400"
        >
          <Icon name="infoCircle" size="xs" class="h-3.5 w-3.5 shrink-0" />
          <span>{{ t('modelPlaza.anonymousHint') }}</span>
        </p>
      </div>

      <!-- 筛选与视图切换栏 -->
      <PlazaFilterBar
        :platforms="platforms"
        :groups="groupOptions"
        :rates="rates"
        :platform="selectedPlatform"
        :group-id="selectedGroupId"
        :rate="selectedRate"
        :search="searchQuery"
        :view-mode="viewMode"
        :has-active-filters="hasActiveFilters"
        @update:platform="selectedPlatform = $event"
        @update:group-id="selectedGroupId = $event"
        @update:rate="selectedRate = $event"
        @update:search="searchQuery = $event"
        @update:view-mode="setViewMode($event)"
        @reset="resetFilters"
      />

      <!-- 分组分节的模型清单(默认按生效倍率升序) -->
      <div v-if="filteredGroups.length > 0" class="space-y-5">
        <PlazaGroupSection
          v-for="g in filteredGroups"
          :key="g.id"
          :group="g"
          :view-mode="viewMode"
          :can-create-key="isAuthenticated"
          @inspect="(model) => openModelDetail(model, g)"
        />
      </div>
      <div
        v-else
        class="rounded-2xl border border-dashed border-gray-300 px-5 py-12 text-center text-sm text-gray-500 dark:border-dark-600 dark:text-dark-400"
      >
        <p>{{ searchActive ? t('modelPlaza.noSearchResult') : t('modelPlaza.empty') }}</p>
        <button
          v-if="hasActiveFilters"
          type="button"
          class="btn btn-secondary btn-sm mt-3"
          @click="resetFilters"
        >
          {{ t('modelPlaza.filters.reset') }}
        </button>
      </div>

      <!-- 模型接入示例与计费详情弹窗 -->
      <PlazaModelDetailModal
        :model="inspectedTarget?.model ?? null"
        :group="inspectedTarget?.group ?? null"
        @close="inspectedTarget = null"
      />
    </template>
  </div>
</template>

<script setup lang="ts">
import { computed, ref, watch } from 'vue'
import { useI18n } from 'vue-i18n'
import { marked } from 'marked'
import DOMPurify from 'dompurify'
import Icon from '@/components/icons/Icon.vue'
import PlazaFilterBar from './PlazaFilterBar.vue'
import PlazaGroupSection from './PlazaGroupSection.vue'
import PlazaModelDetailModal from './PlazaModelDetailModal.vue'
import type { ModelPlazaGroup, ModelPlazaResponse, PlazaModel } from '@/api/modelPlaza'
import { useAuthStore } from '@/stores/auth'

const VIEW_STORAGE_KEY = 'sub2api-plaza-view'

const props = defineProps<{
  response: ModelPlazaResponse | null
  loading: boolean
  error?: boolean
  /** 后台内嵌形态(AppLayout 内):隐藏页头。 */
  embedded?: boolean
}>()

const { t } = useI18n()
const authStore = useAuthStore()
const isAuthenticated = computed(() => authStore.isAuthenticated)

const selectedPlatform = ref<string>('all')
const selectedGroupId = ref<number | 'all'>('all')
const selectedRate = ref<number | 'all'>('all')
const searchQuery = ref('')
const noticeCollapsed = ref(false)
const inspectedTarget = ref<{ model: PlazaModel; group: ModelPlazaGroup } | null>(null)

function loadInitialViewMode(): 'cards' | 'table' {
  try {
    const saved = localStorage.getItem(VIEW_STORAGE_KEY)
    if (saved === 'table' || saved === 'cards') return saved
  } catch {
    // Fallback cleanly when storage is unavailable
  }
  return 'cards'
}

const viewMode = ref<'cards' | 'table'>(loadInitialViewMode())

function setViewMode(mode: 'cards' | 'table') {
  viewMode.value = mode
  try {
    localStorage.setItem(VIEW_STORAGE_KEY, mode)
  } catch {
    // Ignore storage quota / privacy mode errors
  }
}

const searchActive = computed(() => searchQuery.value.trim() !== '')
const hasActiveFilters = computed(
  () =>
    selectedPlatform.value !== 'all' ||
    selectedGroupId.value !== 'all' ||
    selectedRate.value !== 'all' ||
    searchActive.value
)

function resetFilters() {
  selectedPlatform.value = 'all'
  selectedGroupId.value = 'all'
  selectedRate.value = 'all'
  searchQuery.value = ''
}

function openModelDetail(model: PlazaModel, group: ModelPlazaGroup) {
  inspectedTarget.value = { model, group }
}

const descriptionHtml = computed(() => {
  const md = props.response?.description?.trim()
  if (!md) return ''
  return DOMPurify.sanitize(marked.parse(md) as string)
})

/** 生效倍率 = 用户专属倍率 ?? 分组默认倍率。 */
function effectiveRate(g: ModelPlazaGroup): number {
  return g.user_rate_multiplier ?? g.rate_multiplier
}

const platforms = computed(() =>
  [...new Set((props.response?.groups ?? []).map((g) => g.platform).filter(Boolean))].sort()
)

const groupOptions = computed(() =>
  (props.response?.groups ?? []).map((g) => ({
    id: g.id,
    name: g.name,
    platform: g.platform,
    rate: effectiveRate(g)
  }))
)

/** 全量生效倍率;当前组合下不可用的项由 FilterBar 置灰而非隐藏。 */
const rates = computed(() =>
  [...new Set((props.response?.groups ?? []).map(effectiveRate))].sort((a, b) => a - b)
)

/** 数据刷新后选中的倍率可能不复存在,重置为全部。 */
watch(rates, (list) => {
  if (selectedRate.value !== 'all' && !list.includes(selectedRate.value)) {
    selectedRate.value = 'all'
  }
})

const filteredGroups = computed(() => {
  let groups = props.response?.groups ?? []
  if (selectedPlatform.value !== 'all') {
    groups = groups.filter((g) => g.platform === selectedPlatform.value)
  }
  if (selectedGroupId.value !== 'all') {
    groups = groups.filter((g) => g.id === selectedGroupId.value)
  }
  if (selectedRate.value !== 'all') {
    groups = groups.filter((g) => effectiveRate(g) === selectedRate.value)
  }
  // 支持按模型名或分组名搜索:命中分组名时展示该组全部模型,否则只保留命中的模型。
  const q = searchQuery.value.trim().toLowerCase()
  if (q) {
    groups = groups
      .map((g) => {
        if (g.name.toLowerCase().includes(q)) return g
        return { ...g, models: g.models.filter((m) => m.name.toLowerCase().includes(q)) }
      })
      .filter((g) => g.models.length > 0)
  }
  // 专属倍率会改变生效值,不能只依赖后端按默认倍率的排序。
  return [...groups].sort(
    (a, b) => effectiveRate(a) - effectiveRate(b) || a.name.localeCompare(b.name)
  )
})

const visibleGroupCount = computed(() => filteredGroups.value.length)
const visibleModelCount = computed(() =>
  filteredGroups.value.reduce((total, g) => total + g.models.length, 0)
)
const lowestVisibleRate = computed<number | null>(() => {
  if (filteredGroups.value.length === 0) return null
  return Math.min(...filteredGroups.value.map(effectiveRate))
})
</script>

<style scoped>
.plaza-description {
  line-height: 1.7;
  overflow-wrap: anywhere;
}

.plaza-description :deep(h1),
.plaza-description :deep(h2),
.plaza-description :deep(h3) {
  @apply mb-2 mt-3 font-semibold text-gray-900 first:mt-0 dark:text-white;
}

.plaza-description :deep(p) {
  @apply mb-2 text-gray-700 last:mb-0 dark:text-dark-200;
}

.plaza-description :deep(a) {
  @apply text-primary-600 underline underline-offset-4 hover:text-primary-700 dark:text-primary-300;
}

.plaza-description :deep(ul) {
  @apply mb-2 list-disc pl-5;
}

.plaza-description :deep(ol) {
  @apply mb-2 list-decimal pl-5;
}

.plaza-description :deep(li) {
  @apply mb-0.5 text-gray-700 dark:text-dark-200;
}

.plaza-description :deep(code) {
  @apply whitespace-nowrap rounded bg-gray-100 px-1.5 py-0.5 font-mono text-xs dark:bg-dark-800;
}

.plaza-description :deep(blockquote) {
  @apply my-2 border-l-4 border-gray-300 pl-3 text-gray-600 dark:border-dark-600 dark:text-dark-300;
}
</style>
