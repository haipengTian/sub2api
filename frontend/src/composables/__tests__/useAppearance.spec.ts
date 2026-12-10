import { beforeEach, describe, expect, it, vi } from 'vitest'

beforeEach(() => {
  localStorage.clear()
  document.documentElement.removeAttribute('data-skin')
  document.documentElement.classList.remove('dark')
  vi.resetModules()
  vi.restoreAllMocks()
})

async function appearance() {
  const module = await import('../useAppearance')
  module.initAppearance()
  return module.useAppearance()
}

describe('appearance preferences', () => {
  it('defaults to contained content and shares a persisted full-width preference', async () => {
    const first = await appearance()
    expect(first.isFullWidth.value).toBe(false)
    first.toggleFullWidth()
    expect(first.isFullWidth.value).toBe(true)
    expect(localStorage.getItem('sub2api-credit-full-width')).toBe('true')
    expect(document.documentElement.dataset.contentWidth).toBe('full')
    const { useAppearance } = await import('../useAppearance')
    expect(useAppearance().isFullWidth.value).toBe(true)
    expect((await appearance()).isFullWidth.value).toBe(true)
    first.toggleFullWidth()
    expect(document.documentElement.dataset.contentWidth).toBe('contained')
  })

  it('restores content width before first paint', async () => {
    const { readFileSync } = await import('node:fs')
    const script = readFileSync('index.html', 'utf8').match(/<script nonce="__CSP_NONCE_VALUE__">([\s\S]*?)<\/script>/)![1]
    localStorage.setItem('sub2api-credit-full-width', 'true')
    new Function(script)()
    expect(document.documentElement.dataset.contentWidth).toBe('full')
    localStorage.setItem('sub2api-credit-full-width', 'invalid')
    expect((await appearance()).isFullWidth.value).toBe(false)
  })

  it('always applies Credit while keeping dark mode independent', async () => {
    localStorage.setItem('theme', 'dark')
    const state = await appearance()
    expect(state.skin.value).toBe('credit')
    expect(document.documentElement.dataset.skin).toBe('credit')
    expect(state.isCredit.value).toBe(true)
    expect(state.isEnhanced.value).toBe(true)
    expect(state.isDark.value).toBe(true)
  })

  it('always applies Credit before first paint regardless of legacy stored skin values', async () => {
    const { readFileSync } = await import('node:fs')
    const html = readFileSync('index.html', 'utf8')
    const script = html.match(/<script nonce="__CSP_NONCE_VALUE__">([\s\S]*?)<\/script>/)![1]
    for (const stored of ['credit', 'classic', 'modern', 'unknown']) {
      localStorage.setItem('sub2api-skin', stored)
      localStorage.setItem('theme', 'dark')
      new Function(script)()
      expect(document.documentElement.dataset.skin).toBe('credit')
      expect(document.documentElement.classList.contains('dark')).toBe(true)
    }
  })

  it('ignores legacy classic, modern, or unknown stored skins during init', async () => {
    for (const stored of ['classic', 'modern', 'unknown']) {
      vi.resetModules()
      localStorage.setItem('sub2api-skin', stored)
      localStorage.setItem('theme', 'light')
      const state = await appearance()
      expect(state.skin.value).toBe('credit')
      expect(document.documentElement.dataset.skin).toBe('credit')
      expect(state.isCredit.value).toBe(true)
      expect(state.isEnhanced.value).toBe(true)
    }
  })

  it('shares dark mode changes across controls on the same page', async () => {
    localStorage.setItem('theme', 'light')
    const first = await appearance()
    const { useAppearance } = await import('../useAppearance')
    const second = useAppearance()
    first.toggleDark()
    expect(second.isDark.value).toBe(true)
    expect(document.documentElement.classList.contains('dark')).toBe(true)
    expect(localStorage.getItem('theme')).toBe('dark')
    expect(second.skin.value).toBe('credit')
  })

  it('still works when browser storage is unavailable', async () => {
    vi.spyOn(Storage.prototype, 'getItem').mockImplementation(() => { throw new Error('blocked') })
    vi.spyOn(Storage.prototype, 'setItem').mockImplementation(() => { throw new Error('blocked') })
    const state = await appearance()
    expect(state.skin.value).toBe('credit')
    expect(() => state.toggleDark()).not.toThrow()
    expect(() => state.toggleFullWidth()).not.toThrow()
  })
})
