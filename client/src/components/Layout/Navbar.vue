<template>
  <header class="museum masthead sticky top-0 z-50 flex items-center justify-between">
    <RouterLink to="/" class="brand whitespace-nowrap">
      <img src="/logo.webp" alt="" class="rounded-full mix-blend-multiply" />
      非遗华裳
    </RouterLink>
    <nav class="main-links flex items-center" aria-label="主导航">
      <RouterLink
        v-for="item in primaryLinks"
        :key="item.to"
        :to="item.to"
        :class="{ current: item.current }"
      >
        {{ item.label }}
      </RouterLink>
      <RouterLink v-if="user?.role === 'admin'" to="/admin" :class="{ current: route.meta.requiresAdmin }">
        管理
      </RouterLink>
    </nav>
    <div class="utilities flex items-center">
      <PopoverRoot v-model:open="searchOpen">
        <PopoverTrigger class="circle" aria-label="搜索馆藏">
          <AppIcon name="search" class="text-[21px]" />
        </PopoverTrigger>
        <PopoverContent align="end" :side-offset="10" :collision-padding="16">
          <form class="popover flex items-center gap-3" role="search" @submit.prevent="searchCatalog">
            <input
              v-model.trim="query"
              type="search"
              aria-label="搜索馆藏"
              placeholder="搜索服饰、民族或工艺"
              class="min-w-0 flex-1 border-b border-current bg-transparent p-2"
            />
            <button type="submit" class="px-2">搜索</button>
          </form>
        </PopoverContent>
      </PopoverRoot>
      <button
        v-if="!route.meta.requiresAdmin"
        type="button"
        class="guide"
        :aria-label="route.name === 'Home' ? '打开织语 AI 导览' : '织语导览'"
        @click="openGuide"
      >
        <AppIcon name="headphones" class="text-lg" />
        <span>织语导览</span>
      </button>
      <div class="account flex items-center">
        <template v-if="user">
          <span class="truncate" :title="user.username">{{ user.username }}</span>
          <button type="button" @click="signOut">退出</button>
        </template>
        <RouterLink v-else to="/login">登录</RouterLink>
      </div>
    </div>
  </header>
</template>

<script setup lang="ts">
import { computed, ref, watch } from "vue";
import { useRoute, useRouter } from "vue-router";
import { PopoverContent, PopoverRoot, PopoverTrigger } from "reka-ui";
import AppIcon from "@/components/Common/AppIcon.vue";
import { useAuth } from "@/composables";
import { useAiChat } from "@/composables/useAiChat";

const route = useRoute();
const primaryLinks = computed(() => [
  { to: "/", label: "首页特展" },
  { to: "/explore", label: "馆藏图录", current: route.name === "Detail" },
  { to: "/compare", label: "工艺对照" },
  { to: "/statistics", label: "地理分布" },
  { to: "/quiz", label: "华裳问答" },
  { to: "/favorites", label: "我的收藏" },
  { to: "/my-submissions", label: "我的投稿", current: route.name === "Submit" },
]);
const searchOpen = ref(false);
const query = ref("");
const router = useRouter();
const { user, logout } = useAuth();
const ai = useAiChat();

watch(searchOpen, open => {
  if (open) query.value = typeof route.query.search === "string" ? route.query.search : "";
});

watch(() => route.fullPath, () => {
  searchOpen.value = false;
});

function openGuide() {
  ai.open(route.name === "Home" ? ai.homeExhibit.value : undefined);
}

function searchCatalog() {
  searchOpen.value = false;
  void router.push({ path: "/explore", query: { search: query.value || undefined } });
}

function signOut() {
  logout();
  void router.push("/login");
}
</script>

<style scoped>
.masthead {
  height: var(--masthead-height);
  padding: 0 var(--gutter);
  border-bottom: 1px solid var(--divider);
}

.masthead .brand {
  gap: 10px;
  font: 700 25px/1.2 var(--serif);
  letter-spacing: .08em;
}

.brand img { width: 44px; height: 44px; }
.main-links { height: 100%; gap: clamp(16px, 4vw - 32px, 44px); }
.main-links a { position: relative; height: 100%; white-space: nowrap; }
.masthead nav :is([aria-current], .current) { color: var(--red-ink); font-weight: 600; }
.main-links :is([aria-current], .current)::after {
  content: "";
  position: absolute;
  bottom: 10px;
  left: calc(50% - 3px);
  width: 6px;
  height: 6px;
  background: currentColor;
  transform: rotate(45deg);
}

.utilities { gap: 14px; min-width: 0; font-size: 14px; white-space: nowrap; }
.account { gap: 8px; min-width: 0; }
.account span { max-width: 6em; color: var(--secondary); }
.guide {
  padding: 0 18px;
  border: 1px solid var(--divider);
  border-radius: 22px;
}

.guide:hover { border-color: currentColor; }
.popover {
  padding: 12px;
  border: 1px solid var(--divider);
  border-radius: 4px;
  background: var(--paper);
  box-shadow: 0 10px 24px rgb(0 0 0 / 12%);
  max-width: calc(100vw - 32px);
  max-height: var(--reka-popover-content-available-height);
  overflow-y: auto;
}

form.popover { width: min(328px, 100vw - 40px); }

@media (max-width: 1200px) {
  .masthead { padding: 0 24px; font-size: 14px; }
  .masthead .brand { font-size: 22px; gap: 6px; }
  .brand img { width: 38px; height: 38px; }
  .utilities { gap: 8px; }
  .main-links { gap: 14px; }
  .guide { padding: 0 12px; }
}

@media (max-width: 1024px) {
  .masthead { flex-wrap: wrap; }
  .masthead .brand, .utilities { height: 60px; }
  .main-links {
    order: 1;
    width: 100%;
    height: 44px;
    justify-content: space-between;
    gap: 0;
  }
  .main-links :is([aria-current], .current)::after { bottom: 3px; width: 5px; height: 5px; }
}

@media (max-width: 600px) {
  .masthead { padding: 0 12px; }
  .masthead .brand { font-size: 20px; gap: 4px; }
  .brand img { width: 32px; height: 32px; }
  .masthead .brand, .utilities { height: 56px; }
  .main-links { height: 80px; flex-wrap: wrap; justify-content: center; }
  .main-links a { height: 40px; flex-basis: 25%; }
  .utilities { flex: 1; justify-content: flex-end; gap: 6px; font-size: 13px; }
  .masthead .guide { padding: 0 6px; border: none; gap: 4px; }
  .account { gap: 6px; }
}

@media (max-width: 399px) {
  .masthead .brand { font-size: 18px; }
  .utilities { gap: 2px; }
  .guide svg { display: none; }
}
</style>
