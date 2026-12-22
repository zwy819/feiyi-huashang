<template>
  <div class="page-container">
    <div class="mb-8">
      <h1 class="font-serif text-3xl font-bold text-mogao-lapis-800">地理分布与工艺流向</h1>
      <p class="mt-2 text-sm text-mogao-ochre-700">统计范围为本站登记的馆藏服饰，按馆藏档案的省份与工艺字段汇总。</p>
    </div>

    <div v-if="pending.overview" class="mb-8 grid grid-cols-2 gap-4 md:grid-cols-4" role="status">
      <span class="sr-only">正在加载概览统计…</span>
      <Skeleton :count="4" class-name="card-mogao h-28 overflow-hidden" />
    </div>
    <p v-else-if="!overview" role="status" class="mb-8 text-sm text-mogao-ochre-700">
      概览统计加载失败。
      <button type="button" class="btn-mogao-ghost btn-sm ml-1" @click="loadOverview">重试</button>
    </p>

    <!-- 概览统计卡片 -->
    <div v-else class="grid grid-cols-2 md:grid-cols-4 gap-4 mb-8">
      <div
        v-for="stat in overviewStats"
        :key="stat.label"
        :class="['card-mogao p-5 text-center border-t-2', `border-mogao-${stat.color}`]"
      >
        <p class="text-xs text-mogao-ochre-500">{{ stat.label }}</p>
        <p :class="['text-3xl font-bold font-serif mt-1', `text-mogao-${stat.color}-600`]">
          {{ stat.value }}
        </p>
        <p class="text-xs text-mogao-ochre-400">{{ stat.unit }}</p>
      </div>
    </div>

    <div class="grid grid-cols-1 lg:grid-cols-2 gap-8">
      <!-- 地理分布地图 -->
      <div class="card-mogao min-w-0 p-4 sm:p-6">
        <h3 class="font-serif text-lg font-semibold text-mogao-lapis-800 mb-4">
          站内馆藏地理分布
        </h3>
        <p v-if="pending.geo || geoLoading" role="status" class="grid h-72 place-items-center text-sm text-mogao-ochre-700 md:h-[500px]">
          {{ pending.geo ? "正在加载地理分布…" : "正在加载地图底图…" }}
        </p>
        <p v-else-if="!geoData" role="status" class="text-sm text-mogao-ochre-700">
          地理分布数据加载失败。
          <button type="button" class="btn-mogao-ghost btn-sm ml-1" @click="loadGeo">重试</button>
        </p>
        <template v-else-if="geoData.length">
          <p v-if="!chinaGeoJSON" role="status" class="mb-2 text-sm text-mogao-ochre-700">地图底图加载失败，已切换为散点图。</p>
          <StatisticsChart :option="geoOption" :map-data="chinaGeoJSON" label="馆藏地理分布图" class="h-72 md:h-[500px]" />
        </template>
        <p v-else class="text-sm text-mogao-ochre-700">暂无地理分布数据</p>
      </div>

      <!-- 工艺柱状图 -->
      <div class="card-mogao min-w-0 p-4 sm:p-6">
        <h3 class="font-serif text-lg font-semibold text-mogao-lapis-800 mb-4">
          工艺类型分布
        </h3>
        <p v-if="pending.crafts" role="status" class="grid h-80 place-items-center text-sm text-mogao-ochre-700 md:h-[600px]">
          正在加载工艺统计…
        </p>
        <p v-else-if="!craftFlow" role="status" class="text-sm text-mogao-ochre-700">
          工艺数据加载失败。
          <button type="button" class="btn-mogao-ghost btn-sm ml-1" @click="loadCrafts">重试</button>
        </p>
        <StatisticsChart v-else-if="craftFlow.length" :option="craftOption" label="工艺类型分布柱状图" class="h-80 md:h-[600px]" />
        <p v-else class="text-sm text-mogao-ochre-700">暂无工艺数据</p>
      </div>
    </div>

    <!-- 工艺流向旭日图 -->
    <div class="card-mogao mt-8 p-4 sm:p-6">
      <h3 class="font-serif text-lg font-semibold text-mogao-lapis-800 mb-4">
        朝代 → 民族 → 工艺 流向图
      </h3>
      <p v-if="pending.flow" role="status" class="grid h-80 place-items-center text-sm text-mogao-ochre-700 md:h-[600px]">
        正在加载工艺流向…
      </p>
      <p v-else-if="!sankeyData" role="status" class="text-sm text-mogao-ochre-700">
        流向图数据加载失败。
        <button type="button" class="btn-mogao-ghost btn-sm ml-1" @click="loadFlow">重试</button>
      </p>
      <template v-else-if="sankeyData.paths.length">
        <p class="text-xs text-mogao-ochre-500 -mt-2 mb-4">
          从内到外依次为朝代、民族和工艺。含多种工艺的馆藏在相应工艺下分别计数。
        </p>
        <StatisticsChart :option="flowOption" label="朝代、民族、工艺流向旭日图" class="h-80 md:h-[600px]" />
      </template>
      <div
        v-else
        class="aspect-[2/1] bg-gradient-to-br from-mogao-leadwhite-50 to-mogao-ochre-50 rounded flex items-center justify-center"
      >
        <div class="text-center">
          <AppIcon name="flow" class="mb-3 text-5xl text-mogao-ochre-500" />
          <p class="text-sm text-mogao-ochre-700">暂无足够数据生成流向图</p>
        </div>
      </div>
    </div>

    <section class="mt-8 grid gap-4 md:grid-cols-2" aria-label="馆藏统计数据">
      <div v-for="table in tables" :key="table.label" class="card-mogao p-4">
        <table class="w-full text-left text-sm">
          <caption class="mb-3 text-left font-serif text-lg font-semibold text-mogao-lapis-800">按{{ table.label }}统计</caption>
          <thead class="bg-mogao-ochre-50 text-mogao-lapis-800">
            <tr><th scope="col" class="px-2 py-2">{{ table.label }}</th><th scope="col" class="px-2 py-2 text-right">馆藏件数</th></tr>
          </thead>
          <tbody>
            <tr v-for="row in table.rows" :key="row.name" class="border-b border-mogao-ochre-100">
              <th scope="row" class="px-2 py-2 font-normal">
                <RouterLink
                  v-if="table.label === '工艺'"
                  :to="{ path: '/explore', query: { craft: row.name } }"
                  class="text-mogao-lapis-800 underline underline-offset-2 hover:text-mogao-cinnabar-700"
                >{{ row.name }}</RouterLink>
                <template v-else>{{ row.name }}</template>
              </th>
              <td class="px-2 py-2 text-right tabular-nums">{{ row.count }}</td>
            </tr>
            <tr v-if="!table.rows.length"><td colspan="2" class="px-2 py-2 text-mogao-ochre-700">{{ table.status }}</td></tr>
          </tbody>
        </table>
      </div>
    </section>
  </div>
