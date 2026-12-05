<template>
  <div>
    <!-- 首屏 Hero -->
    <section class="relative overflow-hidden bg-gradient-to-b from-mogao-lapis-900 via-mogao-lapis-800 to-mogao-lapis-700 text-white">
      <!-- 装饰底纹 -->
      <div class="absolute inset-0 opacity-5">
        <div class="absolute top-10 left-10 w-64 h-64 rounded-full bg-mogao-gold blur-3xl" />
        <div class="absolute bottom-10 right-10 w-96 h-96 rounded-full bg-mogao-cinnabar blur-3xl" />
      </div>

      <div class="relative mx-auto grid max-w-7xl items-center gap-8 px-4 py-10 sm:px-6 lg:grid-cols-2 lg:gap-14 lg:px-8 lg:py-16">
        <div>
          <h1 class="mb-4 font-serif text-4xl font-bold tracking-wide md:text-6xl">
            非遗华裳
          </h1>
          <p class="text-lg md:text-xl text-mogao-leadwhite-300 mb-8 max-w-2xl mx-auto leading-relaxed">
            以数字技术重现千年织造智慧，探索中国非物质文化遗产服饰的纹样之美、工艺之精、文化之魂
          </p>
          <div class="flex flex-wrap gap-4">
            <router-link to="/explore" class="btn-mogao-primary !bg-mogao-gold !text-mogao-lapis-900 hover:!bg-mogao-gold-400">
              浏览服饰库
            </router-link>
            <router-link to="/statistics" class="btn-mogao-secondary !border-mogao-leadwhite-300 !text-mogao-leadwhite-100 hover:!bg-white/10">
              查看地理分布
            </router-link>
          </div>

          <!-- AI 导览提问框 -->
          <form class="mt-7 max-w-2xl" @submit.prevent="askAi">
            <div class="flex items-center gap-2 rounded-full border border-white/20 bg-white/10 p-1.5 pl-4 backdrop-blur-sm focus-within:border-mogao-gold-400">
              <span class="font-serif text-mogao-gold-300">织</span>
              <input
                v-model="aiQuestion"
                maxlength="200"
                class="min-w-0 flex-1 bg-transparent text-sm text-white placeholder:text-mogao-leadwhite-300/70 focus:outline-none"
                placeholder="问织语：想找一件适合秋天婚礼的刺绣服饰…"
                aria-label="向织语提问"
              />
              <button
                type="submit"
                class="shrink-0 rounded-full bg-mogao-gold px-4 py-2 text-xs font-semibold text-mogao-lapis-900 hover:bg-mogao-gold-400 disabled:opacity-50"
                :disabled="!aiQuestion.trim() || isStreaming"
              >
                {{ isStreaming ? "回答中…" : "问织语" }}
              </button>
            </div>
            <div class="mt-3 flex flex-wrap gap-2">
              <button
                v-for="example in aiExamples"
                :key="example"
                type="button"
                class="rounded-full border border-white/15 px-3 py-1.5 text-[11px] text-mogao-leadwhite-200 enabled:hover:border-mogao-gold-400 enabled:hover:text-white disabled:opacity-50 transition-colors"
                :disabled="isStreaming"
                @click="askExample(example)"
              >
                {{ example }}
              </button>
            </div>
          </form>
        </div>
        <div class="overflow-hidden rounded-2xl border border-white/20 bg-mogao-lapis-900/60">
          <div class="relative aspect-[4/3] overflow-hidden bg-mogao-ochre-100">
            <ModelViewer
              v-if="showModel && modelPath"
              :model-path="modelPath"
              :auto-rotate="true"
              class="absolute inset-0 !h-full"
            />
            <GarmentCover
              v-else
              :name="featuredGarmentName"
              :image="featuredGarment?.image_url"
              priority
              class="absolute inset-0"
            />
          </div>
          <div class="flex flex-wrap items-center justify-between gap-3 p-4">
            <div>
              <h2 class="font-serif text-xl font-semibold">{{ featuredGarmentName }}</h2>
              <p class="text-xs text-mogao-leadwhite-300">贵州 · 蜡染与刺绣</p>
            </div>
            <button type="button" class="btn-mogao-primary !bg-mogao-gold !text-mogao-lapis-900" @click="showModel = !showModel">
              {{ showModel ? "查看封面" : "查看 3D" }}
            </button>
          </div>
        </div>
      </div>
    </section>

    <!-- 每日一服 -->
    <section class="page-container" :aria-busy="loading">
      <div class="text-center mb-10">
        <h2 class="title-mogao font-serif text-2xl md:text-3xl font-bold text-mogao-lapis-800">
          每日一服
        </h2>
        <p class="mt-3 text-sm text-mogao-ochre-600">
          每天一件非遗服饰，走近中华衣冠之美
        </p>
        <time v-if="dailyDateLabel" :datetime="dailyPickDate" class="mt-1 block text-xs text-mogao-ochre-400">
          {{ dailyDateLabel }}
        </time>
      </div>

      <!-- 加载中 -->
      <div v-if="loading" class="loading-placeholder card-mogao mx-auto max-w-2xl overflow-hidden" aria-hidden="true">
        <div class="aspect-video animate-pulse bg-mogao-ochre-100" />
        <div class="space-y-4 p-6">
          <div class="h-14 w-1/3 animate-pulse rounded bg-mogao-ochre-100" />
          <div class="grid grid-cols-2 gap-3 md:grid-cols-4">
            <div v-for="item in 4" :key="item" class="h-16 animate-pulse rounded bg-mogao-ochre-100" />
          </div>
        </div>
      </div>

      <!-- 每日一服卡片 -->
      <div v-else-if="dailyGarment" class="max-w-2xl mx-auto card-mogao overflow-hidden">
        <div id="daily-garment-preview" class="relative aspect-video">
          <ModelViewer
            v-if="showDailyModel && dailyModelPath"
            :model-path="dailyModelPath"
            :show-background-picker="false"
            class="!absolute inset-0 !h-full !rounded-none"
          >
            <template #fallback>
              <GarmentCover :name="dailyGarment.name" :image="dailyGarment.image_url" class="h-full" />
            </template>
          </ModelViewer>
          <GarmentCover v-else :name="dailyGarment.name" :image="dailyGarment.image_url" class="h-full" />
        </div>

        <div class="p-6">
          <div class="flex items-start justify-between mb-4">
            <div>
              <h3 class="font-serif text-2xl font-bold text-mogao-lapis-800">
                {{ dailyGarment.name }}
              </h3>
              <p class="text-sm text-mogao-ochre-500 mt-1">
                {{ dailyGarment.dynasty }}代 · {{ dailyGarment.ethnic }} · {{ dailyGarment.province }}
              </p>
            </div>
            <div class="flex flex-wrap justify-end gap-2">
              <button
                v-if="dailyModelPath"
                type="button"
                class="btn-mogao-secondary text-sm"
                aria-controls="daily-garment-preview"
                @click="showDailyModel = !showDailyModel"
              >
                {{ showDailyModel ? "查看封面" : "查看 3D" }}
              </button>
              <router-link
                :to="`/detail/${dailyGarment.id}`"
                class="btn-mogao-secondary text-sm"
              >
                查看详情
              </router-link>
            </div>
          </div>

          <div class="grid grid-cols-2 md:grid-cols-4 gap-3 text-sm">
            <div class="bg-mogao-ochre-50 p-3 rounded">
              <span class="text-mogao-ochre-500 text-xs">工艺</span>
              <p class="text-mogao-lapis-700 font-medium mt-0.5">{{ dailyGarment.craft }}</p>
            </div>
            <div class="bg-mogao-ochre-50 p-3 rounded">
              <span class="text-mogao-ochre-500 text-xs">材质</span>
              <p class="text-mogao-lapis-700 font-medium mt-0.5">{{ dailyGarment.material }}</p>
            </div>
            <div class="bg-mogao-ochre-50 p-3 rounded">
              <span class="text-mogao-ochre-500 text-xs">纹样</span>
              <p class="text-mogao-lapis-700 font-medium mt-0.5">{{ dailyGarment.pattern }}</p>
            </div>
            <div class="bg-mogao-ochre-50 p-3 rounded">
              <span class="text-mogao-ochre-500 text-xs">寓意</span>
              <p class="text-mogao-lapis-700 font-medium mt-0.5 line-clamp-2">{{ dailyGarment.cultural_meaning }}</p>
            </div>
          </div>
        </div>
      </div>
      <div v-else class="card-mogao mx-auto max-w-2xl" role="status">
        <EmptyState
          v-if="dailyError"
          title="暂时无法加载每日一服"
          :action="{ label: '重新加载', onClick: loadDaily }"
        />
        <EmptyState
          v-else
          title="今日暂无推荐服饰"
          :action="{ label: '浏览馆藏', to: '/explore' }"
        />
      </div>
    </section>

    <!-- 用户贡献 -->
    <UserContributions />

    <!-- 模块入口 -->
    <section class="bg-mogao-leadwhite-100 py-16">
      <div class="max-w-7xl mx-auto px-4 sm:px-6 lg:px-8">
        <h2 class="text-center title-mogao font-serif text-2xl font-bold text-mogao-lapis-800 mb-10">
          探索非遗服饰
        </h2>
        <div class="grid grid-cols-1 md:grid-cols-2 lg:grid-cols-4 gap-6">
          <router-link
            v-for="item in exploreModules"
            :key="item.to"
            :to="item.to"
            class="block group"
          >
            <div class="card-mogao p-6 text-center h-full hover:shadow-mogao-lg transition-shadow">
              <AppIcon :name="item.icon" class="mb-3 text-4xl" :class="item.color" />
              <h3 class="font-serif text-lg font-semibold text-mogao-lapis-800 mb-2 group-hover:text-mogao-cinnabar transition-colors">
                {{ item.title }}
              </h3>
              <p class="text-sm text-mogao-ochre-500">{{ item.desc }}</p>
            </div>
          </router-link>
        </div>
      </div>
    </section>
  </div>
