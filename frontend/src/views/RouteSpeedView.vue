<template>
  <AppLayout v-if="isAuthenticated">
    <div class="route-speed-page mx-auto max-w-5xl space-y-6">
      <!-- Header bar -->
      <div class="flex flex-col gap-4 sm:flex-row sm:items-center sm:justify-between">
        <div>
          <h1 class="text-2xl font-bold text-gray-900 dark:text-white">
            {{ t('routeSpeed.title') }}
          </h1>
          <p class="mt-1 text-sm text-gray-500 dark:text-dark-400">
            {{ t('routeSpeed.subtitle') }}
          </p>
        </div>
        <button
          type="button"
          class="btn btn-primary inline-flex shrink-0 items-center justify-center gap-2"
          :disabled="isTestingAll || allCandidates.length === 0"
          data-testid="run-all-speed-test"
          @click="runAllTests"
        >
          <svg
            class="h-4 w-4"
            :class="{ 'animate-spin': isTestingAll }"
            fill="none"
            viewBox="0 0 24 24"
            stroke="currentColor"
            stroke-width="2"
          >
            <path
              v-if="isTestingAll"
              stroke-linecap="round"
              stroke-linejoin="round"
              d="M4 4v5h.582m15.356 2A8.001 8.001 0 004.582 9m0 0H9m11 11v-5h-.581m0 0a8.003 8.003 0 01-15.357-2m15.357 2H15"
            />
            <path
              v-else
              stroke-linecap="round"
              stroke-linejoin="round"
              d="M13 10V3L4 14h7v7l9-11h-7z"
            />
          </svg>
          <span>{{ isTestingAll ? t('routeSpeed.testing') : hasAnyCompleted ? t('routeSpeed.retestAll') : t('routeSpeed.startTest') }}</span>
        </button>
      </div>

      <!-- Recommendation Banner -->
      <section
        v-if="bestCandidate && bestResult && bestResult.avgMs !== null"
        data-testid="best-route-banner"
        class="rounded-2xl border border-emerald-200 bg-gradient-to-r from-emerald-50 via-teal-50/70 to-white p-5 shadow-sm dark:border-emerald-800/60 dark:from-emerald-950/40 dark:via-teal-950/30 dark:to-dark-900"
      >
        <div class="flex flex-col gap-4 md:flex-row md:items-center md:justify-between">
          <div class="min-w-0 space-y-1">
            <div class="flex flex-wrap items-center gap-2">
              <span class="inline-flex items-center gap-1 rounded-full bg-emerald-600 px-2.5 py-0.5 text-xs font-semibold text-white">
                <svg class="h-3.5 w-3.5" fill="none" viewBox="0 0 24 24" stroke="currentColor" stroke-width="2.2">
                  <path stroke-linecap="round" stroke-linejoin="round" d="M13 10V3L4 14h7v7l9-11h-7z" />
                </svg>
                {{ t('routeSpeed.recommendation.title') }}
              </span>
              <span
                v-if="ranked.savedMs !== null && ranked.savedMs > 0"
                class="rounded-full bg-emerald-100 px-2.5 py-0.5 text-xs font-medium text-emerald-700 dark:bg-emerald-900/50 dark:text-emerald-300"
              >
                {{ t('routeSpeed.recommendation.fasterBy', { ms: ranked.savedMs }) }}
              </span>
            </div>
            <div class="flex flex-wrap items-baseline gap-2.5 pt-1">
              <h2 class="text-lg font-bold text-gray-900 dark:text-white">{{ bestCandidate.name }}</h2>
              <code class="break-all rounded bg-white/80 px-2 py-0.5 font-mono text-xs text-gray-700 ring-1 ring-emerald-200/80 dark:bg-dark-800/80 dark:text-gray-200 dark:ring-emerald-800/50">
                {{ bestCandidate.baseUrl }}
              </code>
            </div>
            <p class="text-xs text-gray-600 dark:text-dark-300">
              {{
                reachableCount >= 2
                  ? t('routeSpeed.recommendation.fastestTip', { avg: bestResult.avgMs })
                  : t('routeSpeed.recommendation.singleAvailable')
              }}
            </p>
          </div>
          <div class="flex shrink-0 flex-wrap items-center gap-2">
            <button
              type="button"
              class="btn btn-primary btn-sm"
              @click="copyUrl(bestCandidate.baseUrl)"
            >
              {{ copiedKey === bestCandidate.baseUrl ? t('routeSpeed.actions.copied') : t('routeSpeed.actions.copyBaseUrl') }}
            </button>
            <button
              type="button"
              class="btn btn-secondary btn-sm"
              @click="copyUrl(bestCandidate.apiV1Url)"
            >
              {{ copiedKey === bestCandidate.apiV1Url ? t('routeSpeed.actions.copied') : t('routeSpeed.actions.copyV1Url') }}
            </button>
          </div>
        </div>
      </section>

      <section
        v-else-if="allCompleted && !isTestingAll && reachableCount === 0"
        data-testid="all-failed-banner"
        class="rounded-2xl border border-rose-200 bg-rose-50/80 p-5 dark:border-rose-900/60 dark:bg-rose-950/30"
      >
        <h2 class="text-sm font-semibold text-rose-800 dark:text-rose-200">
          {{ t('routeSpeed.recommendation.allFailedTitle') }}
        </h2>
        <p class="mt-1 text-xs text-rose-700 dark:text-rose-300">
          {{ t('routeSpeed.recommendation.allFailedDesc') }}
        </p>
      </section>

      <!-- Route Cards -->
      <div class="space-y-3" data-testid="route-list">
        <article
          v-for="item in orderedCandidates"
          :key="item.id"
          :data-testid="`route-card-${item.id}`"
          class="card rounded-2xl border p-5 transition-all"
          :class="
            ranked.bestId === item.id && getResult(item.id).status === 'done'
              ? 'border-emerald-300 ring-1 ring-emerald-200/70 dark:border-emerald-700/70 dark:ring-emerald-900/50'
              : 'border-gray-200 dark:border-dark-700'
          "
        >
          <div class="flex flex-col gap-4 lg:flex-row lg:items-center lg:justify-between">
            <!-- Left: Endpoint Info -->
            <div class="min-w-0 flex-1 space-y-1.5">
              <div class="flex flex-wrap items-center gap-2">
                <h3 class="text-base font-semibold text-gray-900 dark:text-white">{{ item.name }}</h3>
                <span
                  v-if="ranked.bestId === item.id && getResult(item.id).status === 'done'"
                  class="rounded-full bg-emerald-100 px-2 py-0.5 text-[11px] font-semibold text-emerald-700 dark:bg-emerald-900/40 dark:text-emerald-300"
                >
                  {{ t('routeSpeed.badges.recommended') }}
                </span>
                <span
                  v-if="item.isDefault"
                  class="rounded-full bg-primary-50 px-2 py-0.5 text-[11px] font-medium text-primary-700 dark:bg-primary-900/30 dark:text-primary-300"
                >
                  {{ t('routeSpeed.badges.default') }}
                </span>
                <span
                  v-if="item.isCurrent"
                  class="rounded-full bg-sky-50 px-2 py-0.5 text-[11px] font-medium text-sky-700 dark:bg-sky-900/30 dark:text-sky-300"
                >
                  {{ t('routeSpeed.badges.current') }}
                </span>
                <span
                  v-if="item.isCustomInput"
                  class="rounded-full bg-amber-50 px-2 py-0.5 text-[11px] font-medium text-amber-700 dark:bg-amber-900/30 dark:text-amber-300"
                >
                  {{ t('routeSpeed.badges.custom') }}
                </span>
              </div>

              <div class="flex flex-wrap items-center gap-2">
                <code class="break-all font-mono text-xs text-gray-600 dark:text-dark-300">{{ item.baseUrl }}</code>
              </div>

              <p v-if="item.description" class="text-xs text-gray-500 dark:text-dark-400">
                {{ item.description }}
              </p>
            </div>

            <!-- Middle: Latency Visual -->
            <div class="flex shrink-0 items-center gap-4 lg:w-56 lg:justify-end">
              <div v-if="getResult(item.id).status === 'testing'" class="flex items-center gap-2 text-xs text-primary-600 dark:text-primary-400">
                <span class="h-2.5 w-2.5 animate-ping rounded-full bg-primary-500"></span>
                <span>{{ t('routeSpeed.testingProgress', { completed: getResult(item.id).completed, total: getResult(item.id).total }) }}</span>
              </div>
              <div v-else-if="getResult(item.id).status === 'idle'" class="text-xs text-gray-400 dark:text-dark-500">
                {{ t('routeSpeed.waiting') }}
              </div>
              <div v-else-if="getResult(item.id).avgMs !== null" class="text-right">
                <div class="flex items-baseline justify-end gap-1.5">
                  <span class="font-mono text-2xl font-bold" :class="gradeTextClass(getResult(item.id).grade)">
                    {{ getResult(item.id).avgMs }}
                  </span>
                  <span class="text-xs text-gray-500 dark:text-dark-400">ms</span>
                  <span
                    class="ml-1 rounded-full px-2 py-0.5 text-[11px] font-medium"
                    :class="gradeBadgeClass(getResult(item.id).grade)"
                  >
                    {{ t(`routeSpeed.grades.${getResult(item.id).grade ?? 'failed'}`) }}
                  </span>
                </div>
                <div class="mt-1.5 h-1.5 w-36 overflow-hidden rounded-full bg-gray-100 dark:bg-dark-700">
                  <div
                    class="h-full rounded-full transition-all duration-300"
                    :class="gradeBarClass(getResult(item.id).grade)"
                    :style="{ width: `${latencyBarWidth(getResult(item.id).avgMs)}%` }"
                  ></div>
                </div>
              </div>
              <div v-else class="text-right">
                <span class="rounded-full bg-rose-100 px-2.5 py-0.5 text-xs font-medium text-rose-700 dark:bg-rose-900/40 dark:text-rose-300">
                  {{ t('routeSpeed.grades.failed') }}
                </span>
                <p class="mt-1 text-[11px] text-rose-600 dark:text-rose-400">
                  {{ formatProbeError(getResult(item.id)) }}
                </p>
              </div>
            </div>

            <!-- Right: Actions -->
            <div class="flex shrink-0 flex-wrap items-center gap-2">
              <button
                type="button"
                class="btn btn-secondary btn-xs"
                :disabled="getResult(item.id).status === 'testing'"
                @click="runSingleTest(item)"
              >
                {{ t('routeSpeed.retestSingle') }}
              </button>
              <button
                type="button"
                class="btn btn-secondary btn-xs"
                @click="copyUrl(item.baseUrl)"
              >
                {{ copiedKey === item.baseUrl ? t('routeSpeed.actions.copied') : t('routeSpeed.actions.copyBaseUrl') }}
              </button>
              <button
                type="button"
                class="btn btn-secondary btn-xs"
                @click="copyUrl(item.apiV1Url)"
              >
                {{ copiedKey === item.apiV1Url ? t('routeSpeed.actions.copied') : t('routeSpeed.actions.copyV1Url') }}
              </button>
              <button
                v-if="item.isCustomInput"
                type="button"
                class="btn btn-ghost btn-xs text-rose-600 hover:bg-rose-50 dark:text-rose-400 dark:hover:bg-rose-950/30"
                @click="removeCustomCandidate(item.id)"
              >
                {{ t('routeSpeed.actions.remove') }}
              </button>
            </div>
          </div>

          <!-- Detailed metrics footer -->
          <div
            v-if="getResult(item.id).status === 'done' && getResult(item.id).avgMs !== null"
            class="mt-4 grid grid-cols-2 gap-3 border-t border-gray-100 pt-3 text-xs sm:grid-cols-4 dark:border-dark-800"
          >
            <div>
              <span class="text-gray-400 dark:text-dark-400">{{ t('routeSpeed.metrics.minMax') }}</span>
              <p class="mt-0.5 font-mono font-medium text-gray-800 dark:text-gray-200">
                {{ getResult(item.id).minMs }} / {{ getResult(item.id).maxMs }} ms
              </p>
            </div>
            <div>
              <span class="text-gray-400 dark:text-dark-400">{{ t('routeSpeed.metrics.jitter') }}</span>
              <p class="mt-0.5 font-mono font-medium text-gray-800 dark:text-gray-200">
                {{ getResult(item.id).jitterMs ?? 0 }} ms
              </p>
            </div>
            <div>
              <span class="text-gray-400 dark:text-dark-400">{{ t('routeSpeed.metrics.coldStart') }}</span>
              <p class="mt-0.5 font-mono font-medium text-gray-800 dark:text-gray-200">
                {{ getResult(item.id).coldMs !== null ? `${getResult(item.id).coldMs} ms` : '-' }}
              </p>
            </div>
            <div>
              <span class="text-gray-400 dark:text-dark-400">{{ t('routeSpeed.metrics.successRate') }}</span>
              <p class="mt-0.5 font-mono font-medium text-gray-800 dark:text-gray-200">
                {{ getResult(item.id).successCount }}/{{ getResult(item.id).totalCount }}
                ({{ Math.round((getResult(item.id).successCount / Math.max(1, getResult(item.id).totalCount)) * 100) }}%)
              </p>
            </div>
          </div>
        </article>
      </div>

      <!-- Add temporary custom domain for comparison -->
      <section class="card rounded-2xl border border-gray-200 p-5 dark:border-dark-700">
        <h3 class="text-sm font-semibold text-gray-900 dark:text-white">
          {{ t('routeSpeed.customInput.title') }}
        </h3>
        <form class="mt-3 flex flex-col gap-2 sm:flex-row" @submit.prevent="handleAddCustomEndpoint">
          <input
            v-model="customUrlInput"
            type="text"
            class="input flex-1"
            :placeholder="t('routeSpeed.customInput.placeholder')"
            data-testid="custom-route-input"
          />
          <button type="submit" class="btn btn-secondary shrink-0" data-testid="add-custom-route-btn">
            {{ t('routeSpeed.customInput.addAndTest') }}
          </button>
        </form>
        <p v-if="customInputError" class="mt-2 text-xs text-rose-600 dark:text-rose-400">
          {{ customInputError }}
        </p>
      </section>

      <!-- Tips -->
      <section class="rounded-2xl border border-gray-200/80 bg-gray-50/70 p-5 text-xs leading-6 text-gray-600 dark:border-dark-800 dark:bg-dark-900/50 dark:text-dark-300">
        <h3 class="font-semibold text-gray-800 dark:text-gray-200">{{ t('routeSpeed.tips.title') }}</h3>
        <ul class="mt-2 list-disc space-y-1 pl-4">
          <li>{{ t('routeSpeed.tips.item1') }}</li>
          <li>{{ t('routeSpeed.tips.item2') }}</li>
          <li>{{ t('routeSpeed.tips.item3') }}</li>
          <li v-if="isAdmin" class="font-medium text-primary-700 dark:text-primary-400">
            {{ t('routeSpeed.tips.adminHint') }}
          </li>
        </ul>
      </section>
    </div>
  </AppLayout>

  <!-- Public standalone view for unauthenticated visitors -->
  <div v-else class="route-speed-page min-h-screen bg-gray-50 text-gray-900 dark:bg-dark-950 dark:text-white">
    <header class="credit-public-nav glass sticky top-0 z-30 border-b border-gray-200/60 dark:border-dark-800/80">
      <div class="mx-auto flex max-w-5xl items-center justify-between gap-4 px-4 py-3.5 sm:px-6">
        <router-link to="/home" class="flex min-w-0 items-center gap-3">
          <span class="flex h-9 w-9 shrink-0 items-center justify-center overflow-hidden rounded-xl bg-white shadow-sm ring-1 ring-gray-200 dark:bg-dark-800 dark:ring-dark-700">
            <img :src="siteLogo || '/logo.svg'" alt="Logo" class="h-full w-full object-contain" />
          </span>
          <span class="truncate text-base font-semibold text-gray-900 dark:text-white">{{ siteName }}</span>
        </router-link>

        <div class="flex shrink-0 items-center gap-2">
          <LocaleSwitcher />
          <button
            type="button"
            class="flex h-9 w-9 items-center justify-center rounded-lg text-gray-500 transition-colors hover:bg-gray-100 dark:text-dark-400 dark:hover:bg-dark-800"
            :title="isDark ? t('home.switchToLight') : t('home.switchToDark')"
            @click="toggleTheme"
          >
            <Icon v-if="isDark" name="sun" size="md" />
            <Icon v-else name="moon" size="md" />
          </button>
          <router-link
            :to="{ path: '/login', query: { redirect: '/speed-test' } }"
            class="btn btn-primary btn-sm"
          >
            {{ t('home.login') }}
          </router-link>
        </div>
      </div>
    </header>

    <main class="credit-public-main mx-auto max-w-5xl space-y-6 px-4 py-6 sm:px-6 sm:py-8">
      <div class="flex flex-col gap-4 sm:flex-row sm:items-center sm:justify-between">
        <div>
          <h1 class="text-2xl font-bold text-gray-900 dark:text-white">
            {{ t('routeSpeed.title') }}
          </h1>
          <p class="mt-1 text-sm text-gray-500 dark:text-dark-400">
            {{ t('routeSpeed.subtitle') }}
          </p>
        </div>
        <button
          type="button"
          class="btn btn-primary inline-flex shrink-0 items-center justify-center gap-2"
          :disabled="isTestingAll || allCandidates.length === 0"
          data-testid="run-all-speed-test"
          @click="runAllTests"
        >
          <span>{{ isTestingAll ? t('routeSpeed.testing') : hasAnyCompleted ? t('routeSpeed.retestAll') : t('routeSpeed.startTest') }}</span>
        </button>
      </div>

      <!-- Recommendation Banner -->
      <section
        v-if="bestCandidate && bestResult && bestResult.avgMs !== null"
        data-testid="best-route-banner"
        class="rounded-2xl border border-emerald-200 bg-gradient-to-r from-emerald-50 via-teal-50/70 to-white p-5 shadow-sm dark:border-emerald-800/60 dark:from-emerald-950/40 dark:via-teal-950/30 dark:to-dark-900"
      >
        <div class="flex flex-col gap-4 md:flex-row md:items-center md:justify-between">
          <div class="min-w-0 space-y-1">
            <div class="flex flex-wrap items-center gap-2">
              <span class="inline-flex items-center gap-1 rounded-full bg-emerald-600 px-2.5 py-0.5 text-xs font-semibold text-white">
                {{ t('routeSpeed.recommendation.title') }}
              </span>
              <span
                v-if="ranked.savedMs !== null && ranked.savedMs > 0"
                class="rounded-full bg-emerald-100 px-2.5 py-0.5 text-xs font-medium text-emerald-700 dark:bg-emerald-900/50 dark:text-emerald-300"
              >
                {{ t('routeSpeed.recommendation.fasterBy', { ms: ranked.savedMs }) }}
              </span>
            </div>
            <div class="flex flex-wrap items-baseline gap-2.5 pt-1">
              <h2 class="text-lg font-bold text-gray-900 dark:text-white">{{ bestCandidate.name }}</h2>
              <code class="break-all rounded bg-white/80 px-2 py-0.5 font-mono text-xs text-gray-700 ring-1 ring-emerald-200/80 dark:bg-dark-800/80 dark:text-gray-200 dark:ring-emerald-800/50">
                {{ bestCandidate.baseUrl }}
              </code>
            </div>
            <p class="text-xs text-gray-600 dark:text-dark-300">
              {{
                reachableCount >= 2
                  ? t('routeSpeed.recommendation.fastestTip', { avg: bestResult.avgMs })
                  : t('routeSpeed.recommendation.singleAvailable')
              }}
            </p>
          </div>
          <div class="flex shrink-0 flex-wrap items-center gap-2">
            <button type="button" class="btn btn-primary btn-sm" @click="copyUrl(bestCandidate.baseUrl)">
              {{ copiedKey === bestCandidate.baseUrl ? t('routeSpeed.actions.copied') : t('routeSpeed.actions.copyBaseUrl') }}
            </button>
            <button type="button" class="btn btn-secondary btn-sm" @click="copyUrl(bestCandidate.apiV1Url)">
              {{ copiedKey === bestCandidate.apiV1Url ? t('routeSpeed.actions.copied') : t('routeSpeed.actions.copyV1Url') }}
            </button>
          </div>
        </div>
      </section>

      <section
        v-else-if="allCompleted && !isTestingAll && reachableCount === 0"
        data-testid="all-failed-banner"
        class="rounded-2xl border border-rose-200 bg-rose-50/80 p-5 dark:border-rose-900/60 dark:bg-rose-950/30"
      >
        <h2 class="text-sm font-semibold text-rose-800 dark:text-rose-200">
          {{ t('routeSpeed.recommendation.allFailedTitle') }}
        </h2>
        <p class="mt-1 text-xs text-rose-700 dark:text-rose-300">
          {{ t('routeSpeed.recommendation.allFailedDesc') }}
        </p>
      </section>

      <!-- Route Cards -->
      <div class="space-y-3" data-testid="route-list">
        <article
          v-for="item in orderedCandidates"
          :key="item.id"
          :data-testid="`route-card-${item.id}`"
          class="card rounded-2xl border p-5 transition-all"
          :class="
            ranked.bestId === item.id && getResult(item.id).status === 'done'
              ? 'border-emerald-300 ring-1 ring-emerald-200/70 dark:border-emerald-700/70 dark:ring-emerald-900/50'
              : 'border-gray-200 dark:border-dark-700'
          "
        >
          <div class="flex flex-col gap-4 lg:flex-row lg:items-center lg:justify-between">
            <div class="min-w-0 flex-1 space-y-1.5">
              <div class="flex flex-wrap items-center gap-2">
                <h3 class="text-base font-semibold text-gray-900 dark:text-white">{{ item.name }}</h3>
                <span
                  v-if="ranked.bestId === item.id && getResult(item.id).status === 'done'"
                  class="rounded-full bg-emerald-100 px-2 py-0.5 text-[11px] font-semibold text-emerald-700 dark:bg-emerald-900/40 dark:text-emerald-300"
                >
                  {{ t('routeSpeed.badges.recommended') }}
                </span>
                <span
                  v-if="item.isDefault"
                  class="rounded-full bg-primary-50 px-2 py-0.5 text-[11px] font-medium text-primary-700 dark:bg-primary-900/30 dark:text-primary-300"
                >
                  {{ t('routeSpeed.badges.default') }}
                </span>
                <span
                  v-if="item.isCurrent"
                  class="rounded-full bg-sky-50 px-2 py-0.5 text-[11px] font-medium text-sky-700 dark:bg-sky-900/30 dark:text-sky-300"
                >
                  {{ t('routeSpeed.badges.current') }}
                </span>
                <span
                  v-if="item.isCustomInput"
                  class="rounded-full bg-amber-50 px-2 py-0.5 text-[11px] font-medium text-amber-700 dark:bg-amber-900/30 dark:text-amber-300"
                >
                  {{ t('routeSpeed.badges.custom') }}
                </span>
              </div>
              <code class="block break-all font-mono text-xs text-gray-600 dark:text-dark-300">{{ item.baseUrl }}</code>
              <p v-if="item.description" class="text-xs text-gray-500 dark:text-dark-400">
                {{ item.description }}
              </p>
            </div>

            <div class="flex shrink-0 items-center gap-4 lg:w-56 lg:justify-end">
              <div v-if="getResult(item.id).status === 'testing'" class="flex items-center gap-2 text-xs text-primary-600 dark:text-primary-400">
                <span class="h-2.5 w-2.5 animate-ping rounded-full bg-primary-500"></span>
                <span>{{ t('routeSpeed.testingProgress', { completed: getResult(item.id).completed, total: getResult(item.id).total }) }}</span>
              </div>
              <div v-else-if="getResult(item.id).status === 'idle'" class="text-xs text-gray-400 dark:text-dark-500">
                {{ t('routeSpeed.waiting') }}
              </div>
              <div v-else-if="getResult(item.id).avgMs !== null" class="text-right">
                <div class="flex items-baseline justify-end gap-1.5">
                  <span class="font-mono text-2xl font-bold" :class="gradeTextClass(getResult(item.id).grade)">
                    {{ getResult(item.id).avgMs }}
                  </span>
                  <span class="text-xs text-gray-500 dark:text-dark-400">ms</span>
                  <span
                    class="ml-1 rounded-full px-2 py-0.5 text-[11px] font-medium"
                    :class="gradeBadgeClass(getResult(item.id).grade)"
                  >
                    {{ t(`routeSpeed.grades.${getResult(item.id).grade ?? 'failed'}`) }}
                  </span>
                </div>
                <div class="mt-1.5 h-1.5 w-36 overflow-hidden rounded-full bg-gray-100 dark:bg-dark-700">
                  <div
                    class="h-full rounded-full transition-all duration-300"
                    :class="gradeBarClass(getResult(item.id).grade)"
                    :style="{ width: `${latencyBarWidth(getResult(item.id).avgMs)}%` }"
                  ></div>
                </div>
              </div>
              <div v-else class="text-right">
                <span class="rounded-full bg-rose-100 px-2.5 py-0.5 text-xs font-medium text-rose-700 dark:bg-rose-900/40 dark:text-rose-300">
                  {{ t('routeSpeed.grades.failed') }}
                </span>
                <p class="mt-1 text-[11px] text-rose-600 dark:text-rose-400">
                  {{ formatProbeError(getResult(item.id)) }}
                </p>
              </div>
            </div>

            <div class="flex shrink-0 flex-wrap items-center gap-2">
              <button
                type="button"
                class="btn btn-secondary btn-xs"
                :disabled="getResult(item.id).status === 'testing'"
                @click="runSingleTest(item)"
              >
                {{ t('routeSpeed.retestSingle') }}
              </button>
              <button type="button" class="btn btn-secondary btn-xs" @click="copyUrl(item.baseUrl)">
                {{ copiedKey === item.baseUrl ? t('routeSpeed.actions.copied') : t('routeSpeed.actions.copyBaseUrl') }}
              </button>
              <button type="button" class="btn btn-secondary btn-xs" @click="copyUrl(item.apiV1Url)">
                {{ copiedKey === item.apiV1Url ? t('routeSpeed.actions.copied') : t('routeSpeed.actions.copyV1Url') }}
              </button>
              <button
                v-if="item.isCustomInput"
                type="button"
                class="btn btn-ghost btn-xs text-rose-600 hover:bg-rose-50 dark:text-rose-400 dark:hover:bg-rose-950/30"
                @click="removeCustomCandidate(item.id)"
              >
                {{ t('routeSpeed.actions.remove') }}
              </button>
            </div>
          </div>

          <div
            v-if="getResult(item.id).status === 'done' && getResult(item.id).avgMs !== null"
            class="mt-4 grid grid-cols-2 gap-3 border-t border-gray-100 pt-3 text-xs sm:grid-cols-4 dark:border-dark-800"
          >
            <div>
              <span class="text-gray-400 dark:text-dark-400">{{ t('routeSpeed.metrics.minMax') }}</span>
              <p class="mt-0.5 font-mono font-medium text-gray-800 dark:text-gray-200">
                {{ getResult(item.id).minMs }} / {{ getResult(item.id).maxMs }} ms
              </p>
            </div>
            <div>
              <span class="text-gray-400 dark:text-dark-400">{{ t('routeSpeed.metrics.jitter') }}</span>
              <p class="mt-0.5 font-mono font-medium text-gray-800 dark:text-gray-200">
                {{ getResult(item.id).jitterMs ?? 0 }} ms
              </p>
            </div>
            <div>
              <span class="text-gray-400 dark:text-dark-400">{{ t('routeSpeed.metrics.coldStart') }}</span>
              <p class="mt-0.5 font-mono font-medium text-gray-800 dark:text-gray-200">
                {{ getResult(item.id).coldMs !== null ? `${getResult(item.id).coldMs} ms` : '-' }}
              </p>
            </div>
            <div>
              <span class="text-gray-400 dark:text-dark-400">{{ t('routeSpeed.metrics.successRate') }}</span>
              <p class="mt-0.5 font-mono font-medium text-gray-800 dark:text-gray-200">
                {{ getResult(item.id).successCount }}/{{ getResult(item.id).totalCount }}
                ({{ Math.round((getResult(item.id).successCount / Math.max(1, getResult(item.id).totalCount)) * 100) }}%)
              </p>
            </div>
          </div>
        </article>
      </div>

      <section class="card rounded-2xl border border-gray-200 p-5 dark:border-dark-700">
        <h3 class="text-sm font-semibold text-gray-900 dark:text-white">
          {{ t('routeSpeed.customInput.title') }}
        </h3>
        <form class="mt-3 flex flex-col gap-2 sm:flex-row" @submit.prevent="handleAddCustomEndpoint">
          <input
            v-model="customUrlInput"
            type="text"
            class="input flex-1"
            :placeholder="t('routeSpeed.customInput.placeholder')"
            data-testid="custom-route-input"
          />
          <button type="submit" class="btn btn-secondary shrink-0" data-testid="add-custom-route-btn">
            {{ t('routeSpeed.customInput.addAndTest') }}
          </button>
        </form>
        <p v-if="customInputError" class="mt-2 text-xs text-rose-600 dark:text-rose-400">
          {{ customInputError }}
        </p>
      </section>

      <section class="rounded-2xl border border-gray-200/80 bg-gray-50/70 p-5 text-xs leading-6 text-gray-600 dark:border-dark-800 dark:bg-dark-900/50 dark:text-dark-300">
        <h3 class="font-semibold text-gray-800 dark:text-gray-200">{{ t('routeSpeed.tips.title') }}</h3>
        <ul class="mt-2 list-disc space-y-1 pl-4">
          <li>{{ t('routeSpeed.tips.item1') }}</li>
          <li>{{ t('routeSpeed.tips.item2') }}</li>
          <li>{{ t('routeSpeed.tips.item3') }}</li>
        </ul>
      </section>
    </main>
  </div>
