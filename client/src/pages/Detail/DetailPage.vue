<template>
  <div class="page-container" :aria-busy="loading">
    <!-- 面包屑导航 -->
    <nav class="flex items-center gap-2 text-xs text-mogao-ochre-500 mb-6">
      <router-link to="/" class="hover:text-mogao-cinnabar">首页</router-link>
      <span>/</span>
      <router-link to="/explore" class="hover:text-mogao-cinnabar">服饰浏览</router-link>
      <span>/</span>
      <span class="text-mogao-lapis-700">{{ blindStudy ? "研学观察" : garment?.name }}</span>
    </nav>

    <!-- 加载中 -->
    <Transition name="content">
      <div v-if="loading && !garment" class="grid gap-8 lg:grid-cols-5" aria-hidden="true">
        <Skeleton class-name="card-mogao h-[480px] overflow-hidden lg:col-span-3" />
        <div class="space-y-5 lg:col-span-2">
          <Skeleton v-for="height in ['h-32', 'h-44', 'h-36']" :key="height" :class-name="`card-mogao overflow-hidden ${height}`" />
        </div>
      </div>

      <!-- 加载失败 -->
      <div v-else-if="!garment" class="text-center py-20">
        <p role="alert" class="text-mogao-cinnabar">暂时无法加载服饰信息，请重试。</p>
        <div class="mt-4 flex justify-center gap-3">
          <button type="button" class="btn-mogao-primary" @click="loadDetail(String(route.params.id))">重新加载</button>
          <router-link to="/explore" class="btn-mogao-secondary">返回浏览</router-link>
        </div>
      </div>

      <div v-else-if="blindStudy && studyProgress" key="study-observation" class="mx-auto max-w-3xl space-y-4">
        <ModelViewer v-if="garment.id === studyProgress.garmentId && modelPath" ref="viewerRef" :model-path="modelPath"
          :annotations="blindHotspots" :auto-rotate="false" :tour-mode="true" :show-background-picker="false"
          class="!h-[clamp(260px,70vw,420px)]" @model-ready="onModelReady">
          <template #fallback><GarmentCover name="研学观察展品" :image="garment.image_url" class="h-full" /></template>
        </ModelViewer>
        <StudyStation :progress="studyProgress" :annotations="[]" @update="studyProgress = $event" />
      </div>

      <!-- 详情内容 -->
      <div v-else :key="garment.id" :aria-busy="loading" :inert="loading" class="grid grid-cols-1 items-start gap-8 transition-opacity duration-150 lg:grid-cols-5" :class="{ 'opacity-70 pointer-events-none': loading }">
        <!-- 左侧：3D 预览 -->
        <div class="min-w-0 lg:col-span-3">
          <div class="card-mogao overflow-hidden">
            <div class="relative">
            <ModelViewer
              v-if="modelPath"
              ref="viewerRef"
              :model-path="modelPath"
              :auto-rotate="true"
              class="!h-[clamp(280px,92vw,480px)] sm:!h-[480px]"
              :annotations="annotations"
              :tour-mode="tourActive"
              :show-background-picker="!tourActive"
              @hotspot-click="onHotspotClick"
              @model-ready="onModelReady"
              @model-unavailable="modelReady = false"
            >
              <template #fallback>
                <GarmentCover :name="garment.name" :image="garment.image_url" priority class="h-full" />
              </template>
            </ModelViewer>

            <!-- 3D 导览入口 -->
            <button
              v-if="modelReady && annotations.length > 0 && !tourActive"
              @click="startTour"
              class="absolute top-3 left-3 z-20 flex items-center gap-1.5 rounded-full bg-mogao-cinnabar/95 px-3 py-2 text-xs font-medium text-white shadow-lg transition-all duration-300 hover:scale-105"
              style="backdrop-filter: blur(12px); border: 1px solid rgba(255,255,255,0.18);"
              aria-label="开始 3D 语音导览"
            >
              <AppIcon :name="speechSupported ? 'headphones' : 'play'" class="text-base" />
              {{ speechSupported ? '3D 语音导览' : '3D 导览' }}
            </button>

            <!-- 生成分享图 -->
            <button
              v-if="garment && !tourActive"
              @click="openShare"
              class="absolute bottom-3 right-3 z-20 flex items-center gap-1.5 px-3 py-2 rounded-full text-xs text-white transition-transform duration-200 hover:scale-105 max-[480px]:bottom-auto max-[480px]:top-3"
              style="background: rgba(60, 50, 40, 0.45); backdrop-filter: blur(12px); border: 1px solid rgba(255,255,255,0.1);"
            >
              <AppIcon name="camera" class="text-base" />
              生成分享图
            </button>

            <!-- 热点讲解卡片 -->
            <Transition name="annotation-fade">
              <div
                v-if="activeAnnotation"
                class="z-30 bg-mogao-leadwhite-50/95 p-4 backdrop-blur sm:rounded-lg sm:border sm:border-mogao-ochre-200 sm:shadow-mogao-lg"
                :class="modelReady ? 'absolute left-3 right-3 top-12 sm:left-auto sm:right-4 sm:top-4 sm:w-64' : 'relative'"
              >
                <div class="flex items-start justify-between gap-2">
                  <h4 class="font-serif font-semibold text-mogao-lapis-800 text-sm leading-snug">
                    {{ activeAnnotation.title }}
                  </h4>
                  <button
                    @click="closeAnnotation"
                    class="text-mogao-ochre-400 hover:text-mogao-cinnabar transition-colors leading-none text-lg"
                    :aria-label="tourActive ? '退出 3D 语音导览' : '关闭讲解'"
                  >&times;</button>
                </div>
                <p class="text-xs text-mogao-lapis-600 leading-relaxed mt-2">
                  {{ activeAnnotation.content }}
                </p>
                <details v-if="activeAnnotation.reconstruction" class="mt-2 max-h-44 overflow-auto text-xs leading-relaxed text-mogao-lapis-700">
                  <summary class="cursor-pointer font-medium">数字复原依据</summary>
                  <p class="mt-2 font-medium">参考资料的适用范围</p>
                  <p>{{ activeAnnotation.reconstruction.reference_scope }}</p>
                  <a :href="activeAnnotation.reconstruction.reference_url" target="_blank" rel="noopener noreferrer" class="underline">
                    {{ activeAnnotation.reconstruction.reference_title }}
                  </a>
                  <p class="mt-2 font-medium">项目复原说明</p>
                  <p>{{ activeAnnotation.reconstruction.interpretation }}</p>
                  <button type="button" class="mt-1 underline" @click="askHere(true)">问这处复原依据</button>
                </details>
                <div class="mt-3 flex items-center justify-between gap-2 border-t border-mogao-ochre-200/60 pt-2.5">
                  <span class="text-[10px] text-mogao-lapis-400">继续了解这处细节</span>
                  <button
                    type="button"
                    @click.stop="askHere()"
                    class="rounded-full bg-mogao-cinnabar px-2.5 py-1 text-[11px] font-medium text-white transition-opacity hover:opacity-90"
                  >
                    问此处
                  </button>
                </div>
              </div>
            </Transition>

            <TourControls
              :active="tourActive && !!activeAnnotation"
              :title="activeAnnotation?.title || ''"
              :index="tourIndex"
              :step-count="tourSteps.length"
              :is-last-step="isLastTourStep"
              :speech-supported="speechSupported"
              :tour-speaking="tourSpeaking"
              :tour-loading="tourLoading"
              :tour-voice-enabled="tourVoiceEnabled"
              @previous="prevTourStep"
              @next="nextTourStep"
              @toggle-voice="toggleTourVoice"
              @ask="openAi"
              @exit="exitTour"
            />

            <GarmentCover v-if="!modelPath" :name="garment.name" :image="garment.image_url" class="h-[clamp(280px,92vw,480px)] sm:h-[480px]" />
            </div>

            <!-- 一句话路线执行条 -->
            <Transition name="tour-fade">
              <div
                v-if="routeActive && routeStop && !tourActive"
                class="border-t border-mogao-gold/40 bg-mogao-lapis-900 px-3 py-3 text-white"
                aria-live="polite"
              >
                <div class="flex items-center justify-between gap-3">
                  <div class="flex min-w-0 items-center gap-2.5">
                    <span class="flex h-7 w-7 shrink-0 items-center justify-center rounded-full bg-mogao-gold text-xs font-semibold text-mogao-lapis-900">
                      {{ routeIndex + 1 }}
                    </span>
                    <div class="min-w-0">
                      <p class="whitespace-nowrap text-[9px] tracking-[0.12em] text-mogao-gold-200">
                        一句话路线 · {{ routeIndex + 1 }}/{{ routePlan?.stops.length }}
                      </p>
                      <p class="truncate text-sm font-medium">
                        {{ routeStop.name }} · {{ routeStop.annotation_title }}
                      </p>
                    </div>
                  </div>
                  <div class="flex shrink-0 items-center gap-1">
                    <button @click="nextRouteStop" class="rounded-full bg-mogao-gold px-2.5 py-1.5 text-[11px] font-medium text-mogao-lapis-900 hover:opacity-90">
                      {{ routeIndex + 1 >= (routePlan?.stops.length || 0) ? '完成' : '下一站' }}
                    </button>
                    <button @click="exitRoute" class="rounded-full px-2 py-1.5 text-[11px] text-white/70 hover:bg-white/10" aria-label="退出路线">
                      退出
                    </button>
                    <button
                      v-if="speechSupported"
                      type="button"
                      class="inline-flex min-h-8 items-center gap-1 rounded-full px-2 text-xs text-white hover:bg-white/10"
                      :aria-label="tourLoading ? '取消加载路线语音' : `${routeVoiceLabel}路线语音`"
                      @click="toggleRouteVoice"
                    >
                      <AppIcon :name="tourLoading ? 'loading' : tourSpeaking ? 'pause' : 'play'" :class="{ 'motion-safe:animate-spin': tourLoading }" />
                      {{ routeVoiceLabel }}
                    </button>
                  </div>
                </div>
                <div class="mt-2 h-0.5 overflow-hidden rounded-full bg-white/15">
                  <div class="h-full rounded-full bg-mogao-gold transition-[width] duration-200" :style="{ width: `${((routeIndex + 1) / (routePlan?.stops.length || 1)) * 100}%` }" />
                </div>
              </div>
            </Transition>
          </div>
          <StudyStation
            v-if="studyProgress?.garmentId === garment.id" :key="studyProgress.stage" :progress="studyProgress" :annotations="annotations"
            class="mt-3" @focus="focusAnnotationID" @update="studyProgress = $event"
          />
          <section v-if="annotations.length" class="mt-3 rounded-xl border border-mogao-ochre-200 bg-white p-4">
            <h2 class="text-sm font-semibold text-mogao-lapis-800">馆藏讲解点</h2>
            <div class="mt-2 flex flex-wrap gap-2">
              <button
                v-for="annotation in annotations"
                :key="annotation.id"
                type="button"
                class="btn-mogao-secondary max-w-full text-left text-xs"
                :aria-pressed="activeAnnotation?.id === annotation.id"
                @click="focusAnnotationID(annotation.id)"
              >{{ annotation.title }}</button>
            </div>
          </section>
        </div>

        <!-- 右侧：信息卡片 -->
        <div class="relative min-w-0 [--detail-ai-height:clamp(420px,72dvh,700px)] lg:col-span-2 lg:min-h-[var(--detail-ai-height)]">
          <div ref="detailPanel" id="detail-ai-panel" class="pointer-events-none absolute inset-0 z-10 hidden lg:block" />
          <div class="space-y-5 transition-opacity duration-200" :class="{ 'lg:opacity-0': ai.isOpen.value }" :inert="ai.isOpen.value">
          <!-- 标题 + 收藏 -->
          <div class="card-mogao p-6">
            <div class="flex items-start justify-between mb-4">
              <div>
                <h1 class="font-serif text-2xl font-bold text-mogao-lapis-800">{{ garment.name }}</h1>
                <p class="text-sm text-mogao-ochre-500 mt-1">
                  {{ garment.dynasty }}代 · {{ garment.ethnic }} · {{ garment.province }}
                </p>
              </div>
              <div class="flex items-center gap-1">
                <button
                  class="inline-flex items-center gap-1.5 rounded-full border border-mogao-gold-300 bg-mogao-gold-50 px-3 py-2 text-xs font-medium text-mogao-lapis-700 hover:bg-mogao-gold-100 transition-colors"
                  @click="openAi"
                >
                  <span class="font-serif text-mogao-cinnabar">织</span>
                  问织语
                </button>
                <button
                  type="button"
                  @click="toggleFavorite"
                  :class="[
                    'p-2 rounded-full transition-colors disabled:opacity-50',
                    isFavored
                      ? 'text-mogao-cinnabar bg-mogao-cinnabar-50'
                      : 'text-mogao-ochre-400 hover:text-mogao-cinnabar hover:bg-mogao-cinnabar-50',
                  ]"
                  :aria-label="favoriteLabel"
                  :title="favoriteLabel"
                  :disabled="favoritePending"
                  :aria-busy="favoritePending"
                >
                  <svg class="w-6 h-6" :fill="isFavored ? 'currentColor' : 'none'" stroke="currentColor" viewBox="0 0 24 24">
                    <path strokeLinecap="round" strokeLinejoin="round" strokeWidth="2" d="M4.318 6.318a4.5 4.5 0 000 6.364L12 20.364l7.682-7.682a4.5 4.5 0 00-6.364-6.364L12 7.636l-1.318-1.318a4.5 4.5 0 00-6.364 0z" />
                  </svg>
                </button>
              </div>
            </div>

            <TryOn v-if="garment.image_url?.startsWith('/covers/')" :key="garment.id" :garment="garment" />

            <!-- 属性列表 -->
            <dl class="grid grid-cols-2 gap-3 text-sm">
              <div v-for="[label, value] in attributes" :key="label">
                <dt class="text-mogao-ochre-500 text-xs">{{ label }}</dt>
                <dd class="text-mogao-lapis-700 font-medium mt-0.5">{{ value || '-' }}</dd>
              </div>
            </dl>

            <!-- 语音简介 -->
            <div v-if="speechSupported" class="mt-4 flex flex-wrap items-center gap-2">
              <button
                @click="toggleIntroSpeech"
                :aria-label="introButtonLabel"
                :aria-pressed="introActive"
                class="inline-flex items-center gap-1.5 rounded-full border border-mogao-gold-300 bg-mogao-gold-50 px-3 py-2 text-xs font-medium text-mogao-lapis-700 transition-colors hover:bg-mogao-gold-100"
              >
                <AppIcon v-if="introLoading" name="loading" class="text-sm motion-safe:animate-spin" />
                <AppIcon v-else-if="introPaused" name="play" class="text-sm" />
                <AppIcon v-else :name="introSpeaking ? 'pause' : 'volume'" class="text-sm" />
                {{ introButtonLabel }}
              </button>
              <button
                v-if="introActive"
                @click="stopIntroSpeech"
                class="text-xs text-mogao-ochre-500 transition-colors hover:text-mogao-cinnabar"
              >
                停止
              </button>
              <span v-if="introSpeaking" class="inline-flex items-center gap-1 text-[11px] text-mogao-cinnabar">
                <span class="h-1.5 w-1.5 animate-pulse rounded-full bg-mogao-cinnabar" />
                正在讲解
              </span>
            </div>
          </div>

          <!-- 文化寓意 -->
          <div class="card-mogao p-6">
            <h3 class="font-serif text-lg font-semibold text-mogao-lapis-800 mb-3">文化寓意</h3>
            <p class="text-sm text-mogao-lapis-600 leading-relaxed">
              {{ garment.cultural_meaning || '暂无文化寓意信息' }}
            </p>
          </div>
          </div>
        </div>
      </div>

    </Transition>

    <!-- 分享卡片弹窗 -->
    <ShareCardModal
      :is-open="shareOpen"
      :garment="garment"
      :screenshot="shareScreenshot"
      @close="shareOpen = false"
    />

    <!-- 相似馆藏推荐 -->
    <div v-if="!blindStudy && garment && recommends.length > 0" class="mt-12">
      <h2 class="title-mogao font-serif text-xl font-bold text-mogao-lapis-800 mb-6">
        相似馆藏推荐
      </h2>
      <p class="text-xs text-mogao-ochre-500 mb-4">
        基于民族、工艺与纹样标签的规则匹配，不是 AI 生成结果
      </p>
      <div class="grid grid-cols-1 sm:grid-cols-2 lg:grid-cols-4 gap-4">
        <router-link
          v-for="rec in recommends"
          :key="rec.id"
          :to="`/detail/${rec.id}`"
          class="card-mogao block overflow-hidden transition-shadow hover:shadow-mogao-lg"
        >
          <GarmentCover :name="rec.name" :image="rec.image_url" class="aspect-[4/3] w-full" />
          <div class="p-4">
            <h4 class="font-serif font-semibold text-mogao-lapis-700">{{ rec.name }}</h4>
            <p class="text-xs text-mogao-ochre-500 mt-1">
              {{ rec.similarity >= 2 ? '民族与工艺双重匹配' : '部分标签匹配' }}
            </p>
          </div>
        </router-link>
      </div>
    </div>

    <!-- 评论区 -->
    <CommentSection v-if="garment && !blindStudy" :key="garment.id" :garment-id="garment.id" />
  </div>
