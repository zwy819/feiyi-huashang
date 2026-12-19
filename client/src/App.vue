<template>
  <ConfigProvider :scroll-body="!hasStableScrollbarGutter">
    <div v-if="appError" class="grid min-h-screen place-items-center bg-mogao-leadwhite-100 px-6">
      <section role="alert" class="card-mogao max-w-md p-6 text-center">
        <h1 class="font-serif text-xl font-bold text-mogao-lapis-800">页面暂时无法显示</h1>
        <p class="mt-2 text-sm text-mogao-ochre-600">可以重新加载当前页面，继续浏览馆藏。</p>
        <button type="button" class="btn-mogao-primary mt-5 text-sm" @click="reloadAfterError">重新加载</button>
      </section>
    </div>
    <router-view v-else v-slot="{ Component }">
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

function reloadAfterError(): void {
  appError.value = null;
  window.location.reload();
}
</script>
