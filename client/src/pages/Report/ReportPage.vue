<template>
  <div class="page-container">
    <div class="mb-8">
      <h1 class="font-serif text-3xl font-bold text-mogao-lapis-800">导出报告</h1>
      <p class="mt-2 text-sm text-mogao-ochre-600">把收藏整理成带图片和馆藏说明的 PDF 图册</p>
    </div>

    <!-- 加载中 -->
    <div v-if="loading" class="animate-pulse space-y-3">
      <div v-for="i in 3" :key="i" class="h-16 bg-mogao-ochre-100 rounded-lg" />
    </div>

    <EmptyState
      v-else-if="loadError"
      icon="warning"
      title="收藏加载失败"
      description="暂时无法读取收藏清单，请重试"
      :action="{ label: '重新加载', onClick: loadFavorites }"
    />

    <!-- 无收藏 -->
    <EmptyState
      v-else-if="favorites.length === 0"
      icon="catalog"
      title="暂无收藏"
      description="请先收藏非遗服饰后再生成报告"
      :action="{ label: '去浏览', to: '/explore' }"
    />

    <!-- 报告预览 -->
    <div v-else class="space-y-6">
      <!-- 收藏清单 -->
      <div class="card-mogao p-6">
        <h3 class="font-serif text-lg font-semibold text-mogao-lapis-800 mb-4">
          报告内容预览（共 {{ favorites.length }} 件）
        </h3>
        <div class="grid gap-3 md:grid-cols-2">
          <div
            v-for="fav in favorites"
            :key="fav.id || fav.garment_id"
            class="flex min-w-0 items-center gap-4 rounded-lg bg-mogao-ochre-50 p-3"
          >
            <GarmentCover :name="fav.garment_name || '馆藏服饰'" :image="fav.garment_image_url" contain class="aspect-square w-24 shrink-0 rounded" />
            <div class="flex-1">
              <p class="font-medium text-mogao-lapis-700">{{ fav.garment_name }}</p>
              <p class="text-xs text-mogao-ochre-500">
                {{ [dynastyLabel(fav.garment_dynasty), fav.garment_ethnic, fav.garment_craft, fav.garment_province].filter(Boolean).join(" · ") }}
              </p>
            </div>
          </div>
        </div>
      </div>

      <!-- 报告说明 -->
      <div class="card-mogao p-6">
        <h3 class="font-serif text-lg font-semibold text-mogao-lapis-800 mb-3">报告说明</h3>
        <ul class="text-sm text-mogao-lapis-600 space-y-2 list-disc list-inside">
          <li>报告格式：PDF（含封面与每件服饰的专属页面）</li>
          <li>包含内容：馆藏封面或三维预览、服饰档案及文化寓意</li>
          <li>生成日期：{{ formatDate(new Date().toISOString()) }}</li>
        </ul>
      </div>

      <!-- 生成按钮 -->
      <div class="text-center">
        <button
          @click="handleGenerate"
          :disabled="generating"
          class="btn-mogao-primary text-lg px-10 py-3 disabled:opacity-60"
        >
          <span v-if="generating" class="flex items-center gap-2">
            <span class="w-4 h-4 border-2 border-white border-t-transparent rounded-full animate-spin" />
            生成中...
          </span>
          <span v-else>生成并下载 PDF 报告</span>
        </button>
        <p v-if="renderProgress" role="status" class="mt-3 text-sm text-mogao-ochre-600">{{ renderProgress }}</p>
        <p v-if="generationError" role="alert" class="mt-3 text-sm text-mogao-cinnabar-700">{{ generationError }}</p>
        <p v-if="generated" class="mt-3 text-sm text-mogao-malachite-600">
          报告已生成，若未自动下载请检查浏览器下载设置
        </p>
      </div>

      <!-- 在线预览 -->
      <div v-if="previewUrl" class="card-mogao p-4">
        <div class="flex items-center justify-between mb-3 px-2">
          <h3 class="font-serif text-lg font-semibold text-mogao-lapis-800">报告预览</h3>
          <a :href="previewUrl" download="非遗服饰收藏报告.pdf" class="btn-mogao-primary text-sm">
            下载 PDF
          </a>
        </div>
        <iframe :src="previewUrl" title="收藏图册 PDF 预览" class="w-full h-[720px] border border-mogao-ochre-200 rounded" />
      </div>
    </div>
  </div>