</template>

<script setup lang="ts">
import AppIcon from "@/components/Common/AppIcon.vue";
import { ref, shallowRef, computed, onMounted, onUnmounted, type Ref, type ComputedRef } from "vue";
import { statisticsAPI } from '@/services/api'
import { provinceCoordinates, mogaoColors, craftColors } from '@/utils'
import Skeleton from '@/components/Common/Skeleton.vue'
import type {
  GeoDataItem, CraftFlowItem, OverviewStats, SankeyData,
} from '@/types/statistics'
import type { ApiResponse } from '@/types/api'
import type { EChartsOption } from 'echarts'
import type { SunburstSeriesOption } from "echarts/charts";
import StatisticsChart from "./StatisticsChart.vue";
import type { MapData } from "./statisticsCharts";

// ───────── 类型 ─────────

interface OverviewStatDisplay {
  label: string
  value: number
  unit: string
  color: string
}

// ───────── 省份名称映射（DB短名 → GeoJSON全名）─────────
const shortToFullProvince: Record<string, string> = {
  '北京': '北京市', '天津': '天津市', '上海': '上海市', '重庆': '重庆市',
  '河北': '河北省', '山西': '山西省', '内蒙古': '内蒙古自治区',
  '辽宁': '辽宁省', '吉林': '吉林省', '黑龙江': '黑龙江省',
  '江苏': '江苏省', '浙江': '浙江省', '安徽': '安徽省',
  '福建': '福建省', '江西': '江西省', '山东': '山东省',
  '河南': '河南省', '湖北': '湖北省', '湖南': '湖南省',
  '广东': '广东省', '广西': '广西壮族自治区', '海南': '海南省',
  '四川': '四川省', '贵州': '贵州省', '云南': '云南省',
  '西藏': '西藏自治区', '陕西': '陕西省', '甘肃': '甘肃省',
  '青海': '青海省', '宁夏': '宁夏回族自治区', '新疆': '新疆维吾尔自治区',
  '台湾': '台湾省', '香港': '香港特别行政区', '澳门': '澳门特别行政区',
}

