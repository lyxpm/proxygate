<template>
  <div class="site-ranking">
    <template v-if="items.length">
      <div class="site-ranking-head" aria-hidden="true">
        <span>{{ $t('站点') }}</span>
        <span>{{ $t('请求') }}</span>
        <span>{{ $t('入站') }}</span>
        <span>{{ $t('出站') }}</span>
      </div>
      <div
        v-for="row in items.slice(0, limit)"
        :key="row.site_code"
        class="site-ranking-row"
        role="button"
        tabindex="0"
        @click="openSite(row)"
        @keydown.enter="openSite(row)"
        @keydown.space.prevent="openSite(row)"
      >
        <span class="ranking-site" :title="row.site_name">{{ row.site_name }}</span>
        <span class="ranking-value">{{ formatNumber(row.requests) }}</span>
        <span class="ranking-traffic">{{ formatBytes(row.inbound_bytes) }}</span>
        <span class="ranking-traffic">{{ formatBytes(row.outbound_bytes) }}</span>
      </div>
    </template>
    <div v-else class="empty site-ranking-empty">{{ $t('所选时间范围内暂无站点流量') }}</div>
  </div>
</template>

<script setup lang="ts">
import { useRouter } from 'vue-router'
import { formatBytes, formatNumber } from '@/api/client'
import type { SiteTrafficStat } from '@/api/types'

withDefaults(defineProps<{ items: SiteTrafficStat[]; limit?: number }>(), { limit: 10 })

const router = useRouter()
function openSite(row: SiteTrafficStat) {
  router.push({ path: '/statistics', query: { site_code: row.site_code } })
}
</script>
