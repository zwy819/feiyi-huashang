<template>
  <div class="page-container">
    <!-- 页面标题 -->
    <div class="mb-8 flex flex-col items-start justify-between gap-4 sm:flex-row">
      <div>
        <h1 class="font-serif text-3xl font-bold text-mogao-lapis-800">服饰浏览</h1>
        <p class="mt-2 text-sm text-mogao-ochre-500">浏览非遗服饰数据库，探索千年衣冠之美</p>
      </div>
      <div class="flex flex-wrap items-center gap-2">
        <router-link to="/compare" class="btn-mogao-secondary text-sm">对比两件展品的做法</router-link>
        <button type="button" class="btn-mogao-secondary text-sm" :disabled="studyLoading" @click="startStudy">
          {{ studyLoading ? "正在准备…" : "研学路线" }}
        </button>
        <button
          type="button"
          @click="pickPhoto"
          class="btn-mogao-secondary flex items-center gap-1.5 text-sm"
        >
          <AppIcon name="camera" class="text-base" />
          拍照识衣
        </button>
        <button
          ref="routeTrigger"
          type="button"
          @click="openRoute"
          class="btn-mogao-primary flex items-center gap-1.5 text-sm"
        >
          <AppIcon name="route" class="text-base" />
          一句话路线
        </button>
      </div>
    </div>
    <p v-if="studyError" role="alert" class="mb-4 text-sm text-mogao-cinnabar">{{ studyError }}</p>
    <input ref="photoInput" type="file" accept="image/jpeg,image/png,image/webp" class="hidden" @change="onPhotoChange" />
    <input ref="closeUpInput" type="file" accept="image/jpeg,image/png,image/webp" class="hidden" @change="onPhotoChange($event, true)" />

    <!-- 搜索 + 筛选栏 -->
    <div class="card-mogao p-4 mb-8">
      <!-- 搜索框 -->
      <div class="mb-4">
        <input
          v-model="search"
          type="text"
          aria-label="搜索服饰名称"
          placeholder="搜索服饰名称..."
          class="w-full px-4 py-2.5 border border-mogao-ochre-200 rounded-mogao text-sm
                 focus:outline-none focus:border-mogao-cinnabar focus:ring-1 focus:ring-mogao-cinnabar-300
                 placeholder:text-mogao-ochre-400"
        />
      </div>

      <!-- 筛选行 -->
      <div class="flex flex-wrap gap-3">
        <select v-model="dynasty" aria-label="按朝代筛选" class="px-3 py-2 text-sm border border-mogao-ochre-200 rounded-mogao bg-white focus:outline-none focus:border-mogao-cinnabar text-mogao-lapis-700">
          <option v-for="opt in dynastyOptions" :key="opt" :value="opt">
            {{ opt || '全部朝代' }}
          </option>
        </select>
        <select v-model="ethnic" aria-label="按民族筛选" class="px-3 py-2 text-sm border border-mogao-ochre-200 rounded-mogao bg-white focus:outline-none focus:border-mogao-cinnabar text-mogao-lapis-700">
          <option v-for="opt in ethnicOptions" :key="opt" :value="opt">
            {{ opt || '全部民族' }}
          </option>
        </select>
        <select v-model="craft" aria-label="按工艺筛选" class="px-3 py-2 text-sm border border-mogao-ochre-200 rounded-mogao bg-white focus:outline-none focus:border-mogao-cinnabar text-mogao-lapis-700">
          <option v-for="opt in craftOptions" :key="opt" :value="opt">
            {{ opt || '全部工艺' }}
          </option>
        </select>
        <button type="button" class="btn-mogao-secondary text-xs disabled:opacity-40" aria-label="清除全部筛选条件" :disabled="!search && !dynasty && !ethnic && !craft" @click="clearFilters">
          清除筛选
        </button>
      </div>
      <p v-if="facetsFailed" role="status" class="mt-3 text-sm text-mogao-ochre-700">
        暂时无法获取筛选选项。
        <button type="button" class="underline" @click="loadFacets">重新加载</button>
      </p>
    </div>

    <!-- 服饰网格 -->
    <div
      ref="results"
      role="region"
      :aria-label="`服饰列表，第 ${page} 页`"
      :aria-busy="loading"
      tabindex="-1"
      class="relative min-h-48 scroll-mt-[calc(var(--masthead-height)+4px)] outline-none"
    >
      <p v-if="loading && hasLoaded" role="status" class="absolute -top-6 right-0 text-xs text-mogao-ochre-500">正在更新…</p>
      <Transition name="content">
        <div v-if="!hasLoaded || (loading && garments.length === 0)" class="grid grid-cols-1 sm:grid-cols-2 lg:grid-cols-3 xl:grid-cols-4 gap-6">
          <Skeleton type="card" :count="8" />
        </div>

        <div v-else-if="listError" role="alert">
          <EmptyState
            icon="warning"
            title="服饰加载失败"
            :description="listError"
            :action="{ label: '重新加载', onClick: fetchGarments }"
          />
        </div>

        <EmptyState
          v-else-if="garments.length === 0"
          icon="catalog"
          title="未找到匹配的服饰"
          description="尝试调整搜索关键词或筛选条件"
          :action="{ label: '清除筛选', onClick: clearFilters }"
        />

        <div v-else>
          <TransitionGroup name="list" tag="div" class="grid grid-cols-1 sm:grid-cols-2 lg:grid-cols-3 xl:grid-cols-4 gap-6 transition-opacity duration-150" :class="{ 'opacity-70 pointer-events-none': loading }" :inert="loading">
            <Card
              v-for="g in garments"
              :key="g.id"
              :to="`/detail/${g.id}`"
              :title="g.name"
              :subtitle="`${g.dynasty}代 · ${g.ethnic} · ${g.craft}`"
            >
              <template #cover>
                <GarmentCover :name="g.name" :image="g.image_url" class="aspect-[4/3]" />
              </template>
              <div class="flex flex-wrap gap-1.5">
                <span class="px-2 py-0.5 text-xs rounded-full bg-mogao-cinnabar-50 text-mogao-cinnabar-700">
                  {{ g.ethnic }}
                </span>
                <span class="px-2 py-0.5 text-xs rounded-full bg-mogao-malachite-50 text-mogao-malachite-700">
                  {{ g.craft }}
                </span>
                <span class="px-2 py-0.5 text-xs rounded-full bg-mogao-lapis-50 text-mogao-lapis-700">
                  {{ g.province }}
                </span>
              </div>
            </Card>
          </TransitionGroup>

          <!-- 分页 -->
          <div v-if="totalPages > 1" class="flex items-center justify-center gap-2 mt-10">
            <button
              @click="changePage(page - 1)"
              :disabled="loading || page === 1"
              class="btn-mogao-secondary text-sm disabled:opacity-40"
            >
              上一页
            </button>
            <span class="px-4 text-sm text-mogao-ochre-600">
              {{ page }} / {{ totalPages }}
            </span>
            <button
              @click="changePage(page + 1)"
              :disabled="loading || page === totalPages"
              class="btn-mogao-secondary text-sm disabled:opacity-40"
            >
              下一页
            </button>
          </div>
        </div>
      </Transition>
    </div>

    <AppSheet
      :open="photoOpen"
      title="拍照识衣"
      :z-index="70"
      content-class="absolute left-1/2 top-1/2 max-h-[88dvh] w-[calc(100%-2rem)] max-w-4xl -translate-x-1/2 -translate-y-1/2 overflow-y-auto rounded-2xl bg-mogao-leadwhite-50 p-4 shadow-2xl sm:p-5"
      @close="closePhoto"
      @focus-close="restorePhotoFocus"
    >
      <header class="flex items-start justify-between gap-3">
        <h2 class="font-serif text-2xl font-bold text-mogao-lapis-800">拍照识衣</h2>
        <button type="button" class="rounded-full p-2 hover:bg-mogao-ochre-100" aria-label="关闭拍照识衣" @click="closePhoto">
          <AppIcon name="close" />
        </button>
      </header>

      <div class="mt-4 grid gap-4 sm:grid-cols-[minmax(0,220px)_1fr]">
        <img v-if="photoPreview" :src="photoPreview" alt="本地预览的服饰照片" class="h-40 w-full rounded-xl bg-mogao-ochre-100 object-contain sm:h-48" />
        <div class="min-w-0 space-y-3 rounded-xl border border-mogao-ochre-200 bg-white p-4 text-sm">
          <p v-if="photoError" role="alert" class="text-mogao-cinnabar-700">{{ photoError }}</p>
          <p v-if="photoPreparing" role="status" class="text-mogao-ochre-700">正在准备图片…</p>
          <p v-else-if="photoLoading" role="status" class="text-mogao-ochre-700">正在识别图片并匹配馆藏…</p>
          <template v-else-if="visionResult">
            <section>
              <h3 class="font-semibold text-mogao-lapis-800">图中可见特征</h3>
              <ul v-if="visionResult.attributes.visible?.length" class="mt-1 list-disc pl-5">
                <li v-for="feature in visionResult.attributes.visible" :key="feature">{{ feature }}</li>
              </ul>
              <p v-else class="mt-1">{{ visionResult.attributes.description || "未提取到足够清晰的特征。" }}</p>
            </section>
            <section v-if="visionAttributes.length">
              <h3 class="font-semibold text-mogao-lapis-800">模型推测</h3>
              <p class="mt-1">{{ visionAttributes.join(" · ") }}</p>
            </section>
          </template>
          <p v-else-if="!photoError" class="text-mogao-lapis-700">确认后将图片发送给百炼识别。</p>
          <div class="flex flex-wrap gap-2">
            <button v-if="photoPreview && !photoLoading && !visionResult" type="button" class="btn-mogao-primary text-xs" @click="identifyPhoto()">确认识别</button>
            <button type="button" class="btn-mogao-secondary text-xs" @click="pickPhoto">重拍或换图</button>
            <button v-if="visionResult" type="button" class="btn-mogao-secondary text-xs" @click="filterManually">手动筛选</button>
          </div>
        </div>
      </div>

      <section v-if="visionResult?.follow_up || closeUpPreview || visionResult?.refinement" class="mt-4 space-y-2 rounded-xl border border-mogao-ochre-200 bg-white p-4 text-sm">
        <h3 class="font-semibold text-mogao-lapis-800">用局部补拍核对馆藏</h3>
        <p v-if="visionResult?.follow_up">{{ visionResult.follow_up }}</p>
        <img v-if="closeUpPreview" :src="closeUpPreview" alt="本地预览的补拍照片" class="h-32 w-full rounded-lg object-contain" />
        <div v-if="visionResult?.follow_up" class="flex flex-wrap gap-2">
          <button type="button" class="btn-mogao-secondary text-xs" :disabled="photoLoading || photoPreparing" @click="closeUpInput?.click()">
            {{ closeUpPreview ? "更换补拍照片" : "选择补拍照片" }}
          </button>
          <button v-if="closeUpPreview" type="button" class="btn-mogao-primary text-xs" :disabled="photoLoading || photoPreparing" @click="identifyPhoto(true)">
            确认识别补拍
          </button>
        </div>
        <div v-if="visionResult?.refinement" class="space-y-1" aria-live="polite">
          <p v-if="visionResult.refinement.observed?.length">补拍可见：{{ visionResult.refinement.observed.join("、") }}</p>
          <p v-if="!visionResult.refinement.current">两张照片仍缺少能对应馆藏的细节。</p>
          <p v-else-if="!visionResult.refinement.previous">补拍后找到候选「{{ visionResult.refinement.current }}」。</p>
          <p v-else-if="visionResult.refinement.previous !== visionResult.refinement.current">
            首选由「{{ visionResult.refinement.previous }}」调整为「{{ visionResult.refinement.current }}」。
          </p>
          <p v-else>首选仍为「{{ visionResult.refinement.current }}」。</p>
          <p v-if="visionResult.refinement.matches?.length">首选与补拍新增的相符特征：{{ visionResult.refinement.matches.join("、") }}。</p>
          <p v-else-if="visionResult.refinement.current">补拍未提供与首选档案相符的新增特征。</p>
        </div>
      </section>

      <section v-if="visionCandidates.length" class="mt-5">
        <h3 class="text-sm font-semibold text-mogao-lapis-800">馆藏候选</h3>
        <div class="mt-3 grid gap-3 sm:grid-cols-3">
          <article v-for="item in visionCandidates" :key="item.garment_id" class="min-w-0 overflow-hidden rounded-xl border border-mogao-ochre-200 bg-white">
            <GarmentCover :name="item.name" :image="item.image_url" class="aspect-[4/3]" />
            <div class="space-y-2 p-3 text-xs">
              <h4 class="font-serif text-sm font-semibold text-mogao-lapis-800">{{ item.name }}</h4>
              <p class="text-mogao-ochre-700">{{ item.ethnic }} · {{ item.craft }} · {{ item.province }}</p>
              <div v-if="item.visible_matches?.length">
                <p class="font-medium text-mogao-lapis-800">照片与档案共有的特征</p>
                <ul class="mt-1 flex flex-wrap gap-1">
                  <li v-for="feature in item.visible_matches" :key="feature" class="rounded-full bg-mogao-malachite-50 px-2 py-1 text-mogao-malachite-800">
                    {{ feature }}
                  </li>
                </ul>
              </div>
              <p v-if="item.reason" class="text-mogao-lapis-700">{{ item.reason }}</p>
              <button type="button" class="btn-mogao-secondary text-xs" @click="openCandidate(item.garment_id, item.name)">查看详情并追问</button>
              <label class="flex items-center gap-2">
                <input v-model="compareIds" type="checkbox" :value="item.garment_id" :disabled="compareIds.length === 2 && !compareIds.includes(item.garment_id)" />
                加入对照
              </label>
            </div>
          </article>
        </div>
        <div v-if="compared.length === 2" class="mt-4 overflow-x-auto">
          <router-link :to="{ name: 'Compare', query: { left: compared[0].garment_id, right: compared[1].garment_id } }" class="btn-mogao-primary mb-3 inline-block text-sm">
            在 3D 中对比这两件展品
          </router-link>
          <table class="w-full text-left text-xs">
            <caption class="mb-2 text-left font-semibold text-mogao-lapis-800">馆藏档案对照</caption>
            <thead><tr><th scope="col">属性</th><th v-for="item in compared" :key="item.garment_id" scope="col">{{ item.name }}</th></tr></thead>
            <tbody>
              <tr v-for="[key, label] in comparisonFields" :key="key" class="border-t border-mogao-ochre-200">
                <th scope="row" class="py-2 pr-1 font-medium">{{ label }}</th>
                <td v-for="item in compared" :key="item.garment_id" class="p-2">{{ item[key] || "未记录" }}</td>
              </tr>
            </tbody>
          </table>
        </div>
      </section>
      <p v-else-if="visionResult" class="mt-4 rounded-lg bg-mogao-ochre-50 px-3 py-2 text-sm">没有找到足够接近的馆藏。可以换一张清晰照片，或按民族与工艺筛选。</p>
    </AppSheet>

    <AppSheet
      :open="routeOpen"
      title="一句话生成参观路线"
      :z-index="70"
      content-class="absolute left-1/2 top-1/2 max-h-[88dvh] w-[calc(100%-2rem)] max-w-3xl -translate-x-1/2 -translate-y-1/2 overflow-y-auto rounded-2xl bg-mogao-leadwhite-50 p-5 shadow-2xl"
      @close="closeRoute"
      @focus-open="focusRouteInput"
      @focus-close="restoreRouteFocus"
    >
      <div class="flex items-start justify-between gap-3">
              <div>
                <h2 class="font-serif text-2xl font-bold text-mogao-lapis-800">一句话生成参观路线</h2>
                <p class="mt-1 text-xs text-mogao-ochre-500">告诉织语你有多少时间、喜欢什么工艺，生成可逐站执行的 3D 路线。</p>
              </div>
              <button type="button" class="rounded-full p-2 text-mogao-ochre-500 hover:bg-mogao-ochre-100" aria-label="关闭路线规划" @click="closeRoute">
                <AppIcon name="close" />
              </button>
      </div>

      <form class="mt-4 flex flex-col gap-2 sm:flex-row" @submit.prevent="generateRoute">
              <input
                ref="routeInput"
                v-model="routeQuery"
                type="text"
                aria-label="参观时间与兴趣"
                maxlength="200"
                class="min-w-0 flex-1 rounded-xl border border-mogao-ochre-300 bg-white px-3.5 py-2.5 text-sm text-mogao-lapis-800 placeholder:text-mogao-ochre-400 focus:border-mogao-gold-500 focus:outline-none focus:ring-2 focus:ring-mogao-gold-200"
                placeholder="例如：我有40分钟，喜欢刺绣和银饰，想看最有代表性的"
              />
              <button
                type="submit"
                class="btn-mogao-primary shrink-0 text-sm disabled:opacity-40"
                :disabled="routeLoading || !routeQuery.trim()"
              >
                {{ routeLoading ? '规划中…' : '生成路线' }}
              </button>
      </form>

      <p v-if="routeLoading" role="status" class="sr-only">正在生成参观路线…</p>
      <p v-if="routeError" role="alert" class="mt-3 rounded-lg bg-mogao-cinnabar-50 px-3 py-2 text-xs text-mogao-cinnabar-700">
              {{ routeError }}
      </p>

      <template v-if="routePlan">
              <div class="mt-4 flex items-center justify-between gap-3 border-b border-mogao-ochre-200 pb-2">
                <h3 class="font-serif text-lg font-semibold text-mogao-lapis-800">{{ routePlan.title }}</h3>
                <span class="text-xs text-mogao-ochre-500">共 {{ routePlan.stops.length }} 站 · 约 {{ routePlan.total_minutes }} 分钟</span>
              </div>
              <div class="mt-3 space-y-2">
                <div
                  v-for="stop in routePlan.stops"
                  :key="stop.order"
                  class="flex items-start gap-3 rounded-xl border border-mogao-ochre-200 bg-white p-3"
                >
                  <GarmentCover :name="stop.name" :image="stop.image_url" class="aspect-[4/3] w-20 shrink-0 rounded-md sm:w-24" />
                  <div class="min-w-0 flex-1">
                    <div class="flex flex-wrap items-baseline gap-x-2 gap-y-1">
                      <div class="flex items-start gap-1.5">
                        <span class="flex h-5 w-5 shrink-0 items-center justify-center rounded-full bg-mogao-cinnabar text-xs font-semibold text-white">{{ stop.order }}</span>
                        <span class="font-serif text-sm font-semibold text-mogao-lapis-800">{{ stop.name }}</span>
                      </div>
                      <span class="text-[11px] text-mogao-ochre-500">{{ stop.ethnic }} · {{ stop.craft }} · {{ stop.duration_min }} 分钟</span>
                    </div>
                    <p class="mt-1 text-xs text-mogao-lapis-600">3D 热点：{{ stop.annotation_title }}</p>
                    <p class="mt-1 text-[11px] text-mogao-gold-700">{{ stop.reason }}</p>
                  </div>
                </div>
              </div>
              <div class="mt-4 flex items-center justify-between gap-3">
                <p class="text-[11px] leading-relaxed text-mogao-ochre-500">路线按馆藏与热点生成；进入详情后可逐站镜头飞行、语音讲解，随时退出。</p>
                <button type="button" class="btn-mogao-primary shrink-0 text-sm" @click="startRoute">开始路线</button>
              </div>
      </template>
      <p v-else-if="!routeLoading && !routeError" class="mt-4 text-xs leading-relaxed text-mogao-ochre-500">
              试试：“我有 30 分钟，想看蜡染和银饰”“第一次来，想看最有代表性的 5 件”。
      </p>
    </AppSheet>
  </div>
