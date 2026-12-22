<template>
  <div class="page-container">
    <router-link to="/explore" class="text-sm text-mogao-cinnabar">返回服饰浏览</router-link>
    <div class="mb-3 mt-2 flex items-center justify-between gap-2">
      <h1 class="font-serif text-xl font-bold text-mogao-lapis-800 md:text-3xl">3D 对比导览</h1>
      <button v-if="compact" type="button" class="btn-mogao-secondary text-xs" :aria-expanded="optionsOpen" aria-controls="comparison-options" @click="optionsOpen = !optionsOpen">
        {{ optionsOpen ? "收起选项" : "更换对比" }}
      </button>
    </div>
    <form class="card-mogao mb-3 space-y-3 p-3 md:mb-5 md:p-4" @submit.prevent="compare">
      <div id="comparison-options" v-show="!compact || optionsOpen" class="space-y-3">
        <div class="flex flex-wrap gap-2" aria-label="馆藏对比示例">
          <button v-for="pair in availablePairs" :key="pair.label" type="button" class="btn-mogao-secondary text-xs"
            :aria-pressed="ids[0] === pair.ids[0] && ids[1] === pair.ids[1]" @click="choosePair(pair.ids)">
            {{ pair.label }}
          </button>
        </div>
        <div class="grid gap-3 sm:grid-cols-2">
          <label v-for="(id, side) in ids" :key="side" class="grid gap-1 text-sm">
            {{ side === 0 ? "左侧展品" : "右侧展品" }}
            <select :value="id" class="min-w-0 rounded border border-mogao-ochre-200 p-2" @change="changeExhibit(side, $event)">
              <option v-for="item in catalog" :key="item.id" :value="item.id" :disabled="item.id === ids[1 - side]">{{ item.name }}</option>
            </select>
          </label>
        </div>
        <div class="flex flex-wrap gap-2">
          <button v-for="example in examples" :key="example" type="button" class="btn-mogao-secondary text-xs" @click="question = example; optionsOpen = false">
            {{ example }}
          </button>
        </div>
      </div>
      <label for="comparison-question" class="block text-sm font-medium">想比较哪一处细节？</label>
      <div class="flex flex-col gap-2 sm:flex-row">
        <input id="comparison-question" v-model="question" maxlength="180" required class="min-w-0 flex-1 rounded border border-mogao-ochre-200 px-3 py-2 text-sm" />
        <button type="submit" class="btn-mogao-primary text-sm" :disabled="loading || asking || garments.length !== 2 || !question.trim()">
          {{ asking ? "正在查找两侧证据…" : "用 AI 对比" }}
        </button>
      </div>
    </form>
    <div ref="results" class="scroll-mt-[calc(var(--masthead-height)+4px)]"></div>
    <p v-if="loading" role="status" class="my-4 text-sm">正在载入两件展品…</p>
    <p v-if="error" role="alert" class="my-4 text-sm text-mogao-cinnabar">{{ error }}</p>
    <p v-if="rows?.length === 0" role="status" class="my-4 text-sm">两件展品均未找到可以回答该问题的直接馆藏依据。</p>
    <p v-if="selected && !compact" class="mb-2 text-sm font-medium">{{ rows ? "对比依据" : "馆藏对照示例" }} · {{ selected.dimension }}</p>
    <div v-if="rows?.length" class="mb-4 flex flex-wrap gap-2" aria-label="对比维度">
      <button
        v-for="row in rows" :key="row.dimension" type="button"
        :aria-pressed="selected?.dimension === row.dimension"
        :class="selected?.dimension === row.dimension ? 'btn-mogao-primary' : 'btn-mogao-secondary'"
        @click="selectRow(row)"
      >
        {{ row.dimension }}
      </button>
      <button v-if="selected?.evidence.some(item => item?.annotation_id)" type="button" class="btn-mogao-secondary" @click="focusBoth">
        {{ selected.evidence.every(item => item?.annotation_id) ? "定位两侧热点" : "定位可用热点" }}
      </button>
    </div>
    <div v-if="compact && garments.length" class="sticky top-[var(--masthead-height)] z-10 mb-3 space-y-1 rounded-lg bg-mogao-leadwhite-50 p-2 shadow-sm">
      <p v-if="selected" class="text-sm font-semibold">{{ rows ? "正在对比" : "馆藏对照示例" }} · {{ selected.dimension }}</p>
      <div class="flex gap-2">
        <button v-for="({ garment }, side) in garments" :key="garment.id" type="button" :aria-pressed="activeSide === side" :class="activeSide === side ? 'btn-mogao-primary' : 'btn-mogao-secondary'" class="min-w-0 flex-1 text-xs" @click="activeSide = side">{{ garment.name }}</button>
      </div>
    </div>
    <div class="grid gap-4 md:grid-cols-2">
      <template v-for="({ garment, annotations }, side) in garments" :key="garment.id">
      <article v-if="side === 0 || bothLoaded" v-show="!compact || activeSide === side" class="card-mogao min-w-0 overflow-hidden">
        <h2 class="px-4 py-3 font-serif text-xl font-semibold" :class="{ 'sr-only': compact }">{{ garment.name }}</h2>
        <ModelViewer
          :ref="viewer => setViewer(side, viewer)"
          :model-path="garment.model_id ? `/api/models/${garment.model_id}/file` : garment.model_url"
          :annotations="annotations" :auto-rotate="false" :show-background-picker="false"
          class="!h-[320px]"
          @model-ready="focusSide(side)"
          @hotspot-click="focused[side] = $event.id"
        >
          <template #fallback>
            <GarmentCover :name="garment.name" :image="garment.image_url" class="h-full" />
          </template>
        </ModelViewer>
        <div v-if="selected" class="space-y-2 border-t border-mogao-ochre-200 p-4 text-sm" aria-live="polite">
          <template v-if="selected.evidence[side]">
            <p class="font-medium">{{ selected.evidence[side]?.title }}</p>
            <blockquote class="leading-relaxed">{{ selected.evidence[side]?.excerpt }}</blockquote>
            <router-link
              :to="{ name: 'Detail', params: { id: garment.id }, query: { annotation: selected.evidence[side]?.annotation_id } }"
              class="font-medium text-mogao-cinnabar underline"
            >{{ selected.evidence[side]?.annotation_id ? "查看 3D 热点出处" : "查看馆藏档案" }}</router-link>
          </template>
          <p v-else>馆藏资料暂未记载。</p>
        </div>
      </article>
      </template>
    </div>
  </div>
