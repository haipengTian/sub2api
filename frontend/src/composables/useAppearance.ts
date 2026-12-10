import { computed, readonly, ref } from 'vue'

export type Skin = 'credit'
const skin = ref<Skin>('credit')
const dark = ref(false)
const fullWidth = ref(false)
let observer: MutationObserver | undefined

function read(key: string): string | null {
  try { return localStorage.getItem(key) } catch { return null }
}

function save(key: string, value: string) {
  try { localStorage.setItem(key, value) } catch { /* Preferences remain usable without storage. */ }
}

/** Runs before mount; always applies the Credit × CDK skin and restores light/dark & width preferences. */
export function initAppearance() {
  skin.value = 'credit'
  fullWidth.value = read('sub2api-credit-full-width') === 'true'
  document.documentElement.dataset.contentWidth = fullWidth.value ? 'full' : 'contained'
  const theme = read('theme')
  dark.value = theme === 'dark' || (!theme && window.matchMedia('(prefers-color-scheme: dark)').matches)
  document.documentElement.dataset.skin = 'credit'
  document.documentElement.classList.toggle('dark', dark.value)
  // Older upstream pages also change the root class directly. Keep all controls in sync.
  observer?.disconnect()
  observer = new MutationObserver(() => {
    dark.value = document.documentElement.classList.contains('dark')
  })
  observer.observe(document.documentElement, { attributes: true, attributeFilter: ['class'] })
}

export function useAppearance() {
  function toggleFullWidth() {
    fullWidth.value = !fullWidth.value
    document.documentElement.dataset.contentWidth = fullWidth.value ? 'full' : 'contained'
    save('sub2api-credit-full-width', String(fullWidth.value))
  }
  function toggleDark() {
    dark.value = !document.documentElement.classList.contains('dark')
    document.documentElement.classList.toggle('dark', dark.value)
    save('theme', dark.value ? 'dark' : 'light')
  }
  return {
    skin: readonly(skin),
    isCredit: computed(() => true),
    isEnhanced: computed(() => true),
    isDark: readonly(dark),
    toggleDark,
    isFullWidth: readonly(fullWidth),
    toggleFullWidth,
  }
}