</template>

<script setup lang="ts">
import AppIcon from "@/components/Common/AppIcon.vue";
import { computed, nextTick, ref, watch, onMounted, onBeforeUnmount, type Ref, type ComputedRef } from "vue";
import { useRoute, useRouter, type LocationQueryRaw } from "vue-router";
import { exploreScrollTop } from "@/router";
import { garmentAPI } from '@/services/api'
import { aiAPI } from '@/services/ai'
import { tourAPI, visitTourStop, type TourPlan } from "@/services/tour";
import { loadStudyStation, readStudyProgress, saveStudyProgress, studyLocation } from "@/services/studyTour";
import { useDebounce } from '@/composables'
import { useAiChat } from "@/composables/useAiChat";
import Card from '@/components/Common/Card.vue'
import Skeleton from '@/components/Common/Skeleton.vue'
import EmptyState from '@/components/Common/EmptyState.vue'
import GarmentCover from "@/components/Common/GarmentCover.vue";
import AppSheet from "@/components/Common/AppSheet.vue";
import type { GarmentListItem } from '@/types/garment'
import type { GarmentFacets } from "@/types/api";
import type { AiVisionResult } from '@/types/ai'

const garments: Ref<GarmentListItem[]> = ref([])
const loading: Ref<boolean> = ref(true)
const hasLoaded = ref(false);
const listError = ref("");
const total: Ref<number> = ref(0)
let listRequest: AbortController | null = null;
let facetsRequest: AbortController | null = null;
onBeforeUnmount(() => {
  listRequest?.abort();
  facetsRequest?.abort();
});

