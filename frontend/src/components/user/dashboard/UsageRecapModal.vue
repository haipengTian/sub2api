<template>
  <Teleport to="body">
    <div
      v-if="show"
      class="fixed inset-0 z-50 flex items-center justify-center bg-black/60 p-4 backdrop-blur-sm"
      @click.self="emit('close')"
    >
      <div class="flex max-h-[92vh] w-full max-w-lg flex-col overflow-hidden rounded-2xl bg-white shadow-2xl dark:bg-dark-900">
        <!-- Modal Header -->
        <div class="flex items-center justify-between border-b border-gray-200 px-5 py-3.5 dark:border-dark-700">
          <h3 class="text-base font-bold text-gray-900 dark:text-white">
            {{ t('engagement.recap.modalTitle') }}
          </h3>
          <div class="flex items-center gap-2">
            <div class="inline-flex rounded-lg bg-gray-100 p-0.5 dark:bg-dark-800">
              <button
                type="button"
                class="rounded-md px-2.5 py-1 text-xs font-medium transition-colors"
                :class="period === '7d' ? 'bg-white text-primary-600 shadow-sm dark:bg-dark-700 dark:text-primary-400' : 'text-gray-600 dark:text-gray-400'"
                @click="switchPeriod('7d')"
              >
                {{ t('engagement.recap.period7d') }}
              </button>
              <button
                type="button"
                class="rounded-md px-2.5 py-1 text-xs font-medium transition-colors"
                :class="period === '30d' ? 'bg-white text-primary-600 shadow-sm dark:bg-dark-700 dark:text-primary-400' : 'text-gray-600 dark:text-gray-400'"
                @click="switchPeriod('30d')"
              >
                {{ t('engagement.recap.period30d') }}
              </button>
            </div>
            <button
              type="button"
              class="rounded-lg p-1.5 text-gray-400 hover:bg-gray-100 hover:text-gray-600 dark:hover:bg-dark-800"
              @click="emit('close')"
            >
              ✕
            </button>
          </div>
        </div>

        <!-- Preview Body -->
        <div class="flex-1 overflow-y-auto p-5">
          <div v-if="loading" class="flex h-80 items-center justify-center text-sm text-gray-500">
            {{ t('common.loading') }}
          </div>

          <!-- Cosmic Shareable Poster Preview -->
          <div
            v-else
            class="relative overflow-hidden rounded-2xl bg-gradient-to-br from-slate-950 via-indigo-950 to-slate-900 p-6 text-white shadow-xl"
          >
            <!-- Ambient glow -->
            <div class="pointer-events-none absolute -right-12 -top-12 h-44 w-44 rounded-full bg-indigo-500/25 blur-3xl" />
            <div class="pointer-events-none absolute -bottom-12 -left-12 h-44 w-44 rounded-full bg-emerald-500/20 blur-3xl" />

            <!-- Header -->
            <div class="relative flex items-center justify-between">
              <div>
                <div class="text-xs font-semibold uppercase tracking-widest text-indigo-300">
                  {{ siteName }}
                </div>
                <div class="mt-1 text-xl font-extrabold tracking-tight">
                  {{ displayUserName }}
                </div>
              </div>
              <span class="rounded-full border border-indigo-400/40 bg-indigo-500/20 px-3 py-1 text-xs font-semibold text-indigo-200">
                {{ periodLabel }}
              </span>
            </div>

            <!-- 4 KPI Cards -->
            <div class="relative mt-5 grid grid-cols-2 gap-3">
              <div class="rounded-xl border border-white/10 bg-white/5 p-3.5">
                <div class="text-[11px] text-slate-300">{{ t('engagement.recap.requestsLabel') }}</div>
                <div class="mt-1 font-mono text-xl font-bold">{{ recap.requests.toLocaleString() }}</div>
              </div>
              <div class="rounded-xl border border-white/10 bg-white/5 p-3.5">
                <div class="text-[11px] text-slate-300">{{ t('engagement.recap.tokensLabel') }}</div>
                <div class="mt-1 font-mono text-xl font-bold">{{ formatCompact(recap.tokens) }}</div>
              </div>
              <div class="rounded-xl border border-white/10 bg-white/5 p-3.5">
                <div class="text-[11px] text-slate-300">{{ t('engagement.recap.actualSpendLabel') }}</div>
                <div class="mt-1 font-mono text-xl font-bold text-sky-300">${{ recap.actualSpend.toFixed(2) }}</div>
              </div>
              <div class="rounded-xl border border-emerald-400/30 bg-emerald-500/15 p-3.5">
                <div class="text-[11px] text-emerald-200">{{ t('engagement.recap.savedEstimateLabel') }}</div>
                <div class="mt-1 font-mono text-xl font-bold text-emerald-300">+${{ recap.savedEstimate.toFixed(2) }}</div>
              </div>
            </div>

            <!-- Top 3 Models -->
            <div class="relative mt-5 rounded-xl border border-white/10 bg-white/5 p-4">
              <div class="text-xs font-semibold text-indigo-200">{{ t('engagement.recap.topModelsTitle') }}</div>
              <div v-if="recap.topModels.length === 0" class="mt-2 text-xs text-slate-400">
                {{ t('engagement.recap.noModelsYet') }}
              </div>
              <div v-else class="mt-2.5 space-y-2">
                <div
                  v-for="(m, i) in recap.topModels"
                  :key="m.model"
                  class="flex items-center justify-between text-xs"
                >
                  <div class="flex items-center gap-2 min-w-0">
                    <span class="flex h-5 w-5 shrink-0 items-center justify-center rounded-full bg-indigo-500/30 font-mono text-[11px] font-bold text-indigo-200">
                      {{ i + 1 }}
                    </span>
                    <span class="truncate font-mono font-medium text-white">{{ m.model }}</span>
                  </div>
                  <span class="ml-2 shrink-0 font-mono text-slate-300">
                    {{ m.requests.toLocaleString() }} req · ${{ m.actual_cost.toFixed(2) }}
                  </span>
                </div>
              </div>
            </div>

            <!-- Footer QR & Referral -->
            <div class="relative mt-5 flex items-center justify-between gap-4 border-t border-white/10 pt-4">
              <div class="min-w-0">
                <div class="text-xs font-semibold text-white">{{ t('engagement.recap.inviteTip') }}</div>
                <div v-if="affCode" class="mt-1 text-[11px] text-indigo-200">
                  {{ t('engagement.recap.inviteCodeLabel') }}：<span class="font-mono font-bold text-white">{{ affCode }}</span>
                </div>
                <div class="mt-1 truncate font-mono text-[11px] text-slate-400">{{ inviteLink }}</div>
              </div>
              <div v-if="qrDataUrl" class="shrink-0 rounded-xl bg-white p-1.5 shadow">
                <img :src="qrDataUrl" alt="Invite QR" class="h-16 w-16" />
              </div>
            </div>
          </div>
        </div>

        <!-- Footer Buttons -->
        <div class="flex flex-wrap items-center justify-end gap-2.5 border-t border-gray-200 px-5 py-3.5 dark:border-dark-700">
          <span v-if="copied" class="mr-auto text-xs font-medium text-emerald-600 dark:text-emerald-400">
            {{ t('engagement.recap.copiedText') }}
          </span>
          <button type="button" class="btn btn-secondary btn-sm" @click="copyShareText">
            {{ t('engagement.recap.copyShareText') }}
          </button>
          <button
            type="button"
            class="btn btn-primary btn-sm"
            :disabled="downloading || loading"
            @click="downloadPosterPng"
          >
            {{ downloading ? t('engagement.recap.downloading') : t('engagement.recap.downloadPng') }}
          </button>
        </div>
      </div>
    </div>
  </Teleport>