</template>

<script setup lang="ts">
import AppIcon from "@/components/Common/AppIcon.vue";
import { ref, computed, onMounted, onUnmounted, watch, nextTick, type Ref, type ComputedRef } from "vue";
import { useRoute, useRouter, type RouteLocationNormalizedLoaded, type Router } from 'vue-router'
import { garmentAPI, favoriteAPI, annotationAPI } from '@/services/api'
import ModelViewer from '@/components/3D/ModelViewer.vue'
import TourControls from "@/components/3D/TourControls.vue";
import StudyStation from "@/components/3D/StudyStation.vue";
import ShareCardModal from '@/components/3D/ShareCardModal.vue'
import TryOn from "@/components/AI/TryOn.vue";
import Skeleton from '@/components/Common/Skeleton.vue'
import GarmentCover from "@/components/Common/GarmentCover.vue";
import CommentSection from '@/components/Comments/CommentSection.vue'
import { useAiChat } from '@/composables/useAiChat'
import { useNarration } from '@/composables/useNarration'
import type { Garment, RecommendItem } from '@/types/garment'
import type { ApiResponse } from '@/types/api'
import type { FavoriteCheckResult } from '@/types/favorite'
import type { Annotation } from '@/types/annotation'
import type { AiChatContext } from "@/types/ai";
import type { TourPlan, TourStop } from '@/services/tour'
import { readStudyProgress, type StudyProgress } from "@/services/studyTour";