// ───────── 状态 ─────────

const geoLoading = ref(false);
const requests = new AbortController();
const { signal } = requests;
const geoData = ref<GeoDataItem[] | null>();
const craftFlow = ref<CraftFlowItem[] | null>();
const overview = ref<OverviewStats | null>();
const sankeyData = ref<SankeyData | null>();
const pending = computed(() => ({
  overview: overview.value === undefined,
  geo: geoData.value === undefined,
  crafts: craftFlow.value === undefined,
  flow: sankeyData.value === undefined,
}));
const tables = computed(() => [
  {
    label: "省份",
    status: tableStatus(geoData.value),
    rows: (geoData.value ?? []).map(({ province, count }) => ({ name: province, count })),
  },
  {
    label: "工艺",
    status: tableStatus(craftFlow.value),
    rows: (craftFlow.value ?? []).map(({ craft, count }) => ({ name: craft, count })),
  },
]);

const chinaGeoJSON = shallowRef<MapData>();
const geoOption = computed(buildGeoOption);
const craftOption = computed(buildCraftOption);
const flowOption = computed(buildSunburstOption);

function tableStatus(data: unknown[] | null | undefined): string {
  if (data === undefined) return "正在加载…";
  return data === null ? "数据加载失败" : "暂无数据";
}

// ───────── 概览统计 ─────────

const overviewStats: ComputedRef<OverviewStatDisplay[]> = computed(() => {
  if (!overview.value) return []
  return [
    { label: '服饰总数', value: overview.value.totalGarments, unit: '件', color: 'cinnabar' },
    { label: '涉及民族', value: overview.value.totalEthnics, unit: '个', color: 'malachite' },
    { label: '工艺种类', value: overview.value.totalCrafts, unit: '种', color: 'ochre' },
    { label: '覆盖省份', value: overview.value.totalProvinces, unit: '个', color: 'lapis' },
  ]
})

// ───────── GeoJSON 加载 ─────────

/**
 * 加载中国省界 GeoJSON — 本地为主，CDN 降级
 * 全部失败时使用散点图
 */
async function loadChinaGeoJSON(signal: AbortSignal): Promise<void> {
  for (const url of ["/geojson/china.json", "https://geo.datav.aliyun.com/areas_v3/bound/100000_full.json"]) {
    try {
      const resp = await fetch(url, { signal: AbortSignal.any([signal, AbortSignal.timeout(8000)]) });
      if (!resp.ok) continue
      const json = await resp.json()
      if (signal.aborted) return;
      if (json?.type !== "FeatureCollection" || !Array.isArray(json.features)) continue;
      chinaGeoJSON.value = json;
      return;
    } catch {
      if (signal.aborted) return;
    }
  }
}

// ───────── 图表 Option 构建 ─────────

