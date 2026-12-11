import { describe, expect, it, vi } from 'vitest'
import { mount } from '@vue/test-utils'
import PlazaModelCardGrid from '../PlazaModelCardGrid.vue'
import PlazaModelDetailModal from '../PlazaModelDetailModal.vue'
import PlazaGroupSection from '../PlazaGroupSection.vue'
import type { ModelPlazaGroup, PlazaModel } from '@/api/modelPlaza'

const { copyToClipboard } = vi.hoisted(() => ({
  copyToClipboard: vi.fn().mockResolvedValue(true)
}))

vi.mock('@/composables/useClipboard', () => ({
  useClipboard: () => ({ copyToClipboard })
}))

vi.mock('@/stores/app', () => ({
  useAppStore: () => ({ cachedPublicSettings: null })
}))

vi.mock('@/stores/auth', () => ({
  useAuthStore: () => ({ isAuthenticated: true })
}))

vi.mock('vue-i18n', async () => {
  const actual = await vi.importActual<typeof import('vue-i18n')>('vue-i18n')
  return {
    ...actual,
    useI18n: () => ({
      t: (key: string, params?: Record<string, unknown>) =>
        params ? `${key}:${JSON.stringify(params)}` : key
    })
  }
})

function makeModel(overrides: Partial<PlazaModel> = {}): PlazaModel {
  return {
    name: 'claude-sonnet-4-6',
    platform: 'anthropic',
    pricing: {
      billing_mode: 'token',
      input_price: 3e-6,
      output_price: 1.5e-5,
      cache_write_price: 3.75e-6,
      cache_read_price: 3e-7,
      image_input_price: null,
      image_output_price: null,
      per_request_price: null,
      intervals: []
    },
    official_pricing: {
      input_price: 3e-6,
      output_price: 1.5e-5,
      cache_write_price: 3.75e-6,
      cache_read_price: 3e-7
    },
    ...overrides
  }
}

function makeGroup(overrides: Partial<ModelPlazaGroup> = {}): ModelPlazaGroup {
  return {
    id: 1,
    name: 'Claude Pro',
    description: 'Discounted Claude pool',
    platform: 'anthropic',
    subscription_type: 'standard',
    rate_multiplier: 0.7,
    peak_rate_enabled: false,
    peak_start: '',
    peak_end: '',
    peak_rate_multiplier: 1,
    is_exclusive: false,
    image_rate_independent: false,
    image_rate_multiplier: 1,
    video_rate_independent: false,
    video_rate_multiplier: 1,
    long_context_pricing_enabled: true,
    models: [makeModel()],
    ...overrides
  }
}

describe('PlazaModelCardGrid', () => {
  it('renders discounted paid price, savings badge, official strikethrough, and emits inspect', async () => {
    const model = makeModel()
    const wrapper = mount(PlazaModelCardGrid, {
      props: {
        models: [model],
        rateMultiplier: 0.7
      },
      global: {
        stubs: { Icon: true }
      }
    })

    expect(wrapper.text()).toContain('claude-sonnet-4-6')
    expect(wrapper.text()).toContain('$2.10')
    expect(wrapper.text()).toContain('$10.50')
    expect(wrapper.text()).toContain('$3.00')
    expect(wrapper.text()).toContain('modelPlaza.summary.savePercent:{"percent":30}')

    await wrapper.get('article').trigger('click')
    expect(wrapper.emitted('inspect')?.[0]).toEqual([model])

    copyToClipboard.mockClear()
    const copyBtn = wrapper.get('button[aria-label^="modelPlaza.table.copyModelId"]')
    await copyBtn.trigger('click')
    expect(copyToClipboard).toHaveBeenCalledWith('claude-sonnet-4-6')
    wrapper.unmount()
  })

  it('renders image pricing cards cleanly', () => {
    const imageModel = makeModel({
      name: 'gpt-image-1',
      platform: 'openai',
      pricing: {
        billing_mode: 'image',
        input_price: null,
        output_price: null,
        cache_write_price: null,
        cache_read_price: null,
        image_input_price: null,
        image_output_price: null,
        per_request_price: 0.04,
        intervals: []
      },
      official_pricing: null
    })
    const wrapper = mount(PlazaModelCardGrid, {
      props: {
        models: [imageModel],
        rateMultiplier: 0.5,
        imageRateIndependent: true,
        imageRateMultiplier: 1
      },
      global: {
        stubs: { Icon: true }
      }
    })

    expect(wrapper.text()).toContain('$0.04')
    expect(wrapper.text()).toContain('modelPlaza.table.perImage')
    wrapper.unmount()
  })
})

describe('PlazaGroupSection cards mode & collapse', () => {
  it('renders PlazaModelCardGrid when viewMode is cards and toggles collapse', async () => {
    const g = makeGroup()
    const wrapper = mount(PlazaGroupSection, {
      props: {
        group: g,
        viewMode: 'cards',
        canCreateKey: true
      },
      global: {
        stubs: {
          GroupBadge: true,
          Icon: true,
          RouterLink: true,
          PlazaModelCardGrid: true,
          PlazaModelPricingTable: true
        }
      }
    })

    expect(wrapper.findComponent(PlazaModelCardGrid).exists()).toBe(true)
    expect(wrapper.text()).toContain('modelPlaza.summary.savePercent:{"percent":30}')

    const toggleBtn = wrapper.get('button.plaza-group-toggle')
    expect(toggleBtn.attributes('aria-expanded')).toBe('true')
    await toggleBtn.trigger('click')
    expect(toggleBtn.attributes('aria-expanded')).toBe('false')
    wrapper.unmount()
  })
})

describe('PlazaModelDetailModal', () => {
  it('renders right-side drawer with pricing breakdown and switches quick-connect tabs', async () => {
    const model = makeModel({ name: 'gpt-5.4', platform: 'openai' })
    const group = makeGroup({ name: 'OpenAI Fast', platform: 'openai', rate_multiplier: 0.8, models: [model] })

    const wrapper = mount(PlazaModelDetailModal, {
      props: { model, group },
      global: {
        stubs: {
          Teleport: true,
          Icon: true,
          PlatformIcon: true,
          RouterLink: true
        }
      }
    })

    expect(wrapper.find('aside.plaza-drawer-panel').exists()).toBe(true)
    expect(wrapper.text()).toContain('$2.40')
    expect(wrapper.text()).toContain('$12.00')
    expect(wrapper.find('pre').text()).toContain('gpt-5.4')
    expect(wrapper.find('pre').text()).toContain('/v1/chat/completions')

    const tabs = wrapper.findAll('button[role="tab"]')
    await tabs[1].trigger('click')
    expect(wrapper.find('pre').text()).toContain('import OpenAI from "openai"')

    await tabs[2].trigger('click')
    expect(wrapper.find('pre').text()).toContain('import Anthropic from "@anthropic-ai/sdk"')
    wrapper.unmount()
  })
})