const route: RouteLocationNormalizedLoaded = useRoute()
const router: Router = useRouter()
const ai = useAiChat()
const { detailPanel } = ai;
const {
  supported: speechSupported,
  loading: speechLoading,
  speaking: speechSpeaking,
  paused: speechPaused,
  activeKind: speechKind,
  speakGarment,
  speakAnnotation,
  pause: pauseSpeech,
  resume: resumeSpeech,
  stop: stopSpeech,
} = useNarration()
const garment: Ref<Garment | null> = ref(null)
const recommends: Ref<RecommendItem[]> = ref([])
const loading: Ref<boolean> = ref(true)
let detailRequest: AbortController | null = null;
const isFavored: Ref<boolean> = ref(false)
const favoritePending = ref(false);
const favoriteCheckFailed = ref(false);
const favoriteLabel = computed(() => {
  if (favoritePending.value) return "正在更新收藏状态";
  if (favoriteCheckFailed.value) return "重试查询收藏状态";
  return isFavored.value ? "取消收藏" : "添加收藏";
});
const annotations: Ref<Annotation[]> = ref([])
const activeAnnotation: Ref<Annotation | null> = ref(null)
const studyProgress = ref<StudyProgress | null>(null);
const blindStudy = computed(() => studyProgress.value?.stage === "transfer" && studyProgress.value.answer === undefined);
const blindHotspots = computed(() => annotations.value.filter(item => item.id === studyProgress.value?.annotationId)
  .map(item => ({ ...item, title: "裙身观察点", content: "" })));
