<template>
  <div class="page-container">
    <router-link to="/explore" class="text-sm text-mogao-cinnabar">返回服饰浏览</router-link>
    <h1 class="mb-4 mt-3 font-serif text-3xl font-bold text-mogao-lapis-800">3D 对比导览</h1>
    <form class="card-mogao mb-5 space-y-3 p-4" @submit.prevent="compare">
      <label for="comparison-question" class="block text-sm font-medium">想对比这两件百褶裙的什么细节？</label>
      <div class="flex flex-wrap gap-2">
        <button v-for="example in examples" :key="example" type="button" class="btn-mogao-secondary text-xs" @click="question = example">
          {{ example }}
        </button>
      </div>
      <div class="flex flex-wrap gap-2">
        <input id="comparison-question" v-model="question" maxlength="180" required class="min-w-52 flex-1 rounded border border-mogao-ochre-200 px-3 py-2 text-sm" />
        <button type="submit" class="btn-mogao-primary text-sm" :disabled="loading || asking || garments.length !== 2 || !question.trim()">
          {{ asking ? "正在查找两侧证据…" : "用 AI 对比" }}
        </button>
      </div>
    </form>
    <p v-if="loading" role="status" class="my-4 text-sm">正在载入两件展品…</p>
    <p v-if="error" role="alert" class="my-4 text-sm text-mogao-cinnabar">{{ error }}</p>
    <p v-if="rows?.length === 0" role="status" class="my-4 text-sm">两件展品均未找到可以回答该问题的直接馆藏依据。</p>
    <div v-if="rows?.length" class="mb-4 flex flex-wrap gap-2" aria-label="对比维度">
      <button
        v-for="row in rows" :key="row.dimension" type="button"
        :aria-pressed="selected?.dimension === row.dimension"
        :class="selected?.dimension === row.dimension ? 'btn-mogao-primary' : 'btn-mogao-secondary'"
        @click="selectRow(row)"
      >
        {{ row.dimension }}
      </button>
      <button type="button" class="btn-mogao-secondary" @click="focusBoth">定位两侧热点</button>
    </div>
    <div class="grid gap-4 md:grid-cols-2">
      <article v-for="({ garment, annotations }, side) in garments" :key="garment.id" class="card-mogao min-w-0 overflow-hidden">
        <h2 class="px-4 py-3 font-serif text-xl font-semibold">{{ garment.name }}</h2>
        <ModelViewer
          :ref="viewer => setViewer(side, viewer)"
          :model-path="garment.model_id ? `/api/models/${garment.model_id}/file` : garment.model_url"
          :annotations="annotations" :auto-rotate="false" :show-background-picker="false"
          class="!h-[320px]"
          @model-ready="focusSide(side)"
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
            >打开该侧馆藏出处</router-link>
          </template>
          <p v-else>馆藏资料暂未记载。</p>
        </div>
      </article>
    </div>
  </div>
</template>

<script setup lang="ts">
import { onMounted, onUnmounted, ref, type ComponentPublicInstance } from "vue";
import ModelViewer from "@/components/3D/ModelViewer.vue";
import GarmentCover from "@/components/Common/GarmentCover.vue";
import { annotationAPI, garmentAPI } from "@/services/api";
import { aiAPI, type ComparisonRow } from "@/services/ai";
import type { Garment } from "@/types/garment";
import type { Annotation } from "@/types/annotation";

const examples = ["两件裙子的底纹有什么区别？", "两件裙子的褶皱有什么特点？", "两件裙子的裙摆装饰有什么不同？"];
const question = ref(examples[2]);
const garments = ref<{ garment: Garment; annotations: Annotation[] }[]>([]);
const viewers: (InstanceType<typeof ModelViewer> | null)[] = [];
const rows = ref<ComparisonRow[]>();
const selected = ref<ComparisonRow>();
const loading = ref(true);
const asking = ref(false);
const error = ref("");
const controller = new AbortController();

onMounted(async () => {
  try {
    garments.value = await Promise.all(["苗族百褶裙", "彝族蜡染百褶裙"].map(async name => {
      const { data } = await garmentAPI.list({ search: name }, controller.signal);
      const garment = data.items.find(item => item.name === name);
      if (!garment) throw new Error(`馆藏暂缺${name}`);
      const { data: annotations } = await annotationAPI.listByGarment(garment.id, controller.signal);
      return { garment, annotations };
    }));
  } catch (cause) {
    if (!controller.signal.aborted) error.value = cause instanceof Error ? cause.message : "展品载入失败";
  } finally {
    loading.value = false;
  }
});
onUnmounted(() => controller.abort());

function setViewer(side: number, viewer: Element | ComponentPublicInstance | null) {
  viewers[side] = viewer as InstanceType<typeof ModelViewer> | null;
}

function focusSide(side: number) {
  const evidence = selected.value?.evidence[side];
  if (evidence) viewers[side]?.focusAnnotation(evidence.annotation_id);
  else viewers[side]?.resetView(true);
}

function focusBoth() {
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
  error.value = "";
  try {
    rows.value = await aiAPI.compareGarments(question.value.trim(), garments.value.map(item => item.garment.id), controller.signal);
    selectRow(rows.value[0]);
  } catch (cause) {
    if (!controller.signal.aborted) error.value = cause instanceof Error ? cause.message : "对比暂时不可用";
  } finally {
    asking.value = false;
  }
}
</script>