</template>

<script setup lang="ts">
import { computed, onBeforeUnmount, onMounted, reactive, ref } from 'vue'
import { useI18n } from 'vue-i18n'
import AppLayout from '@/components/layout/AppLayout.vue'
import LocaleSwitcher from '@/components/common/LocaleSwitcher.vue'
import Icon from '@/components/icons/Icon.vue'
import { useAppStore } from '@/stores/app'
import { useAuthStore } from '@/stores/auth'
import { useClipboard } from '@/composables/useClipboard'
import { sanitizeUrl } from '@/utils/url'
import {
  buildRouteCandidates,
  createIdleProbeResult,
  normalizeEndpointOrigin,
  probeRouteLatency,
  rankRouteResults,
  type RouteCandidate,
  type RouteLatencyGrade,
  type RouteProbeResult,
} from '@/utils/routeSpeedTest'

const { t } = useI18n()
const appStore = useAppStore()
const authStore = useAuthStore()
const { copyToClipboard } = useClipboard()

const isAuthenticated = computed(() => authStore.isAuthenticated)
const isAdmin = computed(() => authStore.isAdmin)
const settings = computed(() => appStore.cachedPublicSettings)
const siteName = computed(() => settings.value?.site_name || 'Sub2API')
const siteLogo = computed(() =>
  sanitizeUrl(settings.value?.site_logo || '', { allowRelative: true, allowDataUrl: true })
)