</template>

<script setup lang="ts">
import AppIcon from "@/components/Common/AppIcon.vue";
import type { IconName } from "@/components/Common/iconPaths";
import { computed, defineAsyncComponent, ref, onBeforeUnmount, onMounted, type Ref } from "vue";
import { garmentAPI } from '@/services/api'
import EmptyState from "@/components/Common/EmptyState.vue";
import GarmentCover from "@/components/Common/GarmentCover.vue";
import UserContributions from '@/components/UserContributions/UserContributions.vue'
import { useAiChat } from '@/composables/useAiChat'
import type { Garment } from '@/types/garment'

interface ExploreModule {
  icon: IconName;
  title: string
  desc: string
  to: string
  color: string
}

const dailyGarment: Ref<Garment | null> = ref(null)
const dailyPickDate = ref("");
const dailyDateLabel = computed(() => dailyPickDate.value.replace(/^(\d{4})-(\d{2})-(\d{2})$/, "$1年$2月$3日"));
const loading: Ref<boolean> = ref(true)
const dailyError = ref(false);
let dailyRequest: AbortController | null = null;
const aiQuestion: Ref<string> = ref('')
const ai = useAiChat();
const { isStreaming } = ai;
const ModelViewer = defineAsyncComponent(() => import("@/components/3D/ModelViewer.vue"));
const showModel = ref(false);
const featuredGarmentName = "苗族百褶裙";
const featuredGarment = ref<Garment | null>(null);
const modelPath = `/models/${encodeURIComponent(featuredGarmentName)}.glb`;
const showDailyModel = ref(false);
const dailyModelPath = computed(() => {
  const garment = dailyGarment.value;
  return garment?.model_id ? `/api/models/${garment.model_id}/file` : garment?.model_url?.trim();
});