const route = useRoute();
const router = useRouter();
const studyLoading = ref(false);
const studyError = ref("");
const studyRequest = new AbortController();
onBeforeUnmount(() => studyRequest.abort());

async function startStudy() {
  if (studyLoading.value) return;
  studyLoading.value = true;
  studyError.value = "";
  try {
    const progress = readStudyProgress() ?? await loadStudyStation("diagnosis", studyRequest.signal);
    if (studyRequest.signal.aborted) return;
    saveStudyProgress(progress);
    await router.push(studyLocation(progress));
  } catch (cause) {
    if (!studyRequest.signal.aborted) studyError.value = cause instanceof Error ? cause.message : "无法开始研学路线";
  } finally {
    studyLoading.value = false;
  }
}
const results = ref<HTMLElement | null>(null);
const page = computed(() => {
  const value = Number(queryValue("page"));
  return Number.isSafeInteger(value) && value > 0 ? value : 1;
});

async function changePage(value: number) {
  const failure = await updateQuery({ page: value > 1 ? value : undefined });
  if (failure || route.name !== "Explore" || page.value !== value) return;
  results.value?.focus({ preventScroll: true });
  results.value?.scrollIntoView({ block: "start", behavior: "instant" });
}

const routeSearch = computed(() => queryValue("search"));
const search = ref(routeSearch.value);
const dynasty = filterValue("dynasty");
const ethnic = filterValue("ethnic");
const craft = filterValue("craft");
const facets = ref<GarmentFacets>({ dynasties: [], ethnics: [], crafts: [] });
const facetsFailed = ref(false);
const dynastyOptions = computed(() => filterOptions(facets.value.dynasties, dynasty.value));
const ethnicOptions = computed(() => filterOptions(facets.value.ethnics, ethnic.value));
const craftOptions = computed(() => filterOptions(facets.value.crafts, craft.value));