</template>

<script setup lang="ts">
import { computed, reactive, ref, watch } from 'vue'
import { useI18n } from 'vue-i18n'
import QRCode from 'qrcode'
import { usageAPI } from '@/api/usage'
import { getAffiliateDetail } from '@/api/user'
import { useAuthStore } from '@/stores/auth'
import { useAppStore } from '@/stores/app'
import { formatDateLocalInput } from '@/utils/format'

const props = defineProps<{
  show: boolean
}>()

const emit = defineEmits<{
  close: []
}>()

const { t } = useI18n()
const authStore = useAuthStore()
const appStore = useAppStore()

const period = ref<'7d' | '30d'>('7d')
const loading = ref(false)
const downloading = ref(false)
const copied = ref(false)
const affCode = ref('')
const qrDataUrl = ref('')

const recap = reactive({
  requests: 0,
  tokens: 0,
  actualSpend: 0,
  standardCost: 0,
  savedEstimate: 0,
  topModels: [] as Array<{ model: string; requests: number; actual_cost: number }>,
})

const siteName = computed(() => appStore.cachedPublicSettings?.site_name || 'Sub2API')
const displayUserName = computed(() => authStore.user?.username || authStore.user?.email || 'AI Explorer')
const periodLabel = computed(() =>
  period.value === '7d' ? t('engagement.recap.period7d') : t('engagement.recap.period30d'),
)

