<template>
  <div class="page-container">
    <div class="mb-8 flex flex-wrap items-center justify-between gap-4">
      <div>
        <h1 class="font-serif text-3xl font-bold text-mogao-lapis-800">我的收藏</h1>
        <p v-if="!loading && !loadFailed" class="mt-2 text-sm text-mogao-ochre-600">
          共收藏 {{ favorites.length }} 件非遗服饰
        </p>
      </div>
      <router-link v-if="favorites.length > 0" to="/report" class="btn-mogao-primary text-sm">
        导出报告
      </router-link>
    </div>

    <!-- 加载中 -->
    <div v-if="loading" class="grid gap-6 sm:grid-cols-2 lg:grid-cols-3">
      <Skeleton type="card" :count="3" />
    </div>

    <EmptyState
      v-else-if="loadFailed"
      title="暂时无法加载收藏"
      :action="{ label: '重新加载', onClick: fetchFavorites }"
    />

    <EmptyState
      v-else-if="favorites.length === 0"
      icon="heart"
      title="收藏夹为空"
      description="浏览服饰库，收藏感兴趣的非遗服饰"
      :action="{ label: '去浏览', to: '/explore' }"
    />

    <!-- 收藏列表 -->
    <TransitionGroup v-else name="fade-list" tag="div" class="grid gap-6 sm:grid-cols-2 lg:grid-cols-3">
      <article
        v-for="fav in favorites"
        :key="fav.id || fav.garment_id"
        class="card-mogao min-w-0 overflow-hidden"
      >
        <div class="relative aspect-[4/3] overflow-hidden bg-mogao-ochre-100">
          <ModelViewer
            v-if="previewId === fav.garment_id"
            :model-path="favoriteModelPath(fav)"
            :show-background-picker="false"
            class="absolute inset-0 !h-full !rounded-none"
          >
            <template #fallback>
              <GarmentCover
                :name="fav.garment_name || '馆藏服饰'"
                :image="fav.garment_image_url"
                contain
                class="h-full"
              />
            </template>
          </ModelViewer>
          <RouterLink v-else :to="`/detail/${fav.garment_id}`" class="block h-full">
            <GarmentCover
              :name="fav.garment_name || '馆藏服饰'"
              :image="fav.garment_image_url"
              contain
              class="h-full"
            />
          </RouterLink>
        </div>
        <div class="flex min-w-0 flex-col gap-3 p-4">
          <RouterLink
            :to="`/detail/${fav.garment_id}`"
            class="font-serif text-lg font-semibold text-mogao-lapis-800 hover:underline"
          >
            {{ fav.garment_name || "馆藏服饰" }}
          </RouterLink>
          <p class="text-sm text-mogao-ochre-700">
            {{
              [dynastyLabel(fav.garment_dynasty), fav.garment_ethnic, fav.garment_province, fav.garment_craft]
                .filter(Boolean)
                .join(" · ")
            }}
          </p>
          <div class="flex flex-wrap items-center gap-3 border-t border-mogao-ochre-100 pt-3">
            <button
              v-if="favoriteModelPath(fav)"
              type="button"
              class="btn-mogao-secondary text-xs"
              :aria-expanded="previewId === fav.garment_id"
              @click="previewId = previewId === fav.garment_id ? null : fav.garment_id"
            >
              {{ previewId === fav.garment_id ? "关闭 3D" : "查看 3D" }}
            </button>
            <button
              type="button"
              @click="handleRemove(fav.garment_id)"
              :disabled="removing !== null"
              class="ml-auto text-xs text-mogao-cinnabar-700 hover:underline disabled:opacity-50"
              :aria-label="`移除收藏：${fav.garment_name || '馆藏服饰'}`"
            >
              {{ removing === fav.garment_id ? "移除中…" : "移除收藏" }}
            </button>
          </div>
        </div>
      </article>
    </TransitionGroup>
  </div>
</template>

<script setup lang="ts">
import { defineAsyncComponent, ref, onMounted, type Ref } from "vue";
import { favoriteAPI } from '@/services/api'
import GarmentCover from "@/components/Common/GarmentCover.vue";
import EmptyState from '@/components/Common/EmptyState.vue'
import Skeleton from '@/components/Common/Skeleton.vue'
import type { FavoriteItem } from '@/types/favorite'
import type { ApiResponse } from '@/types/api'
import { favoriteModelPath } from "@/utils/favorite";

const favorites: Ref<FavoriteItem[]> = ref([])
const loading: Ref<boolean> = ref(true)
const removing: Ref<number | null> = ref(null)
const loadFailed = ref(false);
const previewId = ref<number | null>(null);
const ModelViewer = defineAsyncComponent(() => import("@/components/3D/ModelViewer.vue"));

// "清"→"清代"；"现代/古代"这类已含"代"的原样保留
function dynastyLabel(dynasty?: string): string {
  if (!dynasty) return ''
  return dynasty.endsWith('代') ? dynasty : `${dynasty}代`
}

async function fetchFavorites(): Promise<void> {
  loading.value = true
  loadFailed.value = false;
  try {
    const result = await favoriteAPI.list()
    const data = result as ApiResponse<{ favorites: FavoriteItem[] }> | { favorites: FavoriteItem[] }
    favorites.value = (data as ApiResponse<{ favorites: FavoriteItem[] }>).data?.favorites
      || (data as { favorites: FavoriteItem[] }).favorites
      || []
  } catch {
    loadFailed.value = true;
  } finally {
    loading.value = false
  }
}

async function handleRemove(garmentId: number | undefined): Promise<void> {
  if (!garmentId || removing.value !== null) return
  removing.value = garmentId
  try {
    await favoriteAPI.remove(garmentId)
    if (previewId.value === garmentId) previewId.value = null;
    favorites.value = favorites.value.filter((f) => Number(f.garment_id) !== Number(garmentId))
  } catch {
    console.error('移除收藏失败')
  } finally {
    removing.value = null
  }
}

onMounted(fetchFavorites)
</script>

<style scoped>
.fade-list-enter-active,
.fade-list-leave-active {
  transition: all 0.3s ease;
}
.fade-list-enter-from {
  opacity: 0;
  transform: scale(0.9);
}
.fade-list-leave-to {
  opacity: 0;
  transform: scale(0.9);
}
</style>