function buildGeoOption(): EChartsOption {
  if (!geoData.value) return {}

  // 有地图底图 → MapChart + effectScatter 叠加
  if (chinaGeoJSON.value) {
    // 构建 GeoJSON全名 → 数量的映射（用于 visualMap 和 tooltip）
    const provinceMap: Record<string, number> = {}
    geoData.value.forEach((item) => {
      const fullName = shortToFullProvince[item.province] || item.province
      provinceMap[fullName] = (provinceMap[fullName] || 0) + item.count
    })

    // 统计 max 供 visualMap 使用
    const maxCount = Math.max(...geoData.value.map((d) => d.count), 1)

    // 涟漪气泡数据 — 使用 provinceCoordinates 坐标，名称映射为全名
    const scatterData = geoData.value
      .filter((item) => provinceCoordinates[item.province])
      .map((item) => {
        const coords = provinceCoordinates[item.province]
        const fullName = shortToFullProvince[item.province] || item.province
        return {
          name: fullName,
          value: [...coords, item.count] as [number, number, number],
          symbolSize: Math.max(8, Math.sqrt(item.count) * 8),
        }
      })

    return {
      visualMap: {
        min: 0,
        max: maxCount,
        left: 20,
        bottom: 10,
        text: ['多', '少'],
        inRange: {
          color: ['#F5F0E8', '#E9988F', '#C43A31'],
        },
        calculable: true,
        textStyle: { color: mogaoColors.lapis, fontSize: 10 },
      },
      geo: {
        map: 'china',
        roam: true,
        label: { show: false },
        itemStyle: {
          areaColor: '#F5F0E8',
          borderColor: '#C89B5E',
          borderWidth: 0.8,
        },
        emphasis: {
          label: { show: true, color: mogaoColors.lapis },
          itemStyle: { areaColor: '#F5EBD8' },
        },
      },
      tooltip: {
        trigger: 'item',
        formatter: (params: any) => {
          if (params.seriesType === 'effectScatter') {
            return `${params.name}<br/>非遗服饰数量：${params.value[2]} 件`
          }
          const count = provinceMap[params.name] || 0
          return `${params.name}<br/>非遗服饰数量：${count} 件`
        },
      },
      series: [
        {
          type: 'map',
          map: 'china',
          geoIndex: 0,
          data: geoData.value.map((item) => ({
            name: shortToFullProvince[item.province] || item.province,
            value: item.count,
          })),
        },
        {
          type: 'effectScatter',
          coordinateSystem: 'geo',
          data: scatterData,
          symbolSize: (val: number[]) => Math.max(8, Math.sqrt(val[2]) * 8),
          showEffectOn: 'render',
          rippleEffect: {
            brushType: 'stroke',
            scale: 2.5,
            period: 4,
          },
          itemStyle: {
            color: mogaoColors.gold,
            shadowBlur: 10,
            shadowColor: 'rgba(184, 134, 45, 0.5)',
          },
          label: {
            show: true,
            formatter: '{b}',
            position: 'top',
            color: mogaoColors.lapis,
            fontSize: 10,
            fontFamily: 'Noto Serif SC, serif',
          },
          emphasis: {
            scale: 1.5,
          },
        },
      ],
    }
  }

  // 降级：散点图（保留旧逻辑）
  return {
    tooltip: {
      trigger: 'item',
      formatter: '{b}<br/>非遗服饰数量：{c} 件',
    },
    grid: { top: 10, right: 20, bottom: 10, left: 20 },
    xAxis: { type: 'value', show: false, min: 75, max: 135 },
    yAxis: { type: 'value', show: false, min: 15, max: 55 },
    series: [{
      type: 'scatter',
      data: geoData.value.map((item) => {
        const coords = provinceCoordinates[item.province] || [0, 0]
        return {
          name: item.province,
          value: [...coords, item.count] as [number, number, number],
          symbolSize: Math.max(8, Math.sqrt(item.count) * 6),
        }
      }),
      itemStyle: {
        color: mogaoColors.cinnabar,
        shadowBlur: 10,
        shadowColor: 'rgba(196, 58, 49, 0.5)',
      },
      label: {
        show: true,
        formatter: '{b}',
        position: 'top',
        color: mogaoColors.lapis,
        fontSize: 11,
        fontFamily: 'Noto Serif SC, serif',
      },
      emphasis: {
        scale: 1.3,
        itemStyle: { color: mogaoColors.gold },
      },
    }],
  }
}

function buildCraftOption(): EChartsOption {
  if (!craftFlow.value) return {}

  // 按数量降序排列，柱状图从下到上显示（最小值在底部 → 数据反转）
  const sorted = [...craftFlow.value].sort((a, b) => a.count - b.count)
  const names = sorted.map((item) => item.craft)
  const values = sorted.map((item) => item.count)

  return {
    tooltip: {
      trigger: 'axis',
      axisPointer: { type: 'shadow' },
      formatter: (params: any) => {
        const p = Array.isArray(params) ? params[0] : params
        return `${p.name}<br/>服饰数量：<b>${p.value}</b> 件`
      },
    },
    grid: { left: 100, right: 60, top: 10, bottom: 20 },
    xAxis: {
      type: 'value',
      name: '件',
      nameTextStyle: { color: mogaoColors.ochre, fontSize: 11 },
      axisLabel: { color: mogaoColors.ochre, fontSize: 10 },
      splitLine: { lineStyle: { color: 'rgba(200, 155, 94, 0.15)' } },
    },
    yAxis: {
      type: 'category',
      data: names,
      axisLine: { lineStyle: { color: mogaoColors.ochre } },
      axisLabel: {
        color: mogaoColors.lapis,
        fontSize: 12,
        fontFamily: 'Noto Serif SC, serif',
      },
      axisTick: { show: false },
    },
    series: [{
      type: 'bar',
      data: values.map((v, i) => ({
        value: v,
        itemStyle: {
          color: craftColors[i % craftColors.length],
          borderRadius: [0, 3, 3, 0],
        },
      })),
      barMaxWidth: 22,
      label: {
        show: true,
        position: 'right',
        color: mogaoColors.lapis,
        fontSize: 11,
        fontFamily: 'Noto Serif SC, serif',
      },
      emphasis: {
        itemStyle: { shadowBlur: 8, shadowColor: 'rgba(0,0,0,0.15)' },
      },
    }],
  }
}