const debouncedSearch = useDebounce(search, 400);
watch(routeSearch, value => { search.value = value; });
watch(debouncedSearch, value => {
  if (value.trim() !== routeSearch.value) {
    void updateQuery({ search: value.trim() || undefined, page: undefined }, true);
  }
});

const totalPages: ComputedRef<number> = computed(() => Math.ceil(total.value / 12))

const ai = useAiChat();
const photoInput = ref<HTMLInputElement | null>(null)
const closeUpInput = ref<HTMLInputElement | null>(null);
const photoOpen = ref(false)
const photoPreparing = ref(false);
const photoLoading = ref(false)
const photoError = ref('')
const photoPreview = ref('')
const closeUpPreview = ref("");
const visionResult = ref<AiVisionResult | null>(null)
const compareIds = ref<number[]>([]);
const visionCandidates = computed(() => visionResult.value?.candidates?.slice(0, 3) ?? []);
const compared = computed(() => visionCandidates.value.filter(item => compareIds.value.includes(item.garment_id)));
const comparisonFields = [["ethnic", "民族"], ["craft", "工艺"], ["pattern", "纹样"], ["dynasty", "朝代"], ["province", "地域"]] as const;
let photoRequest: AbortController | null = null;
let photoSelection = 0;
let photoTrigger: HTMLElement | null = null;
const routeOpen = ref(false)
const routeLoading = ref(false)
const routeError = ref('')
const routeQuery = ref('我有40分钟，喜欢刺绣和银饰，想看最有代表性的')
const routePlan = ref<TourPlan | null>(null)
const routeTrigger = ref<HTMLButtonElement | null>(null);
const routeInput = ref<HTMLInputElement | null>(null);
let routeRequest: AbortController | null = null;
onBeforeUnmount(closeRoute);
watch(routeQuery, () => {
  cancelRouteRequest();
  routePlan.value = null;
  routeError.value = "";
});

