<template>
  <div class="card">
    <div class="border-b border-gray-100 px-6 py-4 dark:border-dark-700">
      <h2 class="text-lg font-medium text-gray-900 dark:text-white">
        {{ t('engagement.webhook.title') }}
      </h2>
      <p class="mt-1 text-sm text-gray-500 dark:text-gray-400">
        {{ t('engagement.webhook.description') }}
      </p>
    </div>

    <div class="space-y-5 px-6 py-5">
      <!-- Enable Toggle -->
      <div class="flex items-center justify-between">
        <label class="input-label mb-0">{{ t('engagement.webhook.enabled') }}</label>
        <label class="relative inline-flex cursor-pointer items-center">
          <input v-model="form.enabled" type="checkbox" class="peer sr-only" />
          <div
            class="peer h-6 w-11 rounded-full bg-gray-200 after:absolute after:left-[2px] after:top-[2px] after:h-5 after:w-5 after:rounded-full after:border after:border-gray-300 after:bg-white after:transition-all after:content-[''] peer-checked:bg-primary-600 peer-checked:after:translate-x-full peer-checked:after:border-white peer-focus:outline-none peer-focus:ring-4 peer-focus:ring-primary-300 dark:bg-gray-700 dark:after:border-gray-600 dark:peer-focus:ring-primary-800"
          />
        </label>
      </div>

      <!-- Feedback -->
      <div
        v-if="feedback"
        class="rounded-xl px-3.5 py-2.5 text-xs font-medium"
        :class="feedback.type === 'ok'
          ? 'border border-emerald-200 bg-emerald-50 text-emerald-700 dark:border-emerald-900/50 dark:bg-emerald-950/30 dark:text-emerald-300'
          : 'border border-rose-200 bg-rose-50 text-rose-700 dark:border-rose-900/50 dark:bg-rose-950/30 dark:text-rose-300'"
      >
        {{ feedback.text }}
      </div>

      <div class="space-y-4">
        <div>
          <label class="input-label">{{ t('engagement.webhook.channelType') }}</label>
          <Select v-model="form.webhook_type" :options="channelOptions" />
        </div>

        <div>
          <label class="input-label">{{ t('engagement.webhook.webhookUrl') }}</label>
          <input
            v-model.trim="form.webhook_url"
            type="url"
            class="input font-mono text-xs"
            :placeholder="currentHint"
          />
          <p class="mt-1 text-xs text-gray-500 dark:text-gray-400">
            {{ currentHint }}
          </p>
        </div>

        <div>
          <label class="input-label">{{ t('engagement.webhook.threshold') }}</label>
          <div class="flex items-center gap-2">
            <span class="text-sm text-gray-500">$</span>
            <input
              v-model.number="form.threshold"
              type="number"
              min="0"
              step="0.5"
              class="input flex-1 font-mono"
            />
          </div>
        </div>

        <p v-if="form.last_notified_at" class="text-xs text-gray-400">
          {{ t('engagement.webhook.lastNotified', { time: formatTime(form.last_notified_at) }) }}
        </p>

        <div class="flex flex-wrap items-center gap-2.5 pt-1">
          <button
            type="button"
            class="btn btn-primary btn-sm"
            :disabled="saving"
            @click="handleSave"
          >
            {{ saving ? t('engagement.webhook.saving') : t('engagement.webhook.saveButton') }}
          </button>
          <button
            type="button"
            class="btn btn-secondary btn-sm"
            :disabled="testing || !form.webhook_url"
            @click="handleTest"
          >
            {{ testing ? t('engagement.webhook.testing') : t('engagement.webhook.testButton') }}
          </button>
        </div>
      </div>
    </div>
  </div>
</template>

<script setup lang="ts">
import { computed, onMounted, reactive, ref } from 'vue'
import { useI18n } from 'vue-i18n'
import Select from '@/components/common/Select.vue'
import {
  getBalanceWebhookConfig,
  saveBalanceWebhookConfig,
  testBalanceWebhook,
  type BalanceWebhookType,
  type UserBalanceWebhookConfig,
} from '@/api/user'
import { extractApiErrorMessage } from '@/utils/apiError'

const { t } = useI18n()

const form = reactive<UserBalanceWebhookConfig>({
  enabled: false,
  webhook_type: 'serverchan',
  webhook_url: '',
  threshold: 5,
})

const saving = ref(false)
const testing = ref(false)
const feedback = ref<{ type: 'ok' | 'err'; text: string } | null>(null)

const channelKeys: BalanceWebhookType[] = [
  'serverchan',
  'pushplus',
  'feishu',
  'dingtalk',
  'wecom',
  'telegram',
  'generic',
]

const channelOptions = computed(() =>
  channelKeys.map((k) => ({
    value: k,
    label: t(`engagement.webhook.channels.${k}`),
  })),
)

const currentHint = computed(() => t(`engagement.webhook.hints.${form.webhook_type}`))

function formatTime(iso: string): string {
  try {
    return new Date(iso).toLocaleString()
  } catch {
    return iso
  }
}

async function loadConfig() {
  try {
    const cfg = await getBalanceWebhookConfig()
    form.enabled = Boolean(cfg.enabled)
    form.webhook_type = (cfg.webhook_type || 'serverchan') as BalanceWebhookType
    form.webhook_url = cfg.webhook_url || ''
    form.threshold = Number(cfg.threshold ?? 5)
    form.last_notified_at = cfg.last_notified_at
  } catch {
    // Keep default form
  }
}

async function handleSave() {
  saving.value = true
  feedback.value = null
  try {
    const saved = await saveBalanceWebhookConfig({
      enabled: form.enabled,
      webhook_type: form.webhook_type,
      webhook_url: form.webhook_url,
      threshold: Number(form.threshold || 0),
    })
    form.enabled = saved.enabled
    form.webhook_type = saved.webhook_type
    form.webhook_url = saved.webhook_url
    form.threshold = saved.threshold
    feedback.value = { type: 'ok', text: t('engagement.webhook.savedSuccess') }
  } catch (err) {
    feedback.value = {
      type: 'err',
      text: extractApiErrorMessage(err, t('engagement.webhook.actionFailed')),
    }
  } finally {
    saving.value = false
  }
}

async function handleTest() {
  testing.value = true
  feedback.value = null
  try {
    await testBalanceWebhook({
      enabled: true,
      webhook_type: form.webhook_type,
      webhook_url: form.webhook_url,
      threshold: Number(form.threshold || 0),
    })
    feedback.value = { type: 'ok', text: t('engagement.webhook.testSuccess') }
  } catch (err) {
    feedback.value = {
      type: 'err',
      text: extractApiErrorMessage(err, t('engagement.webhook.actionFailed')),
    }
  } finally {
    testing.value = false
  }
}

onMounted(() => {
  void loadConfig()
})
</script>