function buildSunburstData(paths: SankeyData["paths"]): SunburstSeriesOption["data"] {
  const dynasties = new Map<string, Map<string, { name: string; value: number }[]>>();
  for (const { dynasty, ethnic, craft, count } of paths) {
    let ethnics = dynasties.get(dynasty);
    if (!ethnics) {
      ethnics = new Map();
      dynasties.set(dynasty, ethnics);
    }
    let crafts = ethnics.get(ethnic);
    if (!crafts) {
      crafts = [];
      ethnics.set(ethnic, crafts);
    }
    crafts.push({ name: craft, value: count });
  }

  return Array.from(dynasties, ([dynasty, ethnics]) => ({
    name: dynasty,
    itemStyle: { color: "#2E4A7A" },
    children: Array.from(ethnics, ([ethnic, crafts]) => ({
      name: ethnic,
      itemStyle: { color: "#C43A31" },
      children: crafts.map(craft => ({ ...craft, itemStyle: { color: "#2E7D5A" } })),
    })),
  }));
}

/**
 * 旭日图：朝代 → 民族 → 工艺 三层环形展示
 * 内圈=朝代，中圈=民族，外圈=工艺
 */
function buildSunburstOption(): EChartsOption {
  const data = buildSunburstData(sankeyData.value?.paths ?? []);

  return {
    tooltip: {
      trigger: 'item',
      renderMode: "richText",
      formatter: params => {
        if (Array.isArray(params) || !("treePathInfo" in params) || !Array.isArray(params.treePathInfo)) return "";
        const path = params.treePathInfo.slice(1).map(({ name }) => name).join(" → ");
        const unit = params.treePathInfo.length === 4 ? "件" : "条工艺记录";
        return `${path}\n${Number(params.value)} ${unit}`;
      },
    },
    series: [{
      type: 'sunburst',
      data,
      radius: ['0%', '75%'],
      center: ['50%', '50%'],
      sort: 'desc',
      emphasis: {
        focus: 'ancestor',
        label: { fontSize: 14, fontWeight: 'bold' },
      },
      levels: [
        {},
        {
          // 内圈：朝代
          r0: '10%',
          r: '28%',
          label: {
            rotate: 'tangential',
            fontSize: 12,
            color: mogaoColors.lapis,
            fontFamily: 'Noto Serif SC, serif',
          },
          itemStyle: { borderWidth: 2, borderColor: '#fff' },
        },
        {
          // 中圈：民族
          r0: '28%',
          r: '50%',
          label: {
            rotate: 'tangential',
            fontSize: 10,
            color: mogaoColors.cinnabar,
            fontFamily: 'Noto Serif SC, serif',
          },
          itemStyle: { borderWidth: 1.5, borderColor: '#fff' },
        },
        {
          // 外圈：工艺
          r0: '50%',
          r: '75%',
          label: {
            position: 'outside',
            padding: 4,
            fontSize: 9,
            color: mogaoColors.malachite,
            fontFamily: 'Noto Serif SC, serif',
            silent: true,
          },
          itemStyle: { borderWidth: 1, borderColor: '#fff' },
        },
      ],
    }],
  }
}

async function loadSection<T>(target: Ref<T | null | undefined>, get: (signal: AbortSignal) => Promise<ApiResponse<T>>): Promise<void> {
  target.value = undefined;
  try {
    const result = await get(signal);
    if (!signal.aborted) target.value = result.code === 0 ? result.data ?? null : null;
  } catch {
    if (!signal.aborted) target.value = null;
  }
}

async function loadGeo(): Promise<void> {
  geoLoading.value = true;
  await loadSection(geoData, statisticsAPI.getGeoDistribution);
  if (geoData.value?.length && !signal.aborted) await loadChinaGeoJSON(signal);
  geoLoading.value = false;
}

const loadOverview = () => loadSection(overview, statisticsAPI.getOverview);
const loadCrafts = () => loadSection(craftFlow, statisticsAPI.getCraftFlow);
const loadFlow = () => loadSection(sankeyData, statisticsAPI.getSankey);

onMounted(() => {
  void loadOverview();
  void loadGeo();
  void loadCrafts();
  void loadFlow();
});
onUnmounted(() => requests.abort());
</script>
