<template>
  <div v-if="status" class="card overflow-hidden">
    <!-- Top Accent Header -->
    <div class="relative bg-gradient-to-r from-indigo-600 via-primary-600 to-violet-600 px-5 py-4 text-white">
      <div class="flex items-start justify-between gap-3">
        <div>
          <div class="flex items-center gap-2">
            <span class="text-base font-bold">{{ t('engagement.checkin.title') }}</span>
            <span
              v-if="status.current_streak > 0"
              class="rounded-full bg-white/20 px-2 py-0.5 text-[11px] font-semibold backdrop-blur-sm"
            >
              {{ t('engagement.checkin.streakBadge', { days: status.current_streak }) }}
            </span>
          </div>
          <p class="mt-1 text-xs text-white/85">
            {{
              t('engagement.checkin.subtitle', {
                min: status.policy.min_reward.toFixed(2),
                max: status.policy.max_reward.toFixed(2),
                bonus: status.policy.streak7_bonus.toFixed(2),
              })
            }}
          </p>
        </div>
        <div class="shrink-0 rounded-xl bg-white/15 px-2.5 py-1.5 text-right backdrop-blur-sm">
          <div class="text-[10px] text-white/80">{{ status.today_date }}</div>
          <div class="font-mono text-sm font-bold">
            <template v-if="status.checked_in_today && status.today_record">
              +${{ status.today_record.total_amount.toFixed(2) }}
            </template>
            <template v-else>
              ? ? ?
            </template>
          </div>
        </div>
      </div>
    </div>

    <div class="space-y-4 p-5">
      <!-- 7-Day Streak Progress -->
      <div class="grid grid-cols-7 gap-1.5">
        <div
          v-for="day in 7"
          :key="day"
          class="flex flex-col items-center rounded-lg border px-1 py-2 text-center transition-all"
          :class="dayBoxClass(day)"
        >
          <span class="text-[10px] font-medium opacity-80">
            {{ t('engagement.checkin.dayLabel', { day }) }}
          </span>
          <span class="mt-1 text-xs font-bold">
            <template v-if="isDayCompleted(day)">✓</template>
            <template v-else-if="day === 7">+${{ status.policy.streak7_bonus.toFixed(1) }}</template>
            <template v-else>?</template>
          </span>
        </div>
      </div>

      <!-- Feedback / Reward Reveal Banner -->
      <div
        v-if="feedback"
        class="rounded-xl px-3.5 py-2.5 text-xs font-medium"
        :class="feedback.type === 'ok'
          ? 'border border-emerald-200 bg-emerald-50 text-emerald-700 dark:border-emerald-900/50 dark:bg-emerald-950/30 dark:text-emerald-300'
          : 'border border-rose-200 bg-rose-50 text-rose-700 dark:border-rose-900/50 dark:bg-rose-950/30 dark:text-rose-300'"
      >
        {{ feedback.text }}
      </div>

      <!-- Primary Action Button -->
      <div class="flex flex-wrap items-center justify-between gap-2">
        <div class="text-xs text-gray-500 dark:text-gray-400">
          <template v-if="!status.policy.enabled">
            {{ t('engagement.checkin.disabledHint') }}
          </template>
          <template v-else-if="status.checked_in_today && status.today_record?.bonus_amount">
            {{ t('engagement.checkin.bonusUnlocked', { bonus: status.today_record.bonus_amount.toFixed(2) }) }}
          </template>
          <template v-else>
            {{
              t('engagement.checkin.nextBonusHint', {
                days: status.next_bonus_in_days,
                bonus: status.policy.streak7_bonus.toFixed(2),
              })
            }}
          </template>
        </div>

        <button
          type="button"
          class="rounded-xl px-4 py-2 text-xs font-semibold shadow-sm transition-all disabled:cursor-not-allowed disabled:opacity-60"
          :class="status.checked_in_today || !status.policy.enabled
            ? 'bg-gray-100 text-gray-500 dark:bg-dark-800 dark:text-gray-400'
            : 'bg-gradient-to-r from-primary-600 to-indigo-600 text-white hover:from-primary-700 hover:to-indigo-700 hover:shadow'"
          :disabled="claiming || status.checked_in_today || !status.policy.enabled"
          @click="handleClaim"
        >
          <template v-if="claiming">{{ t('engagement.checkin.claiming') }}</template>
          <template v-else-if="status.checked_in_today">
            {{ t('engagement.checkin.claimedToday') }} (+${{ (status.today_record?.total_amount ?? 0).toFixed(2) }})
          </template>
          <template v-else>{{ t('engagement.checkin.claimButton') }}</template>
        </button>
      </div>

      <!-- Total Stats Footer -->
      <div class="flex items-center justify-between border-t border-gray-100 pt-3 text-[11px] text-gray-500 dark:border-dark-700 dark:text-gray-400">
        <span>
          {{
            t('engagement.checkin.totalStats', {
              count: status.total_checkins,
              earned: status.total_earned.toFixed(2),
            })
          }}
        </span>
        <div v-if="status.recent_records.length > 0" class="flex items-center gap-1">
          <span
            v-for="r in status.recent_records.slice(0, 3)"
            :key="r.date"
            class="rounded bg-gray-100 px-1.5 py-0.5 font-mono text-[10px] text-gray-600 dark:bg-dark-800 dark:text-gray-300"
          >
            {{ r.date.slice(5) }} +${{ r.total_amount.toFixed(2) }}
          </span>
        </div>
      </div>
    </div>
  </div>