const isDark = ref(false)
const customCandidates = ref<RouteCandidate[]>([])
const customUrlInput = ref('')
const customInputError = ref('')
const isTestingAll = ref(false)
const copiedKey = ref<string | null>(null)
const resultsById = reactive<Record<string, RouteProbeResult>>({})

let activeController: AbortController | null = null
let copyTimer: number | undefined

const configuredCandidates = computed(() =>
  buildRouteCandidates({
    apiBaseUrl: settings.value?.api_base_url,
    customEndpoints: settings.value?.custom_endpoints,
    currentOrigin: typeof window !== 'undefined' ? window.location.origin : '',
    defaultLabel: t('routeSpeed.defaultEndpointName'),
    currentSiteLabel: t('routeSpeed.currentSiteName'),
  })
)

const allCandidates = computed<RouteCandidate[]>(() => {
  const seen = new Set<string>()
  const merged: RouteCandidate[] = []
  for (const item of [...configuredCandidates.value, ...customCandidates.value]) {
    if (seen.has(item.id)) continue
    seen.add(item.id)
    merged.push(item)
  }
  return merged
})

const ranked = computed(() => rankRouteResults(allCandidates.value, resultsById))

const orderedCandidates = computed(() => {
  const map = new Map(allCandidates.value.map((item) => [item.id, item]))
  return ranked.value.orderedIds
    .map((id) => map.get(id))
    .filter((item): item is RouteCandidate => Boolean(item))
})