watch([() => route.query.study, () => route.params.id], ([stage, id]) => {
  const progress = stage ? readStudyProgress() : null;
  studyProgress.value = progress && progress.stage === stage && progress.garmentId === Number(id) ? progress : null;
}, { immediate: true });

// 3D 导览
const modelReady: Ref<boolean> = ref(false)
const tourActive: Ref<boolean> = ref(false)
const tourIndex: Ref<number> = ref(0)
const tourSteps: Ref<Annotation[]> = ref([])
const isLastTourStep = computed(() => tourSteps.value.length > 0 && tourIndex.value >= tourSteps.value.length - 1)
const tourVoiceEnabled: Ref<boolean> = ref(true)
const tourSpeaking = computed(() => speechKind.value === 'tour' && speechSpeaking.value)
const tourLoading = computed(() => speechKind.value === 'tour' && speechLoading.value)

const routePlan: Ref<TourPlan | null> = ref(null)
const routeIndex: Ref<number> = ref(0)
const routeStop = computed<TourStop | null>(() => routePlan.value?.stops[routeIndex.value] ?? null)
const routeActive = computed(() => !!routePlan.value && !!routeStop.value)
const routeVoiceLabel = computed(() => {
  if (tourLoading.value) return "加载中";
  if (tourSpeaking.value) return "暂停";
  if (speechKind.value === "tour" && speechPaused.value) return "继续";
  return "播放";
});

