<template>
  <div class="space-y-5 p-5">
    <div>
      <h3 class="text-sm font-semibold text-gray-900 dark:text-white">
        {{ t('trafficOverview.diagnose.title') }}
      </h3>
      <p class="mt-0.5 text-xs text-gray-500 dark:text-gray-400">
        {{ t('trafficOverview.diagnose.subtitle') }}
      </p>
    </div>

    <!-- Form -->
    <div class="grid grid-cols-1 gap-3 rounded-xl border border-gray-200 bg-gray-50/70 p-4 dark:border-dark-700 dark:bg-dark-800/40 md:grid-cols-4">
      <div>
        <label class="mb-1 block text-xs font-medium text-gray-600 dark:text-gray-300">
          {{ t('trafficOverview.diagnose.userLabel') }}
        </label>
        <Select
          v-model="form.userId"
          :options="userOptions"
          searchable="auto"
          @change="onUserChange"
        />
      </div>

      <div>
        <label class="mb-1 block text-xs font-medium text-gray-600 dark:text-gray-300">
          {{ t('trafficOverview.diagnose.groupLabel') }}
        </label>
        <Select
          v-model="form.groupId"
          :options="groupOptions"
          searchable="auto"
        />
      </div>

      <div>
        <label class="mb-1 block text-xs font-medium text-gray-600 dark:text-gray-300">
          {{ t('trafficOverview.diagnose.modelLabel') }}
        </label>
        <Select
          v-model="form.model"
          :options="modelOptions"
          :placeholder="t('trafficOverview.diagnose.modelPlaceholder')"
          searchable
          creatable
          clearable
        />
      </div>

      <div class="flex items-end">
        <button
          type="button"
          class="btn btn-primary w-full"
          :disabled="loading"
          @click="runDiagnose"
        >
          {{ loading ? t('common.loading') : t('trafficOverview.diagnose.runButton') }}
        </button>
      </div>
    </div>

    <!-- Quick Model Chips -->
    <div v-if="models.length > 0" class="flex flex-wrap items-center gap-1.5 text-xs">
      <span class="text-gray-500 dark:text-gray-400">快捷模型：</span>
      <button
        v-for="m in models.slice(0, 8)"
        :key="m"
        type="button"
        class="rounded-full border px-2.5 py-0.5 transition-colors"
        :class="form.model === m
          ? 'border-primary-500 bg-primary-50 text-primary-700 dark:bg-primary-900/30 dark:text-primary-300'
          : 'border-gray-200 bg-white text-gray-600 hover:border-gray-300 dark:border-dark-600 dark:bg-dark-800 dark:text-gray-300'"
        @click="form.model = m; runDiagnose()"
      >
        {{ m }}
      </button>
    </div>

    <!-- Result -->
    <div v-if="result" class="space-y-4">
      <!-- Summary Strip -->
      <div class="grid grid-cols-1 gap-3 md:grid-cols-3">
        <div class="rounded-xl border border-gray-200 bg-white p-3.5 dark:border-dark-700 dark:bg-dark-800/60">
          <div class="text-xs text-gray-500 dark:text-gray-400">{{ t('trafficOverview.diagnose.effectiveGroup') }}</div>
          <div class="mt-1 text-sm font-semibold text-gray-900 dark:text-white">
            <template v-if="result.group">
              {{ result.group.name }}
              <span class="ml-1.5 rounded bg-indigo-100 px-1.5 py-0.5 text-xs font-medium text-indigo-700 dark:bg-indigo-900/40 dark:text-indigo-300">
                {{ result.group.rate_multiplier }}x · {{ result.group.platform }}
              </span>
            </template>
            <template v-else>{{ t('common.all') }}</template>
          </div>
          <div class="mt-1 text-xs text-gray-500 dark:text-gray-400">{{ result.summary_message }}</div>
        </div>

        <div class="rounded-xl border border-emerald-200 bg-emerald-50/50 p-3.5 dark:border-emerald-900/40 dark:bg-emerald-950/20">
          <div class="text-xs text-emerald-700 dark:text-emerald-300">{{ t('trafficOverview.diagnose.eligibleCount') }}</div>
          <div class="mt-1 text-2xl font-bold text-emerald-700 dark:text-emerald-300">{{ result.eligible_count }}</div>
        </div>

        <div class="rounded-xl border border-amber-200 bg-amber-50/50 p-3.5 dark:border-amber-900/40 dark:bg-amber-950/20">
          <div class="text-xs text-amber-700 dark:text-amber-300">{{ t('trafficOverview.diagnose.skippedCount') }}</div>
          <div class="mt-1 text-2xl font-bold text-amber-700 dark:text-amber-300">{{ result.skipped_count }}</div>
        </div>
      </div>

      <!-- Candidates + Recent Hits Side by Side -->
      <div class="grid grid-cols-1 gap-4 xl:grid-cols-3">
        <!-- Candidates Table -->
        <div class="overflow-hidden rounded-xl border border-gray-200 dark:border-dark-700 xl:col-span-2">
          <div class="border-b border-gray-200 bg-gray-50 px-4 py-2.5 text-xs font-semibold text-gray-700 dark:border-dark-700 dark:bg-dark-800 dark:text-gray-200">
            {{ t('trafficOverview.diagnose.candidateList') }}
          </div>
          <div class="overflow-x-auto">
            <table class="min-w-full divide-y divide-gray-200 text-xs dark:divide-dark-700">
              <thead class="bg-gray-50/50 text-left text-gray-500 dark:bg-dark-800/40 dark:text-gray-400">
                <tr>
                  <th class="px-3 py-2">{{ t('trafficOverview.diagnose.priority') }}</th>
                  <th class="px-3 py-2">{{ t('trafficOverview.accountTable.account') }}</th>
                  <th class="px-3 py-2">{{ t('trafficOverview.accountTable.health') }}</th>
                  <th class="px-3 py-2">{{ t('trafficOverview.diagnose.recent24h') }}</th>
                  <th class="px-3 py-2">{{ t('trafficOverview.diagnose.avgTtft') }}</th>
                  <th class="px-3 py-2">{{ t('trafficOverview.diagnose.skipReasons') }}</th>
                </tr>
              </thead>
              <tbody class="divide-y divide-gray-100 dark:divide-dark-800">
                <tr
                  v-for="cand in result.candidates"
                  :key="cand.account_id"
                  class="cursor-pointer transition-colors hover:bg-gray-50 dark:hover:bg-dark-800/60"
                  @click="emit('inspectAccount', cand.account_id)"
                >
                  <td class="whitespace-nowrap px-3 py-2.5 font-mono font-semibold text-gray-700 dark:text-gray-300">
                    P{{ cand.effective_priority }}
                  </td>
                  <td class="px-3 py-2.5">
                    <div class="font-medium text-gray-900 dark:text-white">{{ cand.name }}</div>
                    <div class="text-[11px] text-gray-500 dark:text-gray-400">
                      {{ cand.platform }} · {{ cand.type }} · {{ cand.rate_multiplier }}x · 并发 {{ cand.concurrency }}
                    </div>
                  </td>
                  <td class="whitespace-nowrap px-3 py-2.5">
                    <span
                      class="inline-flex rounded-full px-2 py-0.5 text-[11px] font-medium"
                      :class="cand.eligible
                        ? 'bg-emerald-100 text-emerald-700 dark:bg-emerald-900/40 dark:text-emerald-300'
                        : 'bg-rose-100 text-rose-700 dark:bg-rose-900/40 dark:text-rose-300'"
                    >
                      {{ cand.eligible ? t('trafficOverview.diagnose.eligible') : t('trafficOverview.diagnose.skipped') }}
                    </span>
                  </td>
                  <td class="whitespace-nowrap px-3 py-2.5 font-mono text-gray-700 dark:text-gray-300">
                    {{ cand.recent_24h_requests.toLocaleString() }}
                    <span v-if="cand.recent_24h_errors > 0" class="text-rose-500">/ {{ cand.recent_24h_errors }} err</span>
                  </td>
                  <td class="whitespace-nowrap px-3 py-2.5 font-mono text-gray-700 dark:text-gray-300">
                    {{ cand.recent_24h_avg_ttft_ms > 0 ? `${Math.round(cand.recent_24h_avg_ttft_ms)}ms` : '-' }}
                  </td>
                  <td class="px-3 py-2.5">
                    <span v-if="cand.eligible" class="text-emerald-600 dark:text-emerald-400">
                      {{ t('trafficOverview.diagnose.readyToServe') }}
                    </span>
                    <div v-else class="space-y-0.5 text-rose-600 dark:text-rose-400">
                      <div v-for="(reason, idx) in cand.skip_reasons" :key="idx">• {{ reason }}</div>
                    </div>
                  </td>
                </tr>
              </tbody>
            </table>
          </div>
        </div>

        <!-- 24h Actual Hits -->
        <div class="overflow-hidden rounded-xl border border-gray-200 dark:border-dark-700">
          <div class="border-b border-gray-200 bg-gray-50 px-4 py-2.5 text-xs font-semibold text-gray-700 dark:border-dark-700 dark:bg-dark-800 dark:text-gray-200">
            {{ t('trafficOverview.diagnose.recentHitsTitle') }}
          </div>
          <div class="p-4">
            <div v-if="result.recent_hits.length === 0" class="py-8 text-center text-xs text-gray-500 dark:text-gray-400">
              {{ t('trafficOverview.diagnose.recentHitsEmpty') }}
            </div>
            <div v-else class="space-y-3">
              <div
                v-for="hit in result.recent_hits"
                :key="hit.account_id"
                class="cursor-pointer rounded-lg p-2 transition-colors hover:bg-gray-50 dark:hover:bg-dark-800/60"
                @click="emit('inspectAccount', hit.account_id)"
              >
                <div class="flex items-center justify-between text-xs">
                  <span class="font-medium text-gray-900 dark:text-white">{{ hit.account_name }}</span>
                  <span class="font-mono font-semibold text-primary-600 dark:text-primary-400">
                    {{ hit.share_pct }}% ({{ hit.requests }})
                  </span>
                </div>
                <div class="mt-1.5 h-2 w-full overflow-hidden rounded-full bg-gray-100 dark:bg-dark-700">
                  <div
                    class="h-full rounded-full bg-primary-500 transition-all"
                    :style="{ width: `${Math.max(4, hit.share_pct)}%` }"
                  />
                </div>
                <div class="mt-1 flex items-center justify-between text-[11px] text-gray-500 dark:text-gray-400">
                  <span>实收 ${{ hit.actual_cost.toFixed(2) }}</span>
                  <span>平均首字 {{ hit.avg_ttft_ms > 0 ? `${Math.round(hit.avg_ttft_ms)}ms` : '-' }}</span>
                </div>
              </div>
            </div>
          </div>
        </div>
      </div>
    </div>
  </div>