const bestCandidate = computed(() => {
  if (!ranked.value.bestId) return null
  return allCandidates.value.find((item) => item.id === ranked.value.bestId) ?? null
})

const bestResult = computed(() => {
  if (!ranked.value.bestId) return null
  return resultsById[ranked.value.bestId] ?? null
})

const reachableCount = computed(
  () =>
    allCandidates.value.filter((item) => {
      const r = resultsById[item.id]
      return r && r.status === 'done' && r.successCount > 0 && r.avgMs !== null
    }).length
)

const hasAnyCompleted = computed(() =>
  allCandidates.value.some((item) => resultsById[item.id]?.status === 'done')
)

const allCompleted = computed(
  () =>
    allCandidates.value.length > 0 &&
    allCandidates.value.every((item) => resultsById[item.id]?.status === 'done')
)

const maxReachableAvgMs = computed(() => {
  let maxVal = 0
  for (const item of allCandidates.value) {
    const avg = resultsById[item.id]?.avgMs
    if (typeof avg === 'number' && avg > maxVal) {
      maxVal = avg
    }
  }
  return Math.max(maxVal, 200)
})

function getResult(id: string): RouteProbeResult {
  return resultsById[id] ?? createIdleProbeResult(id)
}

function latencyBarWidth(avgMs: number | null): number {
  if (avgMs === null) return 0
  return Math.min(100, Math.max(12, Math.round((avgMs / maxReachableAvgMs.value) * 100)))
}