const introActive = computed(() => speechKind.value === 'intro')
const introSpeaking = computed(() => introActive.value && speechSpeaking.value)
const introPaused = computed(() => introActive.value && speechPaused.value)
const introLoading = computed(() => introActive.value && speechLoading.value)
const introButtonLabel = computed(() => {
  if (introLoading.value) return '加载语音…'
  if (introSpeaking.value) return '暂停讲解'
  if (introPaused.value) return '继续讲解'
  return '听简介'
})
const introText = computed(() => {
  const item = garment.value
  if (!item) return ''
  const dynasty = item.dynasty
    ? (item.dynasty.endsWith('代') ? item.dynasty : `${item.dynasty}代`)
    : ''
  return [
    `${item.name}。`,
    `${dynasty}，${item.ethnic}，${item.province}。`,
    `工艺：${item.craft || '未标注'}。`,
    `材质：${item.material || '未标注'}。`,
    `纹样：${item.pattern || '未标注'}。`,
    item.cultural_meaning || '',
  ].join('')
})

// 分享卡片
const viewerRef = ref<InstanceType<typeof ModelViewer> | null>(null)
const shareOpen: Ref<boolean> = ref(false)
const shareScreenshot: Ref<string | null> = ref(null)

function openShare(): void {
  shareScreenshot.value = modelReady.value ? viewerRef.value?.capture() ?? null : null;
  shareOpen.value = true
}