</template>

<script setup lang="ts">
import { computed, reactive, ref, watch } from 'vue'
import { useI18n } from 'vue-i18n'
import Select from '@/components/common/Select.vue'
import { diagnoseRoute } from '@/api/admin/dashboard'
import type {
  RouteDiagnoseResponse,
  TrafficGroupOption,
  TrafficUserLedger,
} from '@/types/traffic'

const props = defineProps<{
  users: TrafficUserLedger[]
  groups: TrafficGroupOption[]
  models: string[]
  initialUserId?: number
  initialGroupId?: number
  initialModel?: string
}>()

const emit = defineEmits<{
  inspectAccount: [accountId: number]
}>()

const { t } = useI18n()
const loading = ref(false)
const result = ref<RouteDiagnoseResponse | null>(null)

const form = reactive({
  userId: props.initialUserId || 0,
  groupId: props.initialGroupId || 0,
  model: props.initialModel || '',
})

const userOptions = computed(() => [
  { value: 0, label: t('common.all') },
  ...props.users.map((u) => ({
    value: u.id,
    label: `${u.username || u.email} (#${u.id})`,
  })),
])

const groupOptions = computed(() => [
  { value: 0, label: t('common.all') },
  ...props.groups.map((g) => ({
    value: g.id,
    label: `${g.name} (${g.rate_multiplier}x)`,
  })),
])

const modelOptions = computed(() => [
  { value: '', label: t('trafficOverview.filters.allModels') },
  ...props.models.map((m) => ({ value: m, label: m })),
])

watch(
  () => [props.initialUserId, props.initialGroupId, props.initialModel] as const,
  ([u, g, m]) => {
    if (u) form.userId = u
    if (g) form.groupId = g
    if (m) form.model = m
    if (u || g || m) {
      runDiagnose()
    }
  },
)

function onUserChange() {
  const user = props.users.find((u) => u.id === form.userId)
  if (user && user.api_keys.length > 0 && user.api_keys[0].group_id && form.groupId === 0) {
    form.groupId = user.api_keys[0].group_id
  }
}

async function runDiagnose() {
  loading.value = true
  try {
    result.value = await diagnoseRoute({
      user_id: form.userId || undefined,
      group_id: form.groupId || undefined,
      model: form.model || undefined,
    })
  } finally {
    loading.value = false
  }
}

// Auto-run once on mount so the panel immediately shows live state.
runDiagnose()
</script>
