<template>
  <div class="login-layout">
    <!-- Dynamic Gradient Background -->
    <div class="gradient-bg">
      <div class="gradient-blob blob-1"></div>
      <div class="gradient-blob blob-2"></div>
      <div class="gradient-blob blob-3"></div>
      <div class="glass-overlay"></div>
    </div>

    <!-- Header - Top Left -->
    <div class="header-logo">
      <span class="logo-text">OLD MONKEY</span>
    </div>

    <!-- Header Links - Top Right -->
    <div class="header-links">
      <div class="header-link" :title="$t('common.info')">
        <svg width="20" height="20" viewBox="0 0 24 24" fill="currentColor">
          <path d="M12 0C5.37 0 0 5.37 0 12c0 5.31 3.435 9.795 8.205 11.385.6.105.825-.255.825-.57 0-.285-.015-1.23-.015-2.235-3.015.555-3.795-.735-4.035-1.41-.135-.345-.72-1.41-1.23-1.695-.42-.225-1.02-.78-.015-.795.945-.015 1.62.87 1.845 1.23 1.08 1.815 2.805 1.305 3.495.99.105-.78.42-1.305.765-1.605-2.67-.3-5.46-1.335-5.46-5.925 0-1.305.465-2.385 1.23-3.225-.12-.3-.54-1.53.12-3.18 0 0 1.005-.315 3.3 1.23.96-.27 1.98-.405 3-.405s2.04.135 3 .405c2.295-1.56 3.3-1.23 3.3-1.23.66 1.65.24 2.88.12 3.18.765.84 1.23 1.905 1.23 3.225 0 4.605-2.805 5.625-5.475 5.925.435.375.81 1.095.81 2.22 0 1.605-.015 2.895-.015 3.3 0 .315.225.69.825.57A12.02 12.02 0 0 0 24 12c0-6.63-5.37-12-12-12z"/>
        </svg>
      </div>
      
      <div class="language-switch">
        <button @click="toggleLanguageMenu" class="header-link glass-btn" :title="languageOptions.find(l => l.value === currentLanguage)?.label">
          <span class="lang-flag-icon">{{ languageOptions.find(l => l.value === currentLanguage)?.flag }}</span>
          <span class="link-text">{{ languageOptions.find(l => l.value === currentLanguage)?.shortLabel }}</span>
          <svg width="12" height="12" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2.5" stroke-linecap="round">
            <polyline points="6 9 12 15 18 9"/>
          </svg>
        </button>
        
        <!-- Language Dropdown -->
        <Transition name="fade">
          <div v-if="showLanguageMenu" class="language-dropdown">
            <div 
              v-for="lang in languageOptions" 
              :key="lang.value"
              @click="selectLanguage(lang.value)"
              class="language-option"
              :class="{ active: currentLanguage === lang.value }"
            >
              <span class="lang-flag">{{ lang.flag }}</span>
              <span class="lang-label">{{ lang.label }}</span>
              <span v-if="currentLanguage === lang.value" class="check-icon">✓</span>
            </div>
          </div>
        </Transition>
      </div>
    </div>

    <!-- Main Content - Centered Card -->
    <div class="main-content">
      <div class="auth-card-container">
        <!-- Login Card -->
        <div class="auth-card glass-card" v-if="!isRegisterMode">
          <div class="card-header">
            <h1 class="welcome-title">{{ $t('auth.login') }}</h1>
            <p class="welcome-subtitle">{{ $t('auth.subtitle') }}</p>
          </div>

          <div class="card-body">
            <t-form
              ref="formRef"
              :data="formData"
              :rules="formRules"
              @submit="handleLogin"
              layout="vertical"
              class="auth-form"
            >
              <t-form-item name="email">
                <t-input
                  v-model="formData.email"
                  :placeholder="$t('auth.emailPlaceholder')"
                  type="email"
                  size="large"
                  :disabled="loading"
                  clearable
                >
                  <template #prefix-icon>
                    <t-icon name="mail" />
                  </template>
                </t-input>
              </t-form-item>

              <t-form-item name="password">
                <t-input
                  v-model="formData.password"
                  :placeholder="$t('auth.passwordPlaceholder')"
                  type="password"
                  size="large"
                  :disabled="loading"
                  @keydown.enter="handleLogin"
                  clearable
                >
                   <template #prefix-icon>
                    <t-icon name="lock-on" />
                  </template>
                </t-input>
              </t-form-item>

              <t-button
                type="submit"
                theme="primary"
                size="large"
                block
                :loading="loading"
                class="submit-button"
              >
                {{ loading ? $t('auth.loggingIn') : $t('auth.login') }}
              </t-button>
            </t-form>

            <div class="card-footer">
              <span class="footer-text">{{ $t('auth.noAccount') }}</span>
              <a href="#" @click.prevent="toggleMode" class="footer-link">
                {{ $t('auth.registerNow') }}
              </a>
            </div>
          </div>
        </div>

        <!-- Register Card -->
        <div class="auth-card glass-card" v-if="isRegisterMode">
          <div class="card-header">
            <h1 class="welcome-title">{{ $t('auth.createAccount') }}</h1>
            <p class="welcome-subtitle">{{ $t('auth.registerSubtitle') }}</p>
          </div>

          <div class="card-body">
            <t-form
              ref="registerFormRef"
              :data="registerData"
              :rules="registerRules"
              @submit="handleRegister"
              layout="vertical"
              class="auth-form"
            >
              <t-form-item name="username">
                <t-input
                  v-model="registerData.username"
                  :placeholder="$t('auth.usernamePlaceholder')"
                  size="large"
                  :disabled="loading"
                >
                  <template #prefix-icon>
                    <t-icon name="user" />
                  </template>
                </t-input>
              </t-form-item>

              <t-form-item name="email">
                <t-input
                  v-model="registerData.email"
                  :placeholder="$t('auth.emailPlaceholder')"
                  type="email"
                  size="large"
                  :disabled="loading"
                >
                  <template #prefix-icon>
                    <t-icon name="mail" />
                  </template>
                </t-input>
              </t-form-item>

              <t-form-item name="password">
                <t-input
                  v-model="registerData.password"
                  :placeholder="$t('auth.passwordPlaceholder')"
                  type="password"
                  size="large"
                  :disabled="loading"
                >
                  <template #prefix-icon>
                    <t-icon name="lock-on" />
                  </template>
                </t-input>
              </t-form-item>

              <t-form-item name="confirmPassword">
                <t-input
                  v-model="registerData.confirmPassword"
                  :placeholder="$t('auth.confirmPasswordPlaceholder')"
                  type="password"
                  size="large"
                  :disabled="loading"
                  @keydown.enter="handleRegister"
                >
                  <template #prefix-icon>
                    <t-icon name="check-circle" />
                  </template>
                </t-input>
              </t-form-item>

              <t-button
                type="submit"
                theme="primary"
                size="large"
                block
                :loading="loading"
                class="submit-button"
              >
                {{ loading ? $t('auth.registering') : $t('auth.register') }}
              </t-button>
            </t-form>

            <div class="card-footer">
              <span class="footer-text">{{ $t('auth.haveAccount') }}</span>
              <a href="#" @click.prevent="toggleMode" class="footer-link">
                {{ $t('auth.backToLogin') }}
              </a>
            </div>
          </div>
        </div>
      </div>
    </div>
  </div>