const inviteLink = computed(() => {
  const origin = typeof window !== 'undefined' ? window.location.origin : ''
  return affCode.value ? `${origin}/register?aff=${encodeURIComponent(affCode.value)}` : origin
})

function formatCompact(val: number): string {
  if (val >= 1_000_000_000) return `${(val / 1_000_000_000).toFixed(2)}B`
  if (val >= 1_000_000) return `${(val / 1_000_000).toFixed(2)}M`
  if (val >= 1_000) return `${(val / 1_000).toFixed(1)}K`
  return String(Math.round(val))
}

async function loadRecap() {
  loading.value = true
  copied.value = false
  try {
    const days = period.value === '7d' ? 6 : 29
    const endDate = formatDateLocalInput(new Date())
    const startDate = formatDateLocalInput(new Date(Date.now() - days * 86400000))

    const [modelsRes, trendRes, affRes] = await Promise.all([
      usageAPI.getDashboardModels({ start_date: startDate, end_date: endDate }).catch(() => ({ models: [] })),
      usageAPI.getDashboardTrend({ start_date: startDate, end_date: endDate, granularity: 'day' }).catch(() => ({ trend: [] })),
      getAffiliateDetail().catch(() => null),
    ])

    const models = modelsRes.models || []
    const trend = trendRes.trend || []

    let requests = trend.reduce((s, p) => s + (p.requests || 0), 0)
    let tokens = trend.reduce((s, p) => s + (p.total_tokens || 0), 0)
    let actualSpend = trend.reduce((s, p) => s + (p.actual_cost || 0), 0)
    let standardCost = trend.reduce((s, p) => s + (p.cost || 0), 0)

    if (requests === 0 && models.length > 0) {
      requests = models.reduce((s, m) => s + (m.requests || 0), 0)
      tokens = models.reduce((s, m) => s + (m.total_tokens || 0), 0)
      actualSpend = models.reduce((s, m) => s + (m.actual_cost || 0), 0)
      standardCost = models.reduce((s, m) => s + (m.cost || 0), 0)
    }

    // Compare against official API + subscription baseline (conservative ~1.45x when standardCost <= actualSpend)
    const officialBaseline = Math.max(standardCost * 1.25, actualSpend * 1.45)
    recap.requests = requests
    recap.tokens = tokens
    recap.actualSpend = actualSpend
    recap.standardCost = standardCost
    recap.savedEstimate = Math.max(0, officialBaseline - actualSpend)
    recap.topModels = [...models]
      .sort((a, b) => (b.actual_cost || 0) - (a.actual_cost || 0))
      .slice(0, 3)
      .map((m) => ({ model: m.model, requests: m.requests || 0, actual_cost: m.actual_cost || 0 }))

    affCode.value = affRes?.aff_code || ''
    qrDataUrl.value = await QRCode.toDataURL(inviteLink.value, {
      width: 180,
      margin: 1,
      color: { dark: '#0f172a', light: '#ffffff' },
    })
  } finally {
    loading.value = false
  }
}

function switchPeriod(p: '7d' | '30d') {
  if (period.value === p) return
  period.value = p
  void loadRecap()
}

async function copyShareText() {
  const caption = t('engagement.recap.shareTemplate', {
    site: siteName.value,
    period: periodLabel.value,
    requests: recap.requests.toLocaleString(),
    tokens: formatCompact(recap.tokens),
    spend: recap.actualSpend.toFixed(2),
    saved: recap.savedEstimate.toFixed(2),
    link: inviteLink.value,
  })
  try {
    await navigator.clipboard.writeText(caption)
    copied.value = true
    setTimeout(() => { copied.value = false }, 2500)
  } catch {
    // Fallback ignore
  }
}

