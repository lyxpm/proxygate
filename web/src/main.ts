import { createApp } from 'vue'
import { createPinia } from 'pinia'
import ElementPlus from 'element-plus'
import 'element-plus/dist/index.css'
import 'element-plus/theme-chalk/dark/css-vars.css'
import App from './App.vue'
import router from './router'
import { t } from './i18n'
import { usePreferencesStore } from './stores/preferences'
import './style.css'

const app = createApp(App)
const pinia = createPinia()
app.use(pinia)
// Initialise theme and locale before the first view is mounted.
usePreferencesStore(pinia)
app.use(router)
app.use(ElementPlus)
app.config.globalProperties.$t = t
app.mount('#app')