</template>

<script setup lang="ts">
import { ref, reactive, nextTick, onMounted, onBeforeUnmount, computed } from 'vue'
import { useRouter } from 'vue-router'
import { MessagePlugin } from 'tdesign-vue-next'
import { login, register } from '@/api/auth'
import { useAuthStore } from '@/stores/auth'
import { useI18n } from 'vue-i18n'

const router = useRouter()
const authStore = useAuthStore()
const { t, locale } = useI18n()

// Form references
const formRef = ref()
const registerFormRef = ref()

// State management
const loading = ref(false)
const isRegisterMode = ref(false)
const showLanguageMenu = ref(false)

// Language options
const languageOptions = [
  { value: 'zh-CN', label: '', shortLabel: 'CN', flag: '🇨🇳' },
  { value: 'en-US', label: 'English', shortLabel: 'EN', flag: '🇺🇸' },
  { value: 'ru-RU', label: 'Русский', shortLabel: 'RU', flag: '🇷🇺' },
  { value: 'ko-KR', label: '한국어', shortLabel: 'KR', flag: '🇰🇷' }
]

// Current language computed from i18n
const currentLanguage = computed(() => locale.value)

// Login form data
const formData = reactive<{[key: string]: any}>({
  email: '',
  password: '',
})

// Register form data
const registerData = reactive<{[key: string]: any}>({
  username: '',
  email: '',
  password: '',
  confirmPassword: ''
})

