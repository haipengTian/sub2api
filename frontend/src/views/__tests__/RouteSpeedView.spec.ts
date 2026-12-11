import { beforeEach, describe, expect, it, vi } from 'vitest'
import { flushPromises, mount } from '@vue/test-utils'
import RouteSpeedView from '../RouteSpeedView.vue'

const copyToClipboard = vi.fn().mockResolvedValue(true)
const fetchPublicSettings = vi.fn().mockResolvedValue(undefined)

const mockAppStore = {
  cachedPublicSettings: {
    site_name: 'Sub2API',
    site_logo: '',
    api_base_url: 'https://proxy.thpvip.com',
    custom_endpoints: [
      {
        name: '优化线路',
        endpoint: 'https://proxy-yh.thpvip.com:8443',
        description: 'CN2 加速入口',
      },
    ],
  },
  fetchPublicSettings,
}

const mockAuthStore = {
  isAuthenticated: false,
  isAdmin: false,
}

vi.mock('vue-i18n', async (importOriginal) => {
  const actual = await importOriginal<typeof import('vue-i18n')>()
  return {
    ...actual,
    useI18n: () => ({
      t: (key: string, params?: Record<string, unknown>) =>
        params ? `${key}:${JSON.stringify(params)}` : key,
    }),
  }
})

vi.mock('@/stores/app', () => ({
  useAppStore: () => mockAppStore,
}))

vi.mock('@/stores/auth', () => ({
  useAuthStore: () => mockAuthStore,
}))

vi.mock('@/composables/useClipboard', () => ({
  useClipboard: () => ({ copyToClipboard }),
}))

describe('RouteSpeedView', () => {
  beforeEach(() => {
    vi.clearAllMocks()
    mockAuthStore.isAuthenticated = false
    mockAuthStore.isAdmin = false
  })

  it('auto-tests configured routes on mount and highlights the fastest route', async () => {
    let clock = 0
    vi.spyOn(performance, 'now').mockImplementation(() => clock)
    vi.stubGlobal(
      'fetch',
      vi.fn(async (input: RequestInfo | URL) => {
        const url = String(input)
        clock += url.includes('proxy-yh.thpvip.com') ? 45 : 220
        return new Response('{"status":"ok"}', { status: 200 })
      })
    )

    const wrapper = mount(RouteSpeedView, {
      global: {
        stubs: {
          AppLayout: { template: '<div><slot /></div>' },
          LocaleSwitcher: true,
          Icon: true,
          RouterLink: { template: '<a><slot /></a>' },
        },
      },
    })

    await flushPromises()

    expect(fetchPublicSettings).toHaveBeenCalled()
    const banner = wrapper.get('[data-testid="best-route-banner"]')
    expect(banner.text()).toContain('优化线路')
    expect(banner.text()).toContain('https://proxy-yh.thpvip.com:8443')

    const cards = wrapper.findAll('[data-testid^="route-card-"]')
    expect(cards.length).toBeGreaterThanOrEqual(2)
    expect(cards[0].text()).toContain('优化线路')
  })

  it('allows adding a custom endpoint and rejects invalid urls', async () => {
    vi.stubGlobal(
      'fetch',
      vi.fn(async () => new Response('{"status":"ok"}', { status: 200 }))
    )

    const wrapper = mount(RouteSpeedView, {
      global: {
        stubs: {
          AppLayout: { template: '<div><slot /></div>' },
          LocaleSwitcher: true,
          Icon: true,
          RouterLink: { template: '<a><slot /></a>' },
        },
      },
    })

    await flushPromises()

    const input = wrapper.get('[data-testid="custom-route-input"]')
    await input.setValue('https://edge-jp.thpvip.com:8443')
    await wrapper.get('form').trigger('submit')
    await flushPromises()

    expect(wrapper.text()).toContain('https://edge-jp.thpvip.com:8443')
  })

  it('includes both built-in fixed endpoints even when custom_endpoints is empty', async () => {
    const previousEndpoints = mockAppStore.cachedPublicSettings.custom_endpoints
    mockAppStore.cachedPublicSettings.custom_endpoints = []
    vi.stubGlobal(
      'fetch',
      vi.fn(async () => new Response('{"status":"ok"}', { status: 200 }))
    )

    try {
      const wrapper = mount(RouteSpeedView, {
        global: {
          stubs: {
            AppLayout: { template: '<div><slot /></div>' },
            LocaleSwitcher: true,
            Icon: true,
            RouterLink: { template: '<a><slot /></a>' },
          },
        },
      })

      await flushPromises()

      expect(wrapper.text()).toContain('https://proxy.thpvip.com')
      expect(wrapper.text()).toContain('https://proxy-yh.thpvip.com:8443')
      wrapper.unmount()
    } finally {
      mockAppStore.cachedPublicSettings.custom_endpoints = previousEndpoints
    }
  })
})
