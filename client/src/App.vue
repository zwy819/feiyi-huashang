<template>
  <ConfigProvider :scroll-body="!hasStableScrollbarGutter">
    <router-view v-slot="{ Component }">
      <PageTransition>
        <component :is="Component" />
      </PageTransition>
    </router-view>
  </ConfigProvider>
</template>

<script setup lang="ts">
import { onErrorCaptured, ref, type Ref } from 'vue'
import { ConfigProvider } from "reka-ui";
import PageTransition from "@/components/Layout/PageTransition.vue";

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
