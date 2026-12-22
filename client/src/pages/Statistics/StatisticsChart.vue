<template>
  <div class="relative">
    <div ref="container" class="h-full" role="img" :aria-label="label" />
    <p v-if="!ready && !failed" role="status" class="pointer-events-none absolute inset-0 grid place-items-center text-sm text-mogao-ochre-700">
      正在加载图表…
    </p>
    <div v-if="failed" role="status" class="absolute inset-0 flex items-center justify-center gap-2 text-sm text-mogao-ochre-700">
      图表加载失败。
      <button type="button" class="btn-mogao-ghost btn-sm" @click="renderChart">重试</button>
    </div>
  </div>
</template>

<script setup lang="ts">
import { onMounted, onUnmounted, ref, watch } from "vue";
import type { EChartsOption } from "echarts";
import type { EChartsType } from "echarts/core";
import type { MapData } from "./statisticsCharts";

const props = defineProps<{ option: EChartsOption; label: string; mapData?: MapData }>();
const container = ref<HTMLDivElement | null>(null);
const ready = ref(false);
const failed = ref(false);
let chart: EChartsType | undefined;
let visibility: IntersectionObserver | undefined;
let size: ResizeObserver | undefined;

async function renderChart(): Promise<void> {
  failed.value = false;
  try {
    const { init, registerMap } = await import("./statisticsCharts");
    if (!container.value) return;
    if (props.mapData) registerMap("china", props.mapData);
    chart = init(container.value);
    chart.setOption(props.option);
    size = new ResizeObserver(() => chart?.resize());
    size.observe(container.value);
    ready.value = true;
  } catch {
    chart?.dispose();
    chart = undefined;
    failed.value = true;
  }
}

watch(() => props.option, option => chart?.setOption(option));

onMounted(() => {
  if (!container.value) return;
  visibility = new IntersectionObserver(([entry]) => {
    if (!entry.isIntersecting) return;
    visibility?.disconnect();
    void renderChart();
  }, { rootMargin: "120px" });
  visibility.observe(container.value);
});

onUnmounted(() => {
  visibility?.disconnect();
  size?.disconnect();
  chart?.dispose();
});
</script>
