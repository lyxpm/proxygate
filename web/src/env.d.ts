/// <reference types="vite/client" />

import type { t } from '@/i18n'

declare module 'vue' {
  interface ComponentCustomProperties {
    $t: typeof t
  }
}

declare module 'vue-router' {
  interface RouteMeta {
    public?: boolean
    title?: string
  }
}