const visionAttributes = computed(() => {
  if (!visionResult.value) return []
  const attrs = visionResult.value.attributes
  return [
    { label: '民族', value: attrs.ethnic },
    { label: '工艺', value: attrs.craft },
    { label: '纹样', value: attrs.pattern },
    { label: '朝代', value: attrs.dynasty },
  ].filter(item => item.value).map(item => `${item.label}：${item.value}`);
})

function pickPhoto(): void {
  if (!photoOpen.value) photoTrigger = document.activeElement instanceof HTMLElement ? document.activeElement : null;
  photoInput.value?.click()
}

async function preparePhoto(file: File): Promise<string> {
  const image = await createImageBitmap(file, { imageOrientation: "from-image" });
  let upload: Blob;
  try {
    const scale = Math.min(1, 1600 / Math.max(image.width, image.height));
    const canvas = document.createElement("canvas");
    canvas.width = Math.max(1, Math.round(image.width * scale));
    canvas.height = Math.max(1, Math.round(image.height * scale));
    const context = canvas.getContext("2d", { alpha: false });
    if (!context) throw new Error("无法处理图片");
    context.fillStyle = "#fff";
    context.fillRect(0, 0, canvas.width, canvas.height);
    context.imageSmoothingQuality = "high";
    context.drawImage(image, 0, 0, canvas.width, canvas.height);
    upload = await encodePhoto(canvas, "image/jpeg");
    if (file.type === "image/png" && upload.size > file.size) {
      const png = await encodePhoto(canvas, "image/png");
      if (png.size < upload.size) upload = png;
    }
  } finally {
    image.close();
  }
  return new Promise<string>((resolve, reject) => {
    const reader = new FileReader();
    reader.onload = () => resolve(String(reader.result));
    reader.onerror = () => reject(reader.error);
    reader.readAsDataURL(upload);
  });
}