function onHotspotClick(annotation: Annotation): void {
  viewerRef.value?.setAutoRotate?.(false)
  if (tourActive.value) {
    const index = tourSteps.value.findIndex((step) => step.id === annotation.id)
    if (index >= 0) {
      goToTourStep(index)
      return
    }
  }
  activeAnnotation.value = annotation
}

function closeAnnotation(): void {
  if (tourActive.value) {
    exitTour()
    return
  }
  activeAnnotation.value = null
}

function speakCurrentTourStep(): void {
  const step = activeAnnotation.value
  if (!step || !tourActive.value || !tourVoiceEnabled.value) return
  const text = `第${tourIndex.value + 1}站，${step.title}。${step.content}`
  speakAnnotation(step.id, tourIndex.value + 1, text)
}

function toggleTourVoice(): void {
  tourVoiceEnabled.value = !tourVoiceEnabled.value
  if (!tourVoiceEnabled.value) {
    if (speechKind.value === 'tour') stopSpeech()
    return
  }
  speakCurrentTourStep()
}

function toggleIntroSpeech(): void {
  if (!speechSupported) return
  if (tourActive.value) stopTour(false)
  if (introLoading.value) {
    stopSpeech()
    return
  }
  if (introSpeaking.value) {
    pauseSpeech()
    return
  }
  if (introPaused.value) {
    resumeSpeech()
    return
  }
  if (garment.value) speakGarment(garment.value.id, introText.value)
}

function stopIntroSpeech(): void {
  if (introActive.value) stopSpeech()
}

function pickTourSteps(list: Annotation[]): Annotation[] {
  const sorted = [...list].sort((a, b) => a.sort_order - b.sort_order || a.id - b.id)
  if (sorted.length <= 3) return sorted
  return [sorted[0], sorted[Math.floor(sorted.length / 2)], sorted[sorted.length - 1]]
}

function goToTourStep(index: number): void {
  const step = tourSteps.value[index]
  if (!step || !modelReady.value) return
  tourIndex.value = index
  activeAnnotation.value = step
  void nextTick(() => {
    viewerRef.value?.focusAnnotation?.(step.id)
    speakCurrentTourStep()
  })
}

function startTour(): void {
  if (!modelReady.value || annotations.value.length === 0 || tourActive.value) return
  stopSpeech()
  tourSteps.value = pickTourSteps(annotations.value)
  tourIndex.value = 0
  tourActive.value = true
  activeAnnotation.value = null
  viewerRef.value?.setAutoRotate?.(false)
  void nextTick(() => goToTourStep(0))
}

function prevTourStep(): void {
  if (tourIndex.value > 0) goToTourStep(tourIndex.value - 1)
}

function nextTourStep(): void {
  if (isLastTourStep.value) {
    exitTour()
    return
  }
  goToTourStep(tourIndex.value + 1)
}

function stopTour(resetCamera = true): void {
  stopSpeech()
  tourActive.value = false
  tourSteps.value = []
  tourIndex.value = 0
  activeAnnotation.value = null
  if (resetCamera) {
    viewerRef.value?.resetView?.(true)
  }
}

function exitTour(): void {
  stopTour(true)
}

function restoreRoute(): boolean {
  if (route.query.route !== '1') return false
  const raw = sessionStorage.getItem('feiyi-route')
  if (!raw) return false
  try {
    const stored = JSON.parse(raw) as { plan?: TourPlan; index?: number }
    if (!stored.plan?.stops?.length) return false
    const index = Math.max(0, Math.min(Number(stored.index) || 0, stored.plan.stops.length - 1))
    const stop = stored.plan.stops[index]
    if (!stop || stop.garment_id !== Number(route.params.id)) return false
    routePlan.value = stored.plan
    routeIndex.value = index
    void nextTick(() => focusRouteStop())
    return true
  } catch {
    return false
  }
}

function focusRouteStop(): void {
  const stop = routeStop.value
  if (!stop) return
  const annotation = annotations.value.find((item) => item.id === stop.annotation_id)
  if (!annotation) return
  if (tourActive.value) stopTour(false)
  activeAnnotation.value = annotation
  void nextTick(() => {
    if (routeStop.value !== stop) return;
    viewerRef.value?.focusAnnotation?.(stop.annotation_id)
    playRouteVoice();
  })
}

