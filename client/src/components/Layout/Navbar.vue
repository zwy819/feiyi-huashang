<template>
  <header
    ref="header"
    class="sticky top-0 z-50 bg-white/95 backdrop-blur-sm border-b border-mogao-ochre-200"
    @keydown.esc="dismissMenu"
    @focusout="closeOnFocusOut"
  >
    <div class="max-w-7xl mx-auto px-4 sm:px-6 lg:px-8">
      <div class="flex items-center justify-between h-16">
        <!-- Logo -->
        <router-link
          to="/"
          @click="mobileOpen = false"
          class="flex items-center gap-2 font-serif text-xl font-bold text-mogao-cinnabar hover:text-mogao-cinnabar-600 transition-colors"
        >
          <img
            src="/logo.webp"
            alt="非遗华裳"
            class="h-10 w-auto object-contain"
          />
          <span>非遗华裳</span>
        </router-link>

        <!-- 桌面导航 -->
        <nav class="hidden lg:flex items-center gap-1 whitespace-nowrap">
          <router-link
            v-for="item in navItems"
            :key="item.to"
            :to="item.to"
            class="px-2 xl:px-4 py-2 rounded-mogao text-sm font-medium transition-colors duration-200"
            active-class=""
            :class="$route.path === item.to
              ? 'bg-mogao-cinnabar text-white shadow-mogao'
              : 'text-mogao-lapis-700 hover:bg-mogao-ochre-50 hover:text-mogao-cinnabar'"
          >
            {{ item.label }}
          </router-link>

          <!-- AI 导览入口 -->
          <button
            class="ml-1 inline-flex items-center gap-1.5 px-3 py-2 rounded-mogao text-sm font-medium text-mogao-cinnabar bg-mogao-cinnabar-50 hover:bg-mogao-cinnabar-100 transition-colors"
            @click="ai.open()"
          >
            <span class="font-serif">织</span>
            AI 导览
          </button>

          <!-- 管理入口（仅管理员可见） -->
          <router-link
            v-if="isAdmin"
            to="/admin"
            class="px-2 xl:px-4 py-2 rounded-mogao text-sm font-medium transition-colors duration-200"
            :class="$route.path.startsWith('/admin')
              ? 'bg-mogao-cinnabar text-white shadow-mogao'
              : 'text-mogao-ochre-600 hover:bg-mogao-ochre-50 hover:text-mogao-cinnabar'"
          >
            管理
          </router-link>

          <!-- 分隔线 -->
          <span class="mx-2 w-px h-5 bg-mogao-ochre-300" />

          <!-- 用户区域 -->
          <div v-if="user" class="flex items-center gap-2 pl-1">
            <span class="max-w-16 truncate text-sm text-mogao-lapis-600 font-medium xl:max-w-36" :title="user.username">
              {{ user.username }}
            </span>
            <button
              @click="handleLogout"
              class="px-3 py-1.5 text-xs border border-mogao-ochre-300 text-mogao-ochre-600 rounded-mogao hover:bg-mogao-ochre-50 transition-colors"
            >
              退出
            </button>
          </div>
          <router-link v-else to="/login" class="px-3 py-1.5 text-xs border border-mogao-ochre-300 text-mogao-ochre-600 rounded-mogao hover:bg-mogao-ochre-50 transition-colors">
            登录
          </router-link>
        </nav>

        <!-- 移动端汉堡按钮 -->
        <button
          ref="menuButton"
          class="lg:hidden p-2 rounded-mogao text-mogao-lapis-700 hover:bg-mogao-ochre-50"
          @click="mobileOpen = !mobileOpen"
          aria-label="切换菜单"
          :aria-expanded="mobileOpen"
          aria-controls="mobile-nav"
        >
          <svg class="w-6 h-6" fill="none" stroke="currentColor" viewBox="0 0 24 24">
            <path v-if="mobileOpen" stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M6 18L18 6M6 6l12 12" />
            <path v-else stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M4 6h16M4 12h16M4 18h16" />
          </svg>
        </button>
      </div>
    </div>

    <!-- 移动端菜单 -->
    <Transition name="slide">
      <nav
        v-show="mobileOpen"
        id="mobile-nav"
        :inert="!mobileOpen"
        class="absolute inset-x-0 top-full max-h-[calc(100dvh-4rem)] overflow-y-auto overscroll-contain border-t border-mogao-ochre-200 bg-white shadow-mogao lg:hidden"
      >
        <div class="px-4 py-3 space-y-1">
          <router-link
            v-for="item in mobileItems"
            :key="item.to"
            :to="item.to"
            @click="mobileOpen = false"
            class="block px-4 py-2.5 rounded-mogao text-sm font-medium transition"
            :class="$route.path === item.to
              ? 'bg-mogao-cinnabar text-white'
              : 'text-mogao-lapis-700 hover:bg-mogao-ochre-50'"
          >
            {{ item.label }}
          </router-link>

          <button
            class="mt-2 w-full flex items-center gap-2 px-4 py-2.5 rounded-mogao text-sm font-medium text-mogao-cinnabar bg-mogao-cinnabar-50"
            @click="dismissMenu(); ai.open()"
          >
            <span class="font-serif">织</span>
            AI 导览
          </button>

          <!-- 移动端用户区域 -->
          <div class="border-t border-mogao-ochre-200 pt-2 mt-2">
            <div class="flex items-center justify-between gap-2 px-4 py-2">
              <span v-if="user" class="min-w-0 truncate text-sm text-mogao-lapis-600 font-medium">
                {{ user.username }}
              </span>
              <button
                v-if="user"
                @click="handleLogout()"
                class="shrink-0 px-3 py-1.5 text-xs border border-mogao-ochre-300 text-mogao-ochre-600 rounded-mogao hover:bg-mogao-ochre-50 transition-colors"
              >
                退出
              </button>
              <router-link
                v-else
                to="/login"
                @click="mobileOpen = false"
                class="px-3 py-1.5 text-xs border border-mogao-ochre-300 text-mogao-ochre-600 rounded-mogao hover:bg-mogao-ochre-50 transition-colors"
              >
                登录
              </router-link>
            </div>
          </div>
        </div>
      </nav>
    </Transition>
  </header>