function encodePhoto(canvas: HTMLCanvasElement, type: "image/jpeg" | "image/png"): Promise<Blob> {
  return new Promise((resolve, reject) => {
    canvas.toBlob(blob => {
      if (blob) resolve(blob);
      else reject(new Error("无法编码图片"));
    }, type, 0.9);
  });
}

async function onPhotoChange(event: Event, closeUp = false): Promise<void> {
  const input = event.target as HTMLInputElement
  const file = input.files?.[0]
  input.value = ''
  if (!file) return
  photoRequest?.abort();
  photoRequest = null;
  const selection = ++photoSelection;
  photoOpen.value = true;
  photoPreparing.value = false;
  photoLoading.value = false;
  photoError.value = "";
  closeUpPreview.value = "";
  if (!closeUp) {
    photoPreview.value = "";
    visionResult.value = null;
    compareIds.value = [];
  }
  if (!["image/jpeg", "image/png", "image/webp"].includes(file.type)) {
    photoError.value = '请选择图片文件（JPG/PNG/WebP）。'
    return
  }
  if (file.size > 20 * 1024 * 1024) {
    photoError.value = "图片不能超过 20 MB，请压缩后再试。";
    return
  }

  photoPreparing.value = true;
  try {
    const preview = await preparePhoto(file);
    if (selection === photoSelection) {
      if (closeUp) closeUpPreview.value = preview;
      else photoPreview.value = preview;
    }
  } catch {
    if (selection === photoSelection) photoError.value = "无法读取图片，请换图重试。";
  } finally {
    if (selection === photoSelection) photoPreparing.value = false;
  }
}