</template>

<script setup lang="ts">
import { computed, nextTick, onMounted, onUnmounted, ref, watch, type ComponentPublicInstance } from "vue";
import { useRoute, useRouter } from "vue-router";
import ModelViewer from "@/components/3D/ModelViewer.vue";
import { useAiChat } from "@/composables/useAiChat";
import GarmentCover from "@/components/Common/GarmentCover.vue";
import { annotationAPI, garmentAPI } from "@/services/api";
import { aiAPI, type ComparisonRow } from "@/services/ai";
import type { Garment } from "@/types/garment";
import type { Annotation } from "@/types/annotation";

const examples = ["两件展品的纹样是怎样做成的？", "两件展品的边缘装饰有什么不同？", "哪些细节能看出用料的区别？"];
const question = ref(examples[0]);
const route = useRoute();
const router = useRouter();
const catalog = ref<Garment[]>([]);
const pairs = [
  { label: "百褶裙的裙摆", names: ["苗族百褶裙", "彝族蜡染百褶裙"], titles: ["裙摆刺绣", "贴布绣饰"] },
  { label: "蜡染与扎染的纹路", names: ["布依族蜡染裙", "白族扎染上衣"], titles: ["冰裂纹理", "扎染晕纹"] },
  { label: "袍身与围裙的条纹", names: ["藏族氆氇袍", "藏族邦典围裙"], titles: ["几何条纹", "彩虹条纹"] },
];
const availablePairs = computed(() => pairs.flatMap(pair => {
  const ids = pair.names.map(name => catalog.value.find(item => item.name === name)?.id);
  return ids[0] && ids[1] ? [{ ...pair, ids: [ids[0], ids[1]] }] : [];
}));
const ids = computed(() => {
  const items = catalog.value;
  if (items.length < 2) return [];
  const preferred = (key: string, name: string) => items.find(item => item.id === Number(route.query[key])) ?? items.find(item => item.name === name);
  const left = preferred("left", "苗族百褶裙") ?? items[0];
  const right = preferred("right", "彝族蜡染百褶裙");
  return [left.id, (right && right.id !== left.id ? right : items.find(item => item.id !== left.id)!).id];
});
const narrow = window.matchMedia("(max-width: 767px)");
const compact = ref(narrow.matches);
const optionsOpen = ref(false);
const results = ref<HTMLElement | null>(null);
const activeSide = ref(0);
const bothLoaded = ref(!compact.value);
watch([compact, activeSide], ([mobile, side]) => {
  if (!mobile || side === 1) bothLoaded.value = true;
});
function resize() { compact.value = narrow.matches; }
function changeExhibit(side: number, event: Event) {
  const next = [...ids.value];
  next[side] = Number((event.target as HTMLSelectElement).value);
  choosePair(next);
}
function choosePair(pair: number[]) {
  optionsOpen.value = false;
  void router.replace({ query: { left: pair[0], right: pair[1] } });
}
const garments = ref<{ garment: Garment; annotations: Annotation[] }[]>([]);
const viewers: (InstanceType<typeof ModelViewer> | null)[] = [];
const rows = ref<ComparisonRow[]>();
const selected = ref<ComparisonRow>();
const loading = ref(true);
const asking = ref(false);
const error = ref("");
const controller = new AbortController();
const chat = useAiChat();
const focused = ref<[number, number]>([0, 0]);