function roundRect(ctx: CanvasRenderingContext2D, x: number, y: number, w: number, h: number, r: number) {
  ctx.beginPath()
  ctx.moveTo(x + r, y)
  ctx.lineTo(x + w - r, y)
  ctx.quadraticCurveTo(x + w, y, x + w, y + r)
  ctx.lineTo(x + w, y + h - r)
  ctx.quadraticCurveTo(x + w, y + h, x + w - r, y + h)
  ctx.lineTo(x + r, y + h)
  ctx.quadraticCurveTo(x, y + h, x, y + h - r)
  ctx.lineTo(x, y + r)
  ctx.quadraticCurveTo(x, y, x + r, y)
  ctx.closePath()
}

async function downloadPosterPng() {
  downloading.value = true
  try {
    const W = 900
    const H = 1160
    const canvas = document.createElement('canvas')
    canvas.width = W
    canvas.height = H
    const ctx = canvas.getContext('2d')
    if (!ctx) return

    // Cosmic dark background gradient
    const bg = ctx.createLinearGradient(0, 0, W, H)
    bg.addColorStop(0, '#020617')
    bg.addColorStop(0.5, '#1e1b4b')
    bg.addColorStop(1, '#0f172a')
    ctx.fillStyle = bg
    ctx.fillRect(0, 0, W, H)

    // Subtle radial glows
    const glow1 = ctx.createRadialGradient(W - 120, 120, 20, W - 120, 120, 280)
    glow1.addColorStop(0, 'rgba(99, 102, 241, 0.32)')
    glow1.addColorStop(1, 'rgba(99, 102, 241, 0)')
    ctx.fillStyle = glow1
    ctx.fillRect(0, 0, W, H)

    const glow2 = ctx.createRadialGradient(140, H - 140, 20, 140, H - 140, 280)
    glow2.addColorStop(0, 'rgba(16, 185, 129, 0.22)')
    glow2.addColorStop(1, 'rgba(16, 185, 129, 0)')
    ctx.fillStyle = glow2
    ctx.fillRect(0, 0, W, H)

    // Header
    ctx.fillStyle = '#a5b4fc'
    ctx.font = '600 22px system-ui, -apple-system, sans-serif'
    ctx.fillText(siteName.value.toUpperCase(), 60, 92)

    ctx.fillStyle = '#ffffff'
    ctx.font = '800 44px system-ui, -apple-system, sans-serif'
    ctx.fillText(displayUserName.value, 60, 152)

    // Period pill
    roundRect(ctx, W - 210, 68, 150, 44, 22)
    ctx.fillStyle = 'rgba(99, 102, 241, 0.28)'
    ctx.fill()
    ctx.fillStyle = '#e0e7ff'
    ctx.font = '600 20px system-ui, -apple-system, sans-serif'
    ctx.textAlign = 'center'
    ctx.fillText(periodLabel.value, W - 135, 97)
    ctx.textAlign = 'left'

    // 4 KPI Cards
    const cards = [
      { label: t('engagement.recap.requestsLabel'), val: recap.requests.toLocaleString(), color: '#ffffff', accent: false },
      { label: t('engagement.recap.tokensLabel'), val: formatCompact(recap.tokens), color: '#ffffff', accent: false },
      { label: t('engagement.recap.actualSpendLabel'), val: `$${recap.actualSpend.toFixed(2)}`, color: '#7dd3fc', accent: false },
      { label: t('engagement.recap.savedEstimateLabel'), val: `+$${recap.savedEstimate.toFixed(2)}`, color: '#6ee7b7', accent: true },
    ]
    cards.forEach((c, idx) => {
      const col = idx % 2
      const row = Math.floor(idx / 2)
      const x = 60 + col * 400
      const y = 210 + row * 165
      roundRect(ctx, x, y, 380, 140, 22)
      ctx.fillStyle = c.accent ? 'rgba(16, 185, 129, 0.16)' : 'rgba(255, 255, 255, 0.06)'
      ctx.fill()
      ctx.strokeStyle = c.accent ? 'rgba(52, 211, 153, 0.4)' : 'rgba(255, 255, 255, 0.12)'
      ctx.lineWidth = 2
      ctx.stroke()

      ctx.fillStyle = c.accent ? '#a7f3d0' : '#cbd5e1'
      ctx.font = '500 20px system-ui, -apple-system, sans-serif'
      ctx.fillText(c.label, x + 28, y + 48)

      ctx.fillStyle = c.color
      ctx.font = '700 42px ui-monospace, SFMono-Regular, monospace'
      ctx.fillText(c.val, x + 28, y + 108)
    })

    // Top 3 Models Card
    roundRect(ctx, 60, 565, 780, 285, 24)
    ctx.fillStyle = 'rgba(255, 255, 255, 0.06)'
    ctx.fill()
    ctx.strokeStyle = 'rgba(255, 255, 255, 0.12)'
    ctx.lineWidth = 2
    ctx.stroke()

    ctx.fillStyle = '#c7d2fe'
    ctx.font = '600 22px system-ui, -apple-system, sans-serif'
    ctx.fillText(t('engagement.recap.topModelsTitle'), 92, 616)

    if (recap.topModels.length === 0) {
      ctx.fillStyle = '#94a3b8'
      ctx.font = '400 22px system-ui, -apple-system, sans-serif'
      ctx.fillText(t('engagement.recap.noModelsYet'), 92, 680)
    } else {
      recap.topModels.forEach((m, i) => {
        const y = 678 + i * 58
        ctx.fillStyle = 'rgba(99, 102, 241, 0.35)'
        ctx.beginPath()
        ctx.arc(108, y - 7, 16, 0, Math.PI * 2)
        ctx.fill()
        ctx.fillStyle = '#e0e7ff'
        ctx.font = '700 18px ui-monospace, monospace'
        ctx.textAlign = 'center'
        ctx.fillText(String(i + 1), 108, y - 1)
        ctx.textAlign = 'left'

        ctx.fillStyle = '#ffffff'
        ctx.font = '600 24px ui-monospace, monospace'
        ctx.fillText(m.model.slice(0, 26), 140, y)

        ctx.fillStyle = '#cbd5e1'
        ctx.font = '500 22px ui-monospace, monospace'
        ctx.textAlign = 'right'
        ctx.fillText(`${m.requests.toLocaleString()} req · $${m.actual_cost.toFixed(2)}`, 808, y)
        ctx.textAlign = 'left'
      })
    }

    // Footer divider & QR
    ctx.strokeStyle = 'rgba(255, 255, 255, 0.15)'
    ctx.lineWidth = 1.5
    ctx.beginPath()
    ctx.moveTo(60, 905)
    ctx.lineTo(W - 60, 905)
    ctx.stroke()

    ctx.fillStyle = '#ffffff'
    ctx.font = '700 26px system-ui, -apple-system, sans-serif'
    ctx.fillText(t('engagement.recap.inviteTip'), 60, 965)

    if (affCode.value) {
      ctx.fillStyle = '#c7d2fe'
      ctx.font = '600 22px system-ui, -apple-system, sans-serif'
      ctx.fillText(`${t('engagement.recap.inviteCodeLabel')}：${affCode.value}`, 60, 1012)
    }

    ctx.fillStyle = '#94a3b8'
    ctx.font = '400 18px ui-monospace, monospace'
    ctx.fillText(inviteLink.value.slice(0, 52), 60, 1058)

    if (qrDataUrl.value) {
      await new Promise<void>((resolve) => {
        const img = new Image()
        img.onload = () => {
          roundRect(ctx, W - 230, 930, 170, 170, 18)
          ctx.fillStyle = '#ffffff'
          ctx.fill()
          ctx.drawImage(img, W - 218, 942, 146, 146)
          resolve()
        }
        img.onerror = () => resolve()
        img.src = qrDataUrl.value
      })
    }

    const link = document.createElement('a')
    link.download = `ai-recap-${period.value}.png`
    link.href = canvas.toDataURL('image/png')
    link.click()
  } finally {
    downloading.value = false
  }
}

watch(
  () => props.show,
  (visible) => {
    if (visible) void loadRecap()
  },
)
</script>