function gradeTextClass(grade: RouteLatencyGrade | null): string {
  switch (grade) {
    case 'excellent':
      return 'text-emerald-600 dark:text-emerald-400'
    case 'good':
      return 'text-sky-600 dark:text-sky-400'
    case 'fair':
      return 'text-amber-600 dark:text-amber-400'
    case 'poor':
    case 'failed':
      return 'text-rose-600 dark:text-rose-400'
    default:
      return 'text-gray-700 dark:text-gray-200'
  }
}

function gradeBadgeClass(grade: RouteLatencyGrade | null): string {
  switch (grade) {
    case 'excellent':
      return 'bg-emerald-100 text-emerald-700 dark:bg-emerald-900/40 dark:text-emerald-300'
    case 'good':
      return 'bg-sky-100 text-sky-700 dark:bg-sky-900/40 dark:text-sky-300'
    case 'fair':
      return 'bg-amber-100 text-amber-700 dark:bg-amber-900/40 dark:text-amber-300'
    default:
      return 'bg-rose-100 text-rose-700 dark:bg-rose-900/40 dark:text-rose-300'
  }
}

function gradeBarClass(grade: RouteLatencyGrade | null): string {
  switch (grade) {
    case 'excellent':
      return 'bg-emerald-500'
    case 'good':
      return 'bg-sky-500'
    case 'fair':
      return 'bg-amber-500'
    default:
      return 'bg-rose-500'
  }
}