function playRouteVoice(): void {
  const stop = routeStop.value;
  const annotation = annotations.value.find(item => item.id === stop?.annotation_id);
  if (!stop || !annotation || !speechSupported) return;
  const text = `路线第${stop.order}站，${stop.name}。${annotation.title}。${annotation.content}`;
  speakAnnotation(stop.annotation_id, stop.order, text);
}

function toggleRouteVoice(): void {
  if (tourLoading.value) stopSpeech();
  else if (tourSpeaking.value) pauseSpeech();
  else if (speechKind.value === "tour" && speechPaused.value) resumeSpeech();
  else playRouteVoice();
}

function nextRouteStop(): void {
  const plan = routePlan.value
  if (!plan) return
  const nextIndex = routeIndex.value + 1
  if (nextIndex >= plan.stops.length) {
    exitRoute()
    return
  }
  const stop = plan.stops[nextIndex]
  const revision = typeof route.query.tour_revision === "string" ? route.query.tour_revision : undefined;
  sessionStorage.setItem("feiyi-route", JSON.stringify({ plan, index: nextIndex, revision }));
  stopSpeech()
  const destination = {
    path: `/detail/${stop.garment_id}`,
    query: { annotation: String(stop.annotation_id), route: "1", tour_revision: revision },
  };
  if (stop.garment_id === garment.value?.id) void router.replace(destination);
  else void router.push(destination);
}

function exitRoute(): void {
  sessionStorage.removeItem('feiyi-route')
  routePlan.value = null
  routeIndex.value = 0
  stopSpeech()
  viewerRef.value?.resetView?.(true)
  const query = { ...route.query };
  delete query.route;
  delete query.tour_revision;
  void router.replace({ query });
}

function openAi(): void {
  if (!garment.value) return
  stopSpeech()
  syncAiContext();
  ai.open();
}

function detailAiContext(): AiChatContext | undefined {
  if (blindStudy.value || !garment.value || Number(route.params.id) !== garment.value.id) return;
  const camera = viewerRef.value?.getCameraState?.();
  return {
    page: "detail",
    garment_id: garment.value.id,
    garment_name: garment.value.name,
    ...(activeAnnotation.value ? {
      annotation_id: activeAnnotation.value.id,
      annotation_title: activeAnnotation.value.title,
    } : {}),
    ...(camera ? { camera } : {}),
  };
}

function syncAiContext(): void {
  const context = detailAiContext();
  if (context) ai.setContext(context);
}

function onModelReady(): void {
  modelReady.value = true;
  if (activeAnnotation.value) viewerRef.value?.focusAnnotation(activeAnnotation.value.id);
}

function askHere(reconstruction = false): void {
  const annotation = activeAnnotation.value
  if (!annotation) {
    openAi()
    return
  }
  openAi()
  const question = reconstruction
    ? `「${annotation.title}」在数字复原时依据了哪些资料？模型细节中哪些属于项目的艺术化处理？`
    : `请结合当前 3D 镜头，讲解「${annotation.title}」的工艺、纹样和观看要点，并给出依据。`;
  void nextTick(() => ai.ask(question));
}

function focusAnnotationID(id: number): void {
  const annotation = annotations.value.find((item) => item.id === id)
  if (!annotation) return
  stopSpeech()
  if (tourActive.value) stopTour(false)
  activeAnnotation.value = annotation
  void nextTick(() => {
    viewerRef.value?.focusAnnotation?.(id)
  })
}

watch(
  () => ai.actionTick.value,
  () => {
    const action = ai.activeAction.value
    if (!action || action.type !== 'highlight_annotation' || !action.annotation_id) return
    if (!garment.value || action.garment_id !== garment.value.id) return
    focusAnnotationID(action.annotation_id)
  },
)

watch(
  [() => route.query.annotation, () => route.query.tour_revision, () => route.query.route],
  ([annotation]) => {
    if (garment.value?.id !== Number(route.params.id)) return;
    if (restoreRoute()) return;
    if (routePlan.value) stopSpeech();
    routePlan.value = null;
    routeIndex.value = 0;
    const id = Number(annotation);
    if (Number.isFinite(id) && id > 0) focusAnnotationID(id)
  },
)

const attributes: ComputedRef<[string, string][]> = computed(() => {
  if (!garment.value) return []
  return [
    ['工艺', garment.value.craft],
    ['材质', garment.value.material],
    ['纹样', garment.value.pattern],
    ['省份', garment.value.province],
    ['朝代', garment.value.dynasty + '代'],
    ['民族', garment.value.ethnic],
  ]
})

const modelPath = computed(() => {
  if (!garment.value) return ''
  if (garment.value.model_id) return `/api/models/${garment.value.model_id}/file`
  if (garment.value.model_url) return garment.value.model_url
  return ''
})

watch(modelPath, () => {
  modelReady.value = false
  if (tourActive.value) stopTour(false)
})