// Login form validation rules
const formRules = computed(() => ({
  email: [
    { required: true, message: t('auth.emailRequired'), type: 'error' },
    { email: true, message: t('auth.emailInvalid'), type: 'error' }
  ],
  password: [
    { required: true, message: t('auth.passwordRequired'), type: 'error' },
    { min: 8, message: t('auth.passwordMinLength'), type: 'error' },
    { max: 32, message: t('auth.passwordMaxLength'), type: 'error' },
  ]
}))

// Register form validation rules
const registerRules = computed(() => ({
  username: [
    { required: true, message: t('auth.usernameRequired'), type: 'error' },
    { min: 2, message: t('auth.usernameMinLength'), type: 'error' },
    { max: 20, message: t('auth.usernameMaxLength'), type: 'error' }
  ],
  email: [
    { required: true, message: t('auth.emailRequired'), type: 'error' },
    { email: true, message: t('auth.emailInvalid'), type: 'error' }
  ],
  password: [
    { required: true, message: t('auth.passwordRequired'), type: 'error' },
    { min: 8, message: t('auth.passwordMinLength'), type: 'error' },
    { max: 32, message: t('auth.passwordMaxLength'), type: 'error' }
  ],
  confirmPassword: [
    { required: true, message: t('auth.confirmPasswordRequired'), type: 'error' },
    {
      validator: (val: string) => val === registerData.password,
      message: t('auth.passwordMismatch'),
      type: 'error'
    }
  ]
}))

// Toggle login/register mode
const toggleMode = () => {
  isRegisterMode.value = !isRegisterMode.value
  // Clear forms
  registerData.username = ''
  registerData.email = ''
  registerData.password = ''
  registerData.confirmPassword = ''
  formData.email = ''
  formData.password = ''
}

// Toggle language menu
const toggleLanguageMenu = () => {
  showLanguageMenu.value = !showLanguageMenu.value
}

// Select language
const selectLanguage = (lang: string) => {
  locale.value = lang
  localStorage.setItem('locale', lang)
  showLanguageMenu.value = false
  MessagePlugin.success(t('language.languageSaved'))
}

// Close language menu when clicking outside
const handleClickOutside = (event: MouseEvent) => {
  const target = event.target as HTMLElement
  if (!target.closest('.language-switch')) {
    showLanguageMenu.value = false
  }
}

// Add click outside listener
onMounted(() => {
  document.addEventListener('click', handleClickOutside)
  
  // Force English locale if not already set by user (optional, reusing existing logic)
  if (!localStorage.getItem('locale')) {
    locale.value = 'en-US'
    localStorage.setItem('locale', 'en-US')
  }
  
  if (authStore.isLoggedIn) {
    router.replace('/platform/tenant/knowledge-bases')
  }
})

onBeforeUnmount(() => {
  document.removeEventListener('click', handleClickOutside)
})

// Handle login
const handleLogin = async () => {
  try {
    const valid = await formRef.value?.validate()
    if (!valid) return

    loading.value = true
    
    const response = await login({
      email: formData.email,
      password: formData.password,
    })

    if (response.success) {
      if (response.user && response.tenant && response.token) {
          authStore.setUser({
            id: response.user.id || '',
            username: response.user.username || '',
            email: response.user.email || '',
            avatar: response.user.avatar,
            tenant_id: String(response.tenant.id) || '',
            can_access_all_tenants: response.user.can_access_all_tenants || false,
            created_at: response.user.created_at || new Date().toISOString(),
            updated_at: response.user.updated_at || new Date().toISOString()
          })
          authStore.setToken(response.token)
          if (response.refresh_token) {
            authStore.setRefreshToken(response.refresh_token)
          }
          authStore.setTenant({
            id: String(response.tenant.id) || '',
            name: response.tenant.name || '',
            api_key: response.tenant.api_key || '',
            owner_id: response.user.id || '',
            created_at: response.tenant.created_at || new Date().toISOString(),
            updated_at: response.tenant.updated_at || new Date().toISOString()
          })
        }
      
      MessagePlugin.success(t('auth.loginSuccess'))
      await nextTick()
      router.replace('/platform/knowledge-bases')
    } else {
      MessagePlugin.error(response.message || t('auth.loginError'))
    }
  } catch (error: any) {
    console.error('Login error:', error)
    MessagePlugin.error(error.message || t('auth.loginErrorRetry'))
  } finally {
    loading.value = false
  }
}