function formatProbeError(result: RouteProbeResult): string {
  if (result.errorCode === 'timeout') {
    return t('routeSpeed.errors.timeout')
  }
  if (result.errorCode === 'http_error') {
    return t('routeSpeed.errors.http_error', { status: result.httpStatus ?? 0 })
  }
  return t('routeSpeed.errors.network')
}

async function runSingleTest(candidate: RouteCandidate, signal?: AbortSignal) {
  resultsById[candidate.id] = {
    ...createIdleProbeResult(candidate.id),
    status: 'testing',
  }
  try {
    const result = await probeRouteLatency(candidate, {
      signal,
      onProgress: (progress) => {
        const current = resultsById[candidate.id]
        if (current) {
          current.completed = progress.completed
          current.total = progress.total
        }
      },
    })
    resultsById[candidate.id] = result
  } catch {
    if (!signal?.aborted) {
      resultsById[candidate.id] = {
        ...createIdleProbeResult(candidate.id),
        status: 'done',
        grade: 'failed',
        errorCode: 'network',
        testedAt: Date.now(),
      }
    }
  }
}

async function runAllTests() {
  if (allCandidates.value.length === 0) return
  activeController?.abort()
  const controller = new AbortController()
  activeController = controller
  isTestingAll.value = true

  for (const candidate of allCandidates.value) {
    resultsById[candidate.id] = createIdleProbeResult(candidate.id)
  }

  try {
    // Probe sequentially so routes do not compete for browser sockets or bandwidth.
    for (const candidate of allCandidates.value) {
      if (controller.signal.aborted) break
      await runSingleTest(candidate, controller.signal)
    }
  } finally {
    if (activeController === controller) {
      isTestingAll.value = false
    }
  }
}