</template>

<script setup lang="ts">
import { ref, onMounted, onBeforeUnmount, type Ref } from 'vue'
import * as THREE from 'three'
import { disposeModel, loadModel } from "@/components/3D/ModelLoader";
import { reportAPI, favoriteAPI } from '@/services/api'
import EmptyState from '@/components/Common/EmptyState.vue'
import GarmentCover from "@/components/Common/GarmentCover.vue";
import { favoriteModelPath } from "@/utils/favorite";
import { formatDate } from '@/utils'
import type { ApiResponse } from '@/types/api'
import type { FavoriteItem } from '@/types/favorite'

const favorites: Ref<FavoriteItem[]> = ref([])
const loading: Ref<boolean> = ref(true)
const loadError = ref(false)
const generating: Ref<boolean> = ref(false)
const generated: Ref<boolean> = ref(false)
const renderProgress: Ref<string> = ref('')
const previewUrl: Ref<string> = ref('')
const generationError = ref("");
let generation: AbortController | null = null;

// "清"→"清代"；"现代/古代"这类已含"代"的原样保留
function dynastyLabel(dynasty?: string): string {
  if (!dynasty) return ''
  return dynasty.endsWith('代') ? dynasty : `${dynasty}代`
}

async function loadFavorites(): Promise<void> {
  loading.value = true
  loadError.value = false
  try {
    const res = await favoriteAPI.list()
    const data = res as ApiResponse<{ favorites: FavoriteItem[] }> | { favorites: FavoriteItem[] }
    favorites.value = (data as ApiResponse<{ favorites: FavoriteItem[] }>).data?.favorites
      || (data as { favorites: FavoriteItem[] }).favorites
      || []
  } catch {
    favorites.value = []
    loadError.value = true
  } finally {
    loading.value = false
  }
}

onMounted(loadFavorites)

// ============================================
// 离屏渲染：将每件服饰的 3D 模型绘制为平面预览图
// ============================================

interface CaptureRig {
  renderer: THREE.WebGLRenderer
  scene: THREE.Scene
  camera: THREE.PerspectiveCamera
}

/** 创建与详情页观察器同风格的离屏渲染器（灯光、色调映射保持一致） */
function createCaptureRig(): CaptureRig {
  const renderer = new THREE.WebGLRenderer({ antialias: true, preserveDrawingBuffer: true })
  renderer.setSize(900, 900)
  renderer.setPixelRatio(1)
  renderer.toneMapping = THREE.ACESFilmicToneMapping
  renderer.toneMappingExposure = 1.2
  renderer.outputColorSpace = THREE.SRGBColorSpace

  const scene = new THREE.Scene()
  // 暖纸色背景（与报告纸色呼应），JPEG 压缩友好
  scene.background = new THREE.Color('#F7F0E5')

  scene.add(new THREE.AmbientLight(0xffffff, 1.5))
  scene.add(new THREE.HemisphereLight(0xddeeff, 0x889966, 0.8))
  const keyLight = new THREE.DirectionalLight(0xffffff, 1.8)
  keyLight.position.set(5, 5, 5)
  scene.add(keyLight)
  const fillLight = new THREE.DirectionalLight(0xffffff, 0.6)
  fillLight.position.set(-3, 2, -3)
  scene.add(fillLight)

  const camera = new THREE.PerspectiveCamera(35, 1, 0.1, 2000)
  return { renderer, scene, camera }
}

function captureModel(rig: CaptureRig, path: string, signal: AbortSignal): Promise<string | null> {
  return new Promise(resolve => {
    const stop = AbortSignal.any([signal, AbortSignal.timeout(15000)]);
    if (stop.aborted) {
      resolve(null);
      return;
    }
    const finish = (image: string | null) => {
      stop.removeEventListener("abort", abort);
      resolve(image);
    };
    const abort = () => {
      cancel();
      finish(null);
    };
    const cancel = loadModel(
      path,
      model => {
        try {
          const box = new THREE.Box3().setFromObject(model)
          const size = box.getSize(new THREE.Vector3())
          const maxDim = Math.max(size.x, size.y, size.z) || 1
          rig.scene.add(model)

          // 右前上方的 3/4 视角，按包围盒自动取距，留 28% 边距
          const dist = (maxDim / 2 / Math.tan((35 * Math.PI) / 360)) * 1.28
          rig.camera.position.set(dist * 0.62, dist * 0.42, dist * 0.78)
          rig.camera.lookAt(0, 0, 0)
          rig.renderer.render(rig.scene, rig.camera)
          finish(rig.renderer.domElement.toDataURL("image/jpeg", 0.88));
        } catch {
          finish(null);
        } finally {
          rig.scene.remove(model);
          disposeModel(model);
        }
      },
      undefined,
      () => finish(null),
    );
    stop.addEventListener("abort", abort, { once: true });
  });
}

async function captureCover(url: string, signal: AbortSignal): Promise<string | null> {
  try {
    const response = await fetch(url, { signal: AbortSignal.any([signal, AbortSignal.timeout(6000)]) });
    if (!response.ok) return null;
    const image = await createImageBitmap(await response.blob());
    try {
      const scale = Math.min(1, 1080 / Math.max(image.width, image.height));
      const canvas = document.createElement("canvas");
      canvas.width = Math.max(1, Math.round(image.width * scale));
      canvas.height = Math.max(1, Math.round(image.height * scale));
      const ctx = canvas.getContext("2d");
      if (!ctx) return null;
      ctx.fillStyle = "#fcfaf7";
      ctx.fillRect(0, 0, canvas.width, canvas.height);
      ctx.drawImage(image, 0, 0, canvas.width, canvas.height);
      return canvas.toDataURL("image/jpeg", 0.88);
    } finally {
      image.close();
    }
  } catch {
    return null;
  }
}

async function handleGenerate(): Promise<void> {
  if (generation) return;
  generation = new AbortController();
  const { signal } = generation;
  generating.value = true
  generated.value = false
  generationError.value = "";
  let rig: CaptureRig | null = null
  let canCaptureModel = true;
  try {
    // 1. 逐件离屏渲染预览图
    const ids: number[] = []
    const images: Record<string, string> = {}
    const imageKinds: Record<string, string> = {};
    for (let i = 0; i < favorites.value.length; i++) {
      const fav = favorites.value[i]
      const gid = fav.garment_id
      if (!gid) continue
      ids.push(gid)
      renderProgress.value = `正在生成预览图 (${i + 1}/${favorites.value.length})：${fav.garment_name || ''}`
      const coverUrl = fav.garment_image_url?.trim();
      const cover = coverUrl ? await captureCover(coverUrl, signal) : null;
      if (signal.aborted) return;
      if (cover) {
        images[gid] = cover;
        imageKinds[gid] = coverUrl?.startsWith("/covers/") ? "reconstruction" : "cover";
        continue;
      }
      const model = favoriteModelPath(fav);
      if (!model || !canCaptureModel) continue;
      try {
        rig ??= createCaptureRig();
        const image = await captureModel(rig, model, signal);
        if (image) {
          images[gid] = image;
          imageKinds[gid] = "model";
        }
      } catch {
        canCaptureModel = false;
      }
      if (signal.aborted) return;
    }

    // 2. 提交生成 PDF
    renderProgress.value = '正在生成 PDF 报告...'
    const response = await reportAPI.generate({ ids, images, image_kinds: imageKinds }, signal);
    if (signal.aborted) return;

    // 3. 触发下载 + 在线预览
    const blob = new Blob([response], { type: 'application/pdf' })
    if (previewUrl.value) URL.revokeObjectURL(previewUrl.value)
    const url = window.URL.createObjectURL(blob)
    previewUrl.value = url
    const link = document.createElement('a')
    link.href = url
    link.download = `非遗服饰收藏报告_${new Date().toISOString().slice(0, 10)}.pdf`
    document.body.appendChild(link)
    link.click()
    document.body.removeChild(link)

    generated.value = true
  } catch {
    if (!signal.aborted) generationError.value = "暂时无法生成报告，请重试。";
  } finally {
    rig?.renderer.dispose()
    rig?.renderer.forceContextLoss();
    generation = null;
    renderProgress.value = ''
    generating.value = false
  }
}

onBeforeUnmount(() => {
  generation?.abort();
  if (previewUrl.value) URL.revokeObjectURL(previewUrl.value)
})
</script>