// Handle registration
const handleRegister = async () => {
  try {
    const valid = await registerFormRef.value?.validate()
    if (!valid) return

    loading.value = true
    
    const response = await register({
      username: registerData.username,
      email: registerData.email,
      password: registerData.password
    })

    if (response.success) {
      MessagePlugin.success(t('auth.registerSuccess'))
      isRegisterMode.value = false
      formData.email = registerData.email
      // Clear register form
      registerData.username = ''
      registerData.email = ''
      registerData.password = ''
      registerData.confirmPassword = ''
    } else {
      MessagePlugin.error(response.message || t('auth.registerFailed'))
    }
  } catch (error: any) {
    console.error('Registration error:', error)
    MessagePlugin.error(error.message || t('auth.registerError'))
  } finally {
    loading.value = false
  }
}
</script>

<style lang="less" scoped>
// Variables
@primary-color: #6366f1;
@primary-hover: #4f46e5;
@bg-dark: #0f172a;
@glass-bg: rgba(255, 255, 255, 0.08);
@glass-border: rgba(255, 255, 255, 0.1);
@glass-shadow: 0 8px 32px 0 rgba(0, 0, 0, 0.36);

.login-layout {
  display: flex;
  width: 100%;
  min-height: 100vh;
  position: relative;
  overflow: hidden;
  background-color: @bg-dark;
  font-family: 'Inter', system-ui, -apple-system, sans-serif;
}