async function handleAddCustomEndpoint() {
  customInputError.value = ''
  const norm = normalizeEndpointOrigin(customUrlInput.value)
  if (!norm) {
    customInputError.value = t('routeSpeed.customInput.invalidUrl')
    return
  }
  const key = norm.origin.toLowerCase()
  if (allCandidates.value.some((item) => item.id === key)) {
    customInputError.value = t('routeSpeed.customInput.duplicateUrl')
    return
  }

  const candidate: RouteCandidate = {
    id: key,
    name: `${t('routeSpeed.customEndpointName')} (${norm.origin.replace(/^https?:\/\//i, '')})`,
    description: '',
    origin: norm.origin,
    baseUrl: norm.baseUrl,
    apiV1Url: norm.apiV1Url,
    probeUrl: norm.probeUrl,
    isDefault: false,
    isCurrent:
      typeof window !== 'undefined' &&
      normalizeEndpointOrigin(window.location.origin)?.origin.toLowerCase() === key,
    isCustomInput: true,
  }
  customCandidates.value = [...customCandidates.value, candidate]
  customUrlInput.value = ''
  await runSingleTest(candidate)
}

function removeCustomCandidate(id: string) {
  customCandidates.value = customCandidates.value.filter((item) => item.id !== id)
  delete resultsById[id]
}

async function copyUrl(url: string) {
  const ok = await copyToClipboard(url, t('routeSpeed.actions.copied'))
  if (!ok) return
  copiedKey.value = url
  if (copyTimer !== undefined) {
    window.clearTimeout(copyTimer)
  }
  copyTimer = window.setTimeout(() => {
    if (copiedKey.value === url) {
      copiedKey.value = null
    }
  }, 1800)
}

function toggleTheme() {
  isDark.value = !isDark.value
  document.documentElement.classList.toggle('dark', isDark.value)
  localStorage.setItem('theme', isDark.value ? 'dark' : 'light')
}

onMounted(async () => {
  isDark.value = document.documentElement.classList.contains('dark')
  await appStore.fetchPublicSettings()
  await runAllTests()
})

onBeforeUnmount(() => {
  activeController?.abort()
  if (copyTimer !== undefined) {
    window.clearTimeout(copyTimer)
  }
})
</script>