async function identifyPhoto(closeUp = false): Promise<void> {
  const preview = closeUp ? closeUpPreview.value : photoPreview.value;
  const original = closeUp ? visionResult.value?.attributes : undefined;
  if (!preview || photoRequest || (closeUp && !original)) return;
  const request = new AbortController();
  photoRequest = request;
  photoLoading.value = true;
  photoError.value = "";
  try {
    const result = await aiAPI.visionSearch(preview, request.signal, original);
    if (photoRequest === request) {
      visionResult.value = result;
      compareIds.value = [];
    }
  } catch (error) {
    if (photoRequest === request) photoError.value = error instanceof Error ? error.message : "图片识别失败，请重试。";
  } finally {
    if (photoRequest === request) {
      photoRequest = null;
      photoLoading.value = false;
    }
  }
}

function closePhoto(): void {
  photoSelection++;
  photoRequest?.abort();
  photoRequest = null;
  photoOpen.value = false;
  photoPreparing.value = false;
  photoLoading.value = false;
  photoPreview.value = "";
  closeUpPreview.value = "";
  visionResult.value = null;
}

onBeforeUnmount(closePhoto);

function restorePhotoFocus(event: Event): void {
  event.preventDefault();
  photoTrigger?.focus({ preventScroll: true });
}

function filterManually(): void {
  photoTrigger = document.querySelector<HTMLElement>('[aria-label="搜索服饰名称"]');
  closePhoto();
}

async function openCandidate(garmentID: number, name: string): Promise<void> {
  const attributes = visionResult.value?.attributes;
  const observed = (attributes?.visible?.slice(0, 4).join("、") || attributes?.description || "").slice(0, 180);
  const details = visionResult.value?.refinement?.observed?.slice(0, 4).join("、").slice(0, 180);
  closePhoto();
  await router.push(`/detail/${garmentID}`);
  ai.prefilledQuestion.value = [
    observed ? `照片中可见${observed}。` : "",
    details ? `补拍可见${details}。` : "",
    `图中服饰为什么像「${name}」？馆藏资料证实了哪些工艺，3D 模型上应重点看哪处纹样？`,
  ].join("").slice(0, 500);
  ai.open();
}

