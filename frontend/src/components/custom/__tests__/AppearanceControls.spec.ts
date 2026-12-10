import { mount } from '@vue/test-utils'
import { beforeEach, describe, expect, it } from 'vitest'
import { createI18n } from 'vue-i18n'
import AppearanceControls from '../AppearanceControls.vue'
import { initAppearance } from '@/composables/useAppearance'

const i18n = createI18n({ legacy: false, locale: 'en', messages: { en: {
  nav: { lightMode: () => 'Light mode', darkMode: () => 'Dark mode' },
} } })
const global = { plugins: [i18n], stubs: { teleport: true } }

beforeEach(() => {
  localStorage.clear()
  localStorage.setItem('theme', 'light')
  initAppearance()
})

describe('appearance controls', () => {
  it('toggles color mode without exposing a skin switcher', async () => {
    const wrapper = mount(AppearanceControls, { global })
    expect(document.documentElement.dataset.skin).toBe('credit')
    expect(wrapper.findAll('button')).toHaveLength(1)
    expect(wrapper.find('.appearance-skin-select').exists()).toBe(false)
    await wrapper.get('[aria-label="Dark mode"]').trigger('click')
    expect(document.documentElement.classList.contains('dark')).toBe(true)
    expect(wrapper.get('button').attributes('aria-label')).toBe('Light mode')
    wrapper.unmount()
  })
  it('keeps the icon-only color toggle labelled when the sidebar is collapsed', () => {
    const wrapper = mount(AppearanceControls, { props: { collapsed: true, stacked: true }, global })
    expect(wrapper.findAll('button').map(button => button.attributes('aria-label'))).toEqual(['Dark mode'])
    expect(wrapper.text().trim()).toBe('')
    wrapper.unmount()
  })
})
