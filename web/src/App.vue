<template>
  <el-config-provider :locale="elementLocale">
    <router-view />
  </el-config-provider>
</template>

<script setup lang="ts">
import { computed, watch } from 'vue'
import { useRoute } from 'vue-router'
import zhCn from 'element-plus/es/locale/lang/zh-cn'
import en from 'element-plus/es/locale/lang/en'
import { locale, t } from '@/i18n'

const route = useRoute()
const elementLocale = computed(() => (locale.value === 'en-US' ? en : zhCn))

watch(
  [locale, () => route.meta.title],
  () => {
    const title = route.meta.title ? t(route.meta.title as string) : ''
    document.title = title ? `${title} · ProxyGate` : 'ProxyGate'
  },
  { immediate: true },
)
</script>
