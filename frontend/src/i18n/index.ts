import { createI18n } from 'vue-i18n'
import zhCN from './locales/zh-CN.ts'
import ruRU from './locales/ru-RU.ts'
import enUS from './locales/en-US.ts'
import koKR from './locales/ko-KR.ts'

const messages = {
  'zh-CN': zhCN,
  'en-US': enUS,
  'ru-RU': ruRU,
  'ko-KR': koKR
}

// Check URL parameters for locale override
const urlParams = new URLSearchParams(window.location.search)
const urlLocale = urlParams.get('locale')

// Get saved language from localStorage, with English as default
// Also handle migration from Chinese default to English
let savedLocale = localStorage.getItem('locale')
if (!savedLocale || savedLocale === 'zh-CN') {
  savedLocale = 'en-US'
  localStorage.setItem('locale', 'en-US')
}

// URL parameter takes precedence
const finalLocale = urlLocale || savedLocale
if (urlLocale) {
  localStorage.setItem('locale', urlLocale)
}

console.log('i18n initialization with language:', finalLocale)

const i18n = createI18n({
  legacy: false,
  locale: finalLocale,
  fallbackLocale: 'en-US',
  globalInjection: true,
  messages
})

export default i18n