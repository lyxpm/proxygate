import { computed, ref, watch } from 'vue'
import { defineStore } from 'pinia'
import { locale, setLocale, type Locale } from '@/i18n'

export type ThemeMode = 'light' | 'dark' | 'system'
export type RefreshMode = 'manual' | '5' | '10' | '20' | '30'

export const REFRESH_MODES: RefreshMode[] = ['manual', '5', '10', '20', '30']
export const THEME_MODES: ThemeMode[] = ['light', 'dark', 'system']

const KEYS = {
  theme: 'pg.ui.theme',
  locale: 'pg.ui.locale',
  refresh: 'pg.dashboard.refreshMode',
  sidebar: 'pg.ui.sidebarCollapsed',
} as const

function read(key: string): string | null {
  try {
    return window.localStorage.getItem(key)
  } catch {
    return null
  }
}

function write(key: string, value: string) {
  try {
    window.localStorage.setItem(key, value)
  } catch {
    // Preferences remain usable for this page lifetime in private/blocked storage.
  }
}

function validTheme(value: string | null): ThemeMode {
  return value === 'dark' || value === 'system' || value === 'light' ? value : 'light'
}

function validLocale(value: string | null): Locale {
  return value === 'en-US' ? 'en-US' : 'zh-CN'
}

function validRefresh(value: string | null): RefreshMode {
  return REFRESH_MODES.includes(value as RefreshMode) ? (value as RefreshMode) : 'manual'
}

export const usePreferencesStore = defineStore('preferences', () => {
  const themeMode = ref<ThemeMode>(validTheme(read(KEYS.theme)))
  const dashboardRefreshMode = ref<RefreshMode>(validRefresh(read(KEYS.refresh)))
  const sidebarCollapsed = ref(read(KEYS.sidebar) === '1')
  const media = window.matchMedia('(prefers-color-scheme: dark)')
  const systemDark = ref(media.matches)

  const resolvedTheme = computed<'light' | 'dark'>(() =>
    themeMode.value === 'system' ? (systemDark.value ? 'dark' : 'light') : themeMode.value,
  )

  function applyTheme() {
    const root = document.documentElement
    root.dataset.theme = resolvedTheme.value
    root.classList.toggle('dark', resolvedTheme.value === 'dark')
    root.style.colorScheme = resolvedTheme.value
    document.querySelector('meta[name="theme-color"]')?.setAttribute('content', resolvedTheme.value === 'dark' ? '#0b1220' : '#f4f6fb')
  }

  function setTheme(value: ThemeMode) {
    if (!THEME_MODES.includes(value)) return
    themeMode.value = value
    write(KEYS.theme, value)
  }

  function setAppLocale(value: Locale) {
    setLocale(validLocale(value))
    write(KEYS.locale, locale.value)
  }

  function setDashboardRefresh(value: RefreshMode) {
    if (!REFRESH_MODES.includes(value)) return
    dashboardRefreshMode.value = value
    write(KEYS.refresh, value)
  }

  function setSidebarCollapsed(value: boolean) {
    sidebarCollapsed.value = value
    write(KEYS.sidebar, value ? '1' : '0')
  }

  function toggleSidebar() {
    setSidebarCollapsed(!sidebarCollapsed.value)
  }

  media.addEventListener('change', (event) => {
    systemDark.value = event.matches
  })

  setLocale(validLocale(read(KEYS.locale)))
  watch([themeMode, resolvedTheme], applyTheme, { immediate: true })
  watch(locale, () => {
    // Keep the HTML language attribute in sync with every locale change.
    document.documentElement.lang = locale.value
  }, { immediate: true })

  return {
    themeMode,
    resolvedTheme,
    locale,
    dashboardRefreshMode,
    sidebarCollapsed,
    setTheme,
    setAppLocale,
    setDashboardRefresh,
    setSidebarCollapsed,
    toggleSidebar,
  }
})