const aiExamples: string[] = [
  '秋天婚礼，想要刺绣元素',
  '苗族百褶裙为什么有这么多褶？',
  '哪个省的馆藏最多？',
]

function askAi(): void {
  const question = aiQuestion.value.trim()
  if (!question || isStreaming.value) return
  aiQuestion.value = ''
  ai.open({ page: 'home' })
  void ai.ask(question)
}

function askExample(example: string): void {
  aiQuestion.value = example
  askAi()
}

const exploreModules: ExploreModule[] = [
  { icon: "catalog", title: "服饰浏览", desc: "按朝代、民族、工艺筛选", to: "/explore", color: "text-mogao-cinnabar" },
  { icon: "mapPin", title: "地理分布", desc: "查看全国非遗服饰分布", to: "/statistics", color: "text-mogao-malachite" },
  { icon: "target", title: "华裳问答", desc: "答题闯关涨知识赢积分", to: "/quiz", color: "text-mogao-gold-600" },
  { icon: "heart", title: "我的收藏", desc: "收藏喜欢的服饰", to: "/favorites", color: "text-mogao-lapis" },
];

onMounted(() => {
  void garmentAPI.list({ search: featuredGarmentName }).then(
    ({ data }) => {
      featuredGarment.value = data?.items?.find(item => item.name === featuredGarmentName) ?? null;
    },
    () => {},
  );
});

async function loadDaily(): Promise<void> {
  if (dailyRequest) return;
  const request = new AbortController();
  dailyRequest = request;
  loading.value = true;
  dailyError.value = false;
  showDailyModel.value = false;
  try {
    const { code, data, pick_date } = await garmentAPI.getDaily(request.signal);
    if (request.signal.aborted) return;
    if (code !== 0 || (data !== null && (!Number.isSafeInteger(data?.id) || data.id <= 0 || !data.name?.trim()))) {
      dailyError.value = true;
      return;
    }
    dailyPickDate.value = pick_date && /^\d{4}-\d{2}-\d{2}$/.test(pick_date) ? pick_date : "";
    dailyGarment.value = data;
  } catch {
    if (!request.signal.aborted) dailyError.value = true;
  } finally {
    dailyRequest = null;
    if (!request.signal.aborted) loading.value = false;
  }
}

onMounted(loadDaily);
onBeforeUnmount(() => dailyRequest?.abort());
</script>
