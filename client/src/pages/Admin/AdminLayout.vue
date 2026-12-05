<template>
  <div class="min-h-screen bg-mogao-leadwhite-500 lg:grid lg:grid-cols-[15rem_minmax(0,1fr)]">
    <aside class="sticky top-0 hidden h-dvh flex-col overflow-y-auto bg-mogao-lapis-900 text-white lg:flex">
      <RouterLink to="/admin" class="block border-b border-white/10 px-6 py-6 font-serif text-xl font-semibold tracking-wide focus-visible:outline focus-visible:outline-mogao-gold-400">
        <span class="text-mogao-gold-300">非遗华裳</span>
        <span class="mt-1 block font-sans text-xs font-medium tracking-normal text-white/70">后台管理</span>
      </RouterLink>
      <AdminNav />
    </aside>

    <div class="min-w-0">
      <header class="sticky top-0 z-30 flex min-h-16 items-center justify-between gap-3 border-b border-mogao-ochre-200 bg-mogao-leadwhite-50 px-4 sm:px-6 lg:px-8">
        <div class="flex min-w-0 items-center gap-3">
          <button
            type="button"
            class="inline-flex h-10 items-center gap-2 rounded-lg border border-mogao-ochre-300 bg-white px-3 text-sm font-medium text-mogao-lapis-800 hover:bg-mogao-ochre-50 focus-visible:outline focus-visible:outline-mogao-gold-500 lg:hidden"
            aria-haspopup="dialog"
            :aria-expanded="navigationOpen"
            @click="navigationOpen = true"
          >
            <AppIcon name="menu" class="text-base" /> 菜单
          </button>
          <span class="truncate text-sm font-semibold text-mogao-lapis-800">{{ currentSection }}</span>
        </div>
        <RouterLink to="/" class="shrink-0 rounded px-2 py-2 text-sm text-mogao-lapis-700 hover:text-mogao-cinnabar focus-visible:outline focus-visible:outline-mogao-gold-500">
          返回前台<AppIcon name="external" class="ml-1" />
        </RouterLink>
      </header>

      <main class="mx-auto min-w-0 max-w-screen-2xl px-4 py-5 sm:px-6 sm:py-7 lg:px-8" aria-label="后台内容">
        <RouterView v-slot="{ Component, route: sectionRoute }">
          <PageTransition>
            <component :is="Component" :key="sectionRoute.name" />
          </PageTransition>
        </RouterView>
      </main>
    </div>

    <AppSheet
      :open="navigationOpen"
      title="后台导航"
      content-class="absolute inset-y-0 left-0 flex w-[min(18rem,calc(100vw-2.5rem))] flex-col overflow-y-auto bg-mogao-lapis-900 text-white shadow-2xl"
      @close="navigationOpen = false"
    >
      <header class="flex items-center justify-between gap-3 border-b border-white/10 px-5 py-4">
        <span class="font-serif text-lg font-semibold text-mogao-gold-300">非遗华裳后台</span>
        <button
          type="button"
          aria-label="关闭后台导航"
          class="h-10 w-10 rounded-lg text-white/80 hover:bg-white/10 hover:text-white focus-visible:outline focus-visible:outline-mogao-gold-400"
          @click="navigationOpen = false"
        >
          <AppIcon name="close" class="text-xl" />
        </button>
      </header>
      <AdminNav @navigate="navigationOpen = false" />
    </AppSheet>
  </div>
</template>

<script setup lang="ts">
import AppIcon from "@/components/Common/AppIcon.vue";
import { computed, ref, watch } from "vue";
import { RouterLink, RouterView, useRoute } from "vue-router";
import AppSheet from "@/components/Common/AppSheet.vue";
import PageTransition from "@/components/Layout/PageTransition.vue";
import AdminNav from "./AdminNav.vue";
import { adminSections, isAdminSection } from "./adminSections";

const route = useRoute();
const navigationOpen = ref(false);
const currentSection = computed(() => adminSections.find(section => isAdminSection(route.path, section.to))?.label);

watch(() => route.fullPath, () => {
  navigationOpen.value = false;
});
</script>