function openRoute(): void {
  routeOpen.value = true
}

function cancelRouteRequest(): void {
  routeRequest?.abort();
  routeRequest = null;
  routeLoading.value = false;
}

function closeRoute(): void {
  cancelRouteRequest();
  routeOpen.value = false;
}

function focusRouteInput(event: Event): void {
  event.preventDefault();
  routeInput.value?.focus({ preventScroll: true });
}

function restoreRouteFocus(event: Event): void {
  event.preventDefault();
  routeTrigger.value?.focus({ preventScroll: true });
}

async function generateRoute(): Promise<void> {
  const query = routeQuery.value.trim();
  if (!query || routeRequest) return;
  const request = new AbortController();
  routeRequest = request;
  routeLoading.value = true;
  routeError.value = "";
  routePlan.value = null;
  try {
    const plan = await tourAPI.plan(query, request.signal);
    if (routeRequest === request) routePlan.value = plan;
  } catch (error) {
    if (routeRequest === request) {
      routeError.value = error instanceof Error ? error.message : "路线生成失败，请稍后重试。";
    }
  } finally {
    if (routeRequest === request) {
      routeRequest = null;
      routeLoading.value = false;
    }
  }
}

function startRoute(): void {
  const plan = routePlan.value
  if (!plan || !plan.stops.length) return
  closeRoute();
  void router.push(visitTourStop(plan));
}

function clearFilters(): void {
  search.value = "";
  void updateQuery({ search: undefined, dynasty: undefined, ethnic: undefined, craft: undefined, page: undefined });
}

function queryValue(key: string): string {
  const value = route.query[key];
  return typeof value === "string" ? value : "";
}

function updateQuery(changes: LocationQueryRaw, replace = false) {
  return router.push({ query: { ...route.query, ...changes }, replace });
}

function filterValue(key: "dynasty" | "ethnic" | "craft") {
  return computed({
    get: () => queryValue(key),
    set(value: string) {
      void updateQuery({ [key]: value || undefined, search: search.value.trim() || undefined, page: undefined });
    },
  });
}

function filterOptions(values: string[], selected: string): string[] {
  return selected && !values.includes(selected) ? ["", ...values, selected] : ["", ...values];
}

async function loadFacets(): Promise<void> {
  if (facetsRequest) return;
  const request = new AbortController();
  facetsRequest = request;
  facetsFailed.value = false;
  try {
    const { data } = await garmentAPI.facets(request.signal);
    if (!request.signal.aborted) facets.value = data;
  } catch {
    if (!request.signal.aborted) facetsFailed.value = true;
  } finally {
    facetsRequest = null;
  }
}

async function fetchGarments(): Promise<void> {
  if (route.name !== "Explore") return;
  listRequest?.abort();
  const request = new AbortController();
  listRequest = request;
  listError.value = "";
  loading.value = true
  try {
    const result = await garmentAPI.list({
      page: page.value,
      limit: 12,
      search: routeSearch.value || undefined,
      dynasty: dynasty.value || undefined,
      ethnic: ethnic.value || undefined,
      craft_tag: craft.value || undefined,
    }, request.signal);
    if (request.signal.aborted) return;
    const { data } = result;
    total.value = data.total || 0;
    if (page.value > Math.max(1, totalPages.value)) {
      void updateQuery({ page: totalPages.value > 1 ? totalPages.value : undefined }, true);
      return;
    }
    garments.value = data.items || [];
  } catch {
    if (request.signal.aborted) return;
    garments.value = [];
    total.value = 0;
    listError.value = "暂时无法获取服饰，请检查网络后重试。";
  } finally {
    if (request === listRequest && !request.signal.aborted) {
      listRequest = null;
      loading.value = false;
      hasLoaded.value = true;
    }
  }
  if (exploreScrollTop !== undefined && !listError.value) {
    await nextTick();
    if (route.name === "Explore" && !request.signal.aborted) {
      window.scrollTo({ top: exploreScrollTop, behavior: "instant" });
    }
  }
}

watch([page, routeSearch, dynasty, ethnic, craft], fetchGarments);

onMounted(() => {
  void loadFacets();
  void fetchGarments();
});
</script>
