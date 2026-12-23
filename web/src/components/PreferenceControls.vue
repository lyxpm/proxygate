<template>
  <div class="preference-controls">
    <el-dropdown trigger="click" @command="onThemeCommand">
      <el-button
        text
        circle
        class="header-icon-button"
        :title="$t('切换主题')"
        :aria-label="$t('切换主题')"
      >
        <el-icon :size="18">
          <Sunny v-if="preferences.themeMode === 'light'" />
          <Moon v-else-if="preferences.themeMode === 'dark'" />
          <Monitor v-else />
        </el-icon>
      </el-button>
      <template #dropdown>
        <el-dropdown-menu>
          <el-dropdown-item command="light">
            <el-icon v-if="preferences.themeMode === 'light'"><Check /></el-icon>
            {{ $t('浅色') }}
          </el-dropdown-item>
          <el-dropdown-item command="dark">
            <el-icon v-if="preferences.themeMode === 'dark'"><Check /></el-icon>
            {{ $t('深色') }}
          </el-dropdown-item>
          <el-dropdown-item command="system">
            <el-icon v-if="preferences.themeMode === 'system'"><Check /></el-icon>
            {{ $t('跟随系统') }}
          </el-dropdown-item>
        </el-dropdown-menu>
      </template>
    </el-dropdown>
    <el-dropdown trigger="click" @command="onLocaleCommand">
      <el-button text class="locale-button" :title="$t('切换语言')" :aria-label="$t('切换语言')">
        <span>{{ preferences.locale === 'en-US' ? 'EN' : '中文' }}</span>
        <el-icon><ArrowDown /></el-icon>
      </el-button>
      <template #dropdown>
        <el-dropdown-menu>
          <el-dropdown-item command="zh-CN">
            <el-icon v-if="preferences.locale === 'zh-CN'"><Check /></el-icon>
            {{ $t('中文') }}
          </el-dropdown-item>
          <el-dropdown-item command="en-US">
            <el-icon v-if="preferences.locale === 'en-US'"><Check /></el-icon>
            English
          </el-dropdown-item>
        </el-dropdown-menu>
      </template>
    </el-dropdown>
  </div>
</template>

<script setup lang="ts">
import { ArrowDown, Check, Monitor, Moon, Sunny } from '@element-plus/icons-vue'
import { usePreferencesStore, type ThemeMode } from '@/stores/preferences'
import type { Locale } from '@/i18n'

const preferences = usePreferencesStore()

function onThemeCommand(command: string) {
  preferences.setTheme(command as ThemeMode)
}

function onLocaleCommand(command: string) {
  preferences.setAppLocale(command as Locale)
}
</script>