// Animated Dynamic Background
.gradient-bg {
  position: absolute;
  top: 0;
  left: 0;
  width: 100%;
  height: 100%;
  z-index: 0;
  overflow: hidden;
  background: radial-gradient(circle at center, #1e1b4b 0%, #000000 100%);
}

.gradient-blob {
  position: absolute;
  border-radius: 50%;
  filter: blur(80px);
  opacity: 0.6;
  animation: float 20s infinite ease-in-out;

  &.blob-1 {
    width: 600px;
    height: 600px;
    background: #4f46e5; // Indigo
    top: -100px;
    left: -100px;
    animation-delay: 0s;
  }

  &.blob-2 {
    width: 500px;
    height: 500px;
    background: #7c3aed; // Violet
    bottom: -100px;
    right: -100px;
    animation-delay: -5s;
    animation-direction: reverse;
  }

  &.blob-3 {
    width: 400px;
    height: 400px;
    background: #0ea5e9; // Sky blue
    top: 40%;
    left: 40%;
    transform: translate(-50%, -50%);
    animation: float 15s infinite ease-in-out reverse;
    opacity: 0.4;
  }
}

.glass-overlay {
  position: absolute;
  inset: 0;
  background: rgba(15, 23, 42, 0.4); // Dark overlay to ensure text contrast
  backdrop-filter: blur(60px); // Heavy blur for premium smooth look
  z-index: 1;
}

@keyframes float {
  0% { transform: translate(0, 0) rotate(0deg); }
  33% { transform: translate(30px, -50px) rotate(10deg); }
  66% { transform: translate(-20px, 20px) rotate(-5deg); }
  100% { transform: translate(0, 0) rotate(0deg); }
}

// Header Styles
.header-logo {
  position: absolute;
  top: 32px;
  left: 40px;
  z-index: 20;

  .logo-text {
    font-size: 24px;
    font-weight: 700;
    color: #ffffff;
    letter-spacing: -0.5px;
    text-shadow: 0 2px 10px rgba(0, 0, 0, 0.2);
    font-family: 'Outfit', 'Inter', sans-serif;
  }
}

.header-links {
  position: absolute;
  top: 32px;
  right: 40px;
  display: flex;
  align-items: center;
  gap: 16px;
  z-index: 20;

  .header-link {
    display: flex;
    align-items: center;
    gap: 8px;
    color: rgba(255, 255, 255, 0.8);
    cursor: pointer;
    padding: 8px 12px;
    border-radius: 8px;
    transition: all 0.2s ease;
    background: rgba(255, 255, 255, 0.05);
    border: 1px solid rgba(255, 255, 255, 0.1);

    &:hover {
      background: rgba(255, 255, 255, 0.15);
      color: #ffffff;
      border-color: rgba(255, 255, 255, 0.2);
    }

    .link-text {
      font-size: 14px;
      font-weight: 500;
    }
  }
}

// Main Content
.main-content {
  position: relative;
  z-index: 10;
  width: 100%;
  display: flex;
  align-items: center;
  justify-content: center;
  padding: 20px;
}

.auth-card-container {
  width: 100%;
  max-width: 440px;
}

.glass-card {
  background: rgba(30, 41, 59, 0.7); // Darker glass
  backdrop-filter: blur(20px);
  border: 1px solid rgba(255, 255, 255, 0.08);
  border-radius: 16px;
  box-shadow: 
    0 4px 6px -1px rgba(0, 0, 0, 0.1), 
    0 2px 4px -1px rgba(0, 0, 0, 0.06),
    0 20px 25px -5px rgba(0, 0, 0, 0.1), 
    0 8px 10px -6px rgba(0, 0, 0, 0.1),
    inset 0 0 20px rgba(255, 255, 255, 0.02);
  padding: 40px;
  transition: transform 0.3s ease, box-shadow 0.3s ease;

  &:hover {
    box-shadow: 
      0 20px 25px -5px rgba(0, 0, 0, 0.2), 
      0 8px 10px -6px rgba(0, 0, 0, 0.2),
      0 0 0 1px rgba(255, 255, 255, 0.1);
  }
}

.card-header {
  text-align: center;
  margin-bottom: 32px;

  .welcome-title {
    font-size: 28px;
    font-weight: 700;
    color: #ffffff;
    margin: 0 0 8px 0;
    letter-spacing: -0.5px;
  }

  .welcome-subtitle {
    font-size: 14px;
    color: rgba(255, 255, 255, 0.6);
    margin: 0;
  }
}

// Form Customization
:deep(.t-input) {
  background: rgba(0, 0, 0, 0.2) !important;
  border-color: rgba(255, 255, 255, 0.1) !important;
  color: #ffffff !important;
  border-radius: 8px !important;
  transition: all 0.2s;
  
  &:hover {
    border-color: rgba(255, 255, 255, 0.2) !important;
    background: rgba(0, 0, 0, 0.25) !important;
  }

  &.t-is-focused {
    border-color: @primary-color !important;
    box-shadow: 0 0 0 2px rgba(99, 102, 241, 0.2) !important;
    background: rgba(0, 0, 0, 0.3) !important;
  }

  .t-input__inner {
    color: #ffffff !important;
    &::placeholder {
      color: rgba(255, 255, 255, 0.3);
    }
  }
  
  .t-icon {
    color: rgba(255, 255, 255, 0.5);
  }
}

:deep(.t-form-item__label) {
  display: none; // Hide labels for minimal look
}

.submit-button {
  margin-top: 8px;
  height: 48px;
  border-radius: 8px;
  font-size: 16px;
  font-weight: 600;
  background: linear-gradient(135deg, @primary-color 0%, #4338ca 100%);
  border: none;
  transition: transform 0.1s ease, box-shadow 0.2s ease;

  &:hover {
    transform: translateY(-1px);
    box-shadow: 0 4px 12px rgba(99, 102, 241, 0.4);
    background: linear-gradient(135deg, lighten(@primary-color, 5%) 0%, lighten(#4338ca, 5%) 100%);
  }

  &:active {
    transform: translateY(0);
  }
}

.card-footer {
  margin-top: 24px;
  text-align: center;
  font-size: 14px;

  .footer-text {
    color: rgba(255, 255, 255, 0.5);
    margin-right: 6px;
  }

  .footer-link {
    color: @primary-color;
    text-decoration: none;
    font-weight: 500;
    transition: color 0.2s;

    &:hover {
      color: lighten(@primary-color, 10%);
      text-decoration: underline;
    }
  }
}

// Fade transition for language menu
.fade-enter-active,
.fade-leave-active {
  transition: opacity 0.2s ease;
}

.fade-enter-from,
.fade-leave-to {
  opacity: 0;
}

// Language Dropdown
.language-dropdown {
  position: absolute;
  top: 100%;
  right: 0;
  margin-top: 8px;
  background: rgba(30, 41, 59, 0.95);
  backdrop-filter: blur(10px);
  border: 1px solid rgba(255, 255, 255, 0.1);
  border-radius: 8px;
  padding: 4px;
  min-width: 140px;
  box-shadow: 0 10px 15px -3px rgba(0, 0, 0, 0.2);
  z-index: 30;

  .language-option {
    display: flex;
    align-items: center;
    gap: 8px;
    padding: 8px 12px;
    color: rgba(255, 255, 255, 0.8);
    cursor: pointer;
    border-radius: 6px;
    font-size: 14px;
    transition: background 0.2s;

    &:hover {
      background: rgba(255, 255, 255, 0.1);
      color: #ffffff;
    }

    &.active {
      background: rgba(99, 102, 241, 0.2); // Primary color tint
      color: @primary-color;
    }

    .check-icon {
      margin-left: auto;
      font-size: 12px;
    }
  }
}
</style>