</template>

<script setup lang="ts">
import { ref, computed, watch } from "vue";
import { useRouter, type Router } from 'vue-router'
import { useAuth } from '@/composables'
import { useAiChat } from '@/composables/useAiChat'
import type { User } from '@/types/user'

interface NavItem {
  to: string
  label: string
}

const navItems: NavItem[] = [
  { to: '/',          label: '每日一服' },
  { to: '/explore',   label: '服饰浏览' },
  { to: '/statistics',label: '地理分布' },
  { to: '/quiz',      label: '华裳问答' },
  { to: '/favorites', label: '我的收藏' },
  { to: '/submit',          label: '上传投稿' },
  { to: '/my-submissions', label: '我的投稿' },
]

// Check admin status from stored user
const isAdmin = computed(() => {
  if (!user.value || !('role' in user.value)) return false
  return (user.value as User).role === 'admin'
})

const mobileItems = computed(() => isAdmin.value ? [...navItems, { to: "/admin", label: "管理" }] : navItems);
const header = ref<HTMLElement | null>(null);
const menuButton = ref<HTMLButtonElement | null>(null);
const mobileOpen = ref(false);
const { user, logout } = useAuth()
const ai = useAiChat()
const router: Router = useRouter()

function dismissMenu() {
  if (!mobileOpen.value) return;
  mobileOpen.value = false;
  menuButton.value?.focus({ preventScroll: true });
}

function closeOnFocusOut(event: FocusEvent) {
  if (event.relatedTarget instanceof Node && !header.value?.contains(event.relatedTarget)) {
    mobileOpen.value = false;
  }
}

watch(mobileOpen, (open, _, onCleanup) => {
  if (!open) return;
  const desktop = window.matchMedia("(min-width: 1024px)");
  const close = () => { mobileOpen.value = false; };
  const closeOutside = (event: PointerEvent) => {
    if (event.target instanceof Node && !header.value?.contains(event.target)) close();
  };
  document.addEventListener("pointerdown", closeOutside);
  desktop.addEventListener("change", close);
  onCleanup(() => {
    document.removeEventListener("pointerdown", closeOutside);
    desktop.removeEventListener("change", close);
  });
});

function handleLogout(): void {
  logout()
  mobileOpen.value = false
  router.push('/login')
}
</script>

<style scoped>
.slide-enter-active {
  transition: transform 180ms ease-out, opacity 180ms ease-out;
}
.slide-leave-active {
  transition: transform 140ms ease-in, opacity 140ms ease-in;
}
.slide-enter-from,
.slide-leave-to {
  transform: translateY(-6px);
  opacity: 0;
}
</style>