</template>

<script setup lang="ts">
import { computed, onMounted, ref } from 'vue'
import { useI18n } from 'vue-i18n'
import {
  claimDailyCheckin,
  getDailyCheckinStatus,
  type DailyCheckinStatus,
} from '@/api/user'
import { useAuthStore } from '@/stores/auth'
import { extractApiErrorMessage } from '@/utils/apiError'

const emit = defineEmits<{
  claimed: [amount: number]
}>()

const { t } = useI18n()
const authStore = useAuthStore()

const status = ref<DailyCheckinStatus | null>(null)
const claiming = ref(false)
const feedback = ref<{ type: 'ok' | 'err'; text: string } | null>(null)

const cycleProgress = computed(() => {
  if (!status.value) return 0
  const s = status.value.current_streak
  if (s <= 0) return 0
  const mod = s % 7
  return mod === 0 ? 7 : mod
})

function isDayCompleted(day: number): boolean {
  return day <= cycleProgress.value
}

function dayBoxClass(day: number): string {
  if (isDayCompleted(day)) {
    return 'border-emerald-200 bg-emerald-50 text-emerald-700 dark:border-emerald-800 dark:bg-emerald-950/40 dark:text-emerald-300'
  }
  if (day === 7) {
    return 'border-amber-200 bg-amber-50/70 text-amber-700 dark:border-amber-800/70 dark:bg-amber-950/30 dark:text-amber-300'
  }
  return 'border-gray-200 bg-gray-50 text-gray-500 dark:border-dark-700 dark:bg-dark-800/60 dark:text-gray-400'
}

async function loadStatus() {
  try {
    status.value = await getDailyCheckinStatus()
  } catch {
    status.value = null
  }
}

async function handleClaim() {
  if (claiming.value) return
  claiming.value = true
  feedback.value = null
  try {
    const res = await claimDailyCheckin()
    status.value = res.status
    if (res.record.bonus_amount > 0) {
      feedback.value = {
        type: 'ok',
        text: t('engagement.checkin.claimSuccessWithBonus', {
          reward: res.record.reward_amount.toFixed(2),
          bonus: res.record.bonus_amount.toFixed(2),
          total: res.record.total_amount.toFixed(2),
        }),
      }
    } else {
      feedback.value = {
        type: 'ok',
        text: t('engagement.checkin.claimSuccess', {
          reward: res.record.total_amount.toFixed(2),
        }),
      }
    }
    await authStore.refreshUser().catch(() => {})
    emit('claimed', res.record.total_amount)
  } catch (err) {
    feedback.value = {
      type: 'err',
      text: extractApiErrorMessage(err, t('engagement.checkin.claimFailed')),
    }
  } finally {
    claiming.value = false
  }
}

onMounted(() => {
  void loadStatus()
})
</script>