watch([garments, selected, () => [...focused.value]], () => {
  const [left, right] = garments.value;
  if (!left || !right) return;
  chat.setContext({
    page: "compare",
    garment_name: `${left.garment.name} × ${right.garment.name}`,
    comparison: {
      garment_ids: [left.garment.id, right.garment.id],
      annotation_ids: [...focused.value],
      dimension: selected.value?.dimension,
    },
  });
}, { flush: "post" });

watch(chat.actionTick, async () => {
  const action = chat.activeAction.value;
  if (!action?.annotation_id) return;
  const side = garments.value.findIndex(item => item.garment.id === action.garment_id);
  if (side < 0 || !garments.value[side].annotations.some(item => item.id === action.annotation_id)) return;
  activeSide.value = side;
  focused.value[side] = action.annotation_id;
  await nextTick();
  viewers[side]?.focusAnnotation(action.annotation_id);
  results.value?.scrollIntoView({ block: "start" });
});

onMounted(async () => {
  narrow.addEventListener("change", resize);
  try {
    const items: Garment[] = [];
    for (let page = 1; ; page++) {
      const { data } = await garmentAPI.list({ page, limit: 100 }, controller.signal);
      items.push(...data.items);
      if (!data.items.length || items.length >= data.total) break;
    }
    if (items.length < 2) throw new Error("至少需要两件馆藏才能对比");
    catalog.value = items;
  } catch (cause) {
    if (!controller.signal.aborted) error.value = cause instanceof Error ? cause.message : "展品载入失败";
    loading.value = false;
  }
});
let comparison: AbortController | undefined;
function clearComparison() {
  comparison?.abort();
  comparison = undefined;
  asking.value = false;
  rows.value = undefined;
  selected.value = undefined;
  focused.value = [0, 0];
  error.value = "";
}
watch(question, () => {
  if (garments.value.length !== 2 || (!asking.value && !rows.value && !error.value)) return;
  clearComparison();
  focusBoth();
});
watch(ids, async (pair, _, onCleanup) => {
  clearComparison();
  const request = new AbortController();
  onCleanup(() => request.abort());
  garments.value = [];
  activeSide.value = 0;
  bothLoaded.value = !compact.value;
  loading.value = true;
  try {
    const items = await Promise.all(pair.map(async id => {
      const garment = catalog.value.find(item => item.id === id)!;
      const { data: annotations } = await annotationAPI.listByGarment(id, request.signal);
      return { garment, annotations };
    }));
    if (request.signal.aborted) return;
    garments.value = items;
    const sample = availablePairs.value.find(entry => entry.ids[0] === pair[0] && entry.ids[1] === pair[1]);
    if (sample) {
      const evidence = items.map(({ garment, annotations }, side) => {
        const hotspot = annotations.find(item => item.title === sample.titles[side] && item.content.trim());
        return hotspot ? { garment_id: garment.id, annotation_id: hotspot.id, title: hotspot.title, excerpt: hotspot.content } : null;
      });
      if (evidence.some(Boolean)) selectRow({ dimension: sample.label, evidence: [evidence[0], evidence[1]] });
    }
  } catch (cause) {
    if (!request.signal.aborted) error.value = cause instanceof Error ? cause.message : "展品载入失败";
  } finally {
    if (!request.signal.aborted) loading.value = false;
  }
});
onUnmounted(() => {
  narrow.removeEventListener("change", resize);
  controller.abort();
  comparison?.abort();
});

function setViewer(side: number, viewer: Element | ComponentPublicInstance | null) {
  viewers[side] = viewer as InstanceType<typeof ModelViewer> | null;
}

function focusSide(side: number) {
  const id = focused.value[side] || selected.value?.evidence[side]?.annotation_id;
  if (id) viewers[side]?.focusAnnotation(id);
  else viewers[side]?.resetView(false);
}

function focusBoth() {
  focused.value = [selected.value?.evidence[0]?.annotation_id ?? 0, selected.value?.evidence[1]?.annotation_id ?? 0];
  focusSide(0);
  focusSide(1);
}

function selectRow(row: ComparisonRow | undefined) {
  selected.value = row;
  focusBoth();
}

async function compare() {
  if (asking.value || garments.value.length !== 2 || !question.value.trim()) return;
  asking.value = true;
  optionsOpen.value = false;
  error.value = "";
  rows.value = undefined;
  selectRow(undefined);
  const request = new AbortController();
  comparison = request;
  try {
    const result = await aiAPI.compareGarments(question.value.trim(), ids.value, request.signal);
    if (request.signal.aborted) return;
    rows.value = result;
    selectRow(rows.value[0]);
  } catch (cause) {
    if (!request.signal.aborted) error.value = cause instanceof Error ? cause.message : "对比暂时不可用";
  } finally {
    if (!request.signal.aborted) {
      asking.value = false;
      comparison = undefined;
      await nextTick();
      if (compact.value) results.value?.scrollIntoView({ block: "start" });
    }
  }
}
</script>
