// Naive UI's theme, from the same palette as src/styles/base.css, and light/dark mode following the
// device (with a manual override saved in this browser). The console and the virtual house are
// always dark: they're control-room screens, and LEDs read best on dark.
import { darkTheme, type GlobalThemeOverrides } from 'naive-ui'
import { computed, ref, watchEffect } from 'vue'

export type ThemeChoice = 'system' | 'light' | 'dark'

const KEY = 'hearth.theme'
const stored = (() => {
  try {
    return (localStorage.getItem(KEY) as ThemeChoice | null) ?? 'system'
  } catch {
    return 'system'
  }
})()

export const themeChoice = ref<ThemeChoice>(stored)
/** Set by pages that are always dark (console, virtual house). */
export const forceDark = ref(false)
const systemDark = ref(window.matchMedia?.('(prefers-color-scheme: dark)').matches ?? false)
window.matchMedia?.('(prefers-color-scheme: dark)').addEventListener('change', (e) => (systemDark.value = e.matches))

export const isDark = computed(
  () => forceDark.value || (themeChoice.value === 'system' ? systemDark.value : themeChoice.value === 'dark'),
)

watchEffect(() => {
  document.documentElement.dataset.theme = isDark.value ? 'dark' : 'light'
  try {
    localStorage.setItem(KEY, themeChoice.value)
  } catch {
    /* private browsing: the choice just isn't remembered */
  }
})

export const naiveTheme = computed(() => (isDark.value ? darkTheme : null))

export const themeOverrides = computed<GlobalThemeOverrides>(() => {
  const dark = isDark.value
  const primary = dark ? '#f59e0b' : '#b45309'
  const hover = dark ? '#fbbf24' : '#c2610f'
  return {
    common: {
      fontFamily: "ui-sans-serif, system-ui, -apple-system, 'Segoe UI', Roboto, 'Helvetica Neue', Arial, sans-serif",
      primaryColor: primary,
      primaryColorHover: hover,
      primaryColorPressed: primary,
      primaryColorSuppl: hover,
      bodyColor: dark ? '#14120f' : '#f7f5f1',
      cardColor: dark ? '#1d1a16' : '#ffffff',
      modalColor: dark ? '#1d1a16' : '#ffffff',
      popoverColor: dark ? '#26221d' : '#ffffff',
      borderRadius: '8px',
      borderRadiusSmall: '6px',
      fontSize: '15px',
      fontSizeMedium: '15px',
      heightMedium: '36px',
      errorColor: dark ? '#f87171' : '#b91c1c',
      warningColor: dark ? '#fbbf24' : '#b45309',
      successColor: dark ? '#4ade80' : '#15803d',
    },
    Card: { borderRadius: '10px' },
  }
})
