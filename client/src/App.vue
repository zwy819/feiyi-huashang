<template>
  <ConfigProvider :scroll-body="!hasStableScrollbarGutter">
    <router-view v-slot="{ Component }">
      <transition name="page" @before-leave="element => element.setAttribute('inert', '')">
        <component :is="Component" />
      </transition>
    </router-view>
  </ConfigProvider>
</template>

<script setup lang="ts">
import { onErrorCaptured, ref, type Ref } from 'vue'
import { ConfigProvider } from "reka-ui";

// 支持 scrollbar-gutter 时，CSS 负责保留滚动条宽度。
const hasStableScrollbarGutter = CSS.supports("scrollbar-gutter", "stable");

interface AppError {
  error: unknown
  info: string
}

const appError: Ref<AppError | null> = ref(null)

onErrorCaptured((err: unknown, _instance: unknown, info: string) => {
  console.error('[App ErrorBoundary]', err, info)
  appError.value = { error: err, info }
  return false
})
</script>