watch(
  () => route.params.id,
  () => {
    if (tourActive.value) stopTour(false)
  },
)

async function loadDetail(id: string | number): Promise<void> {
  detailRequest?.abort();
  const request = new AbortController();
  detailRequest = request;
  const { signal } = request;
  loading.value = true
  recommends.value = [];
  isFavored.value = false;
  favoritePending.value = false;
  favoriteCheckFailed.value = false;
  stopSpeech()
  if (tourActive.value) stopTour(false)
  routePlan.value = null;
  routeIndex.value = 0;
  if (route.query.route !== '1') {
    sessionStorage.removeItem('feiyi-route')
  }
  annotations.value = []
  activeAnnotation.value = null

  // 热点标注独立加载（失败不影响主内容展示）
  annotationAPI
    .listByGarment(Number(id), signal)
    .then((res) => {
      if (signal.aborted) return;
      annotations.value = (res as ApiResponse<Annotation[]>).data || []
      if (route.query.route === '1' && restoreRoute()) return
      const requested = Number(route.query.annotation)
      if (Number.isFinite(requested) && requested > 0) {
        focusAnnotationID(requested)
      }
    })
    .catch(() => {
      if (signal.aborted) return;
      annotations.value = []
    })

  const garmentID = Number(id);
  void garmentAPI.getRecommendChain(garmentID, signal).then(response => {
    if (signal.aborted) return;
    const result = response as ApiResponse<{ items: RecommendItem[] }> & { items?: RecommendItem[] };
    recommends.value = result.data?.items ?? result.items ?? [];
  }, () => {});
  if (localStorage.getItem("token")) void checkFavorite(garmentID, signal);

  try {
    const detailRes = await garmentAPI.getById(garmentID, signal);
    if (signal.aborted) return;
    modelReady.value = false;
    const detailData = detailRes as ApiResponse<Garment> | Garment
    garment.value = (detailData as ApiResponse<Garment>).data || (detailData as Garment)
  } catch {
    if (signal.aborted) return;
    garment.value = null;
  } finally {
    if (!signal.aborted) {
      loading.value = false
      const requested = Number(route.query.annotation)
      if (!routeActive.value && Number.isFinite(requested) && requested > 0) {
        void nextTick(() => {
          if (!signal.aborted) focusAnnotationID(requested);
        });
      }
    }
  }
}

watch([garment, activeAnnotation, ai.isOpen], syncAiContext, { flush: "post" });
onMounted(() => {
  ai.setDetailContextProvider(detailAiContext);
  void loadDetail(route.params.id as string);
});
onUnmounted(() => {
  detailRequest?.abort();
  ai.setDetailContextProvider();
});
watch(
  () => route.params.id,
  (id) => {
    shareOpen.value = false
    shareScreenshot.value = null
    void loadDetail(id as string)
  },
)

async function checkFavorite(id: number, signal: AbortSignal): Promise<void> {
  favoritePending.value = true;
  favoriteCheckFailed.value = false;
  try {
    const result = await favoriteAPI.check(id, signal) as ApiResponse<FavoriteCheckResult> & Partial<FavoriteCheckResult>;
    if (signal.aborted) return;
    const favored = result.data?.isFavorited ?? result.isFavorited;
    if (typeof favored === "boolean") isFavored.value = favored;
    else favoriteCheckFailed.value = true;
  } catch {
    if (!signal.aborted) favoriteCheckFailed.value = true;
  } finally {
    if (!signal.aborted) favoritePending.value = false;
  }
}

async function toggleFavorite(): Promise<void> {
  if (favoritePending.value || !detailRequest) return;
  if (!localStorage.getItem('token')) {
    void router.push({ name: "Login", query: { redirect: route.fullPath } });
    return
  }
  const id = Number(route.params.id)
  const { signal } = detailRequest;
  if (favoriteCheckFailed.value) {
    await checkFavorite(id, signal);
    return;
  }
  favoritePending.value = true;
  const wasFavored = isFavored.value;
  try {
    if (wasFavored) {
      await favoriteAPI.remove(id)
    } else {
      await favoriteAPI.add(id)
    }
    if (!signal.aborted) isFavored.value = !wasFavored;
  } catch (err: unknown) {
    console.error('收藏操作失败:', err)
  } finally {
    if (!signal.aborted) favoritePending.value = false;
  }
}
</script>

<style scoped>
.annotation-fade-enter-active,
.annotation-fade-leave-active {
  transition: opacity 180ms ease, transform 180ms ease;
}
.annotation-fade-enter-from,
.annotation-fade-leave-to {
  opacity: 0;
  transform: translateY(-6px);
}

</style>
