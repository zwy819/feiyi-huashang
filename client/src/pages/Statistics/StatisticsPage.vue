<template>
  <div class="page-container" :aria-busy="loading">
    <div class="mb-8">
      <h1 class="font-serif text-3xl font-bold text-mogao-lapis-800">地理分布与工艺流向</h1>
      <p class="mt-2 text-sm text-mogao-ochre-700">统计范围为本站登记的馆藏服饰，按馆藏档案的省份与工艺字段汇总。</p>
    </div>

    <!-- 加载中 -->
    <div v-if="loading" aria-hidden="true">
      <div class="mb-8 grid grid-cols-2 gap-4 md:grid-cols-4">
        <Skeleton :count="4" class-name="card-mogao h-28 overflow-hidden" />
      </div>
      <div class="grid gap-8 lg:grid-cols-2">
        <Skeleton class-name="card-mogao h-[340px] overflow-hidden md:h-[580px]" />
        <Skeleton class-name="card-mogao h-[372px] overflow-hidden md:h-[680px]" />
      </div>
    </div>

    <template v-else>
      <div
        v-if="unavailableSections.length"
        class="mb-4 flex flex-wrap items-center justify-between gap-3 rounded border-l-4 border-mogao-cinnabar-400 bg-mogao-ochre-50 p-3"
      >
        <p role="status" class="text-sm text-mogao-lapis-800">
          {{ unavailableSections.join("、") }}暂时无法加载。
        </p>
        <button type="button" class="btn-mogao-secondary text-sm" :disabled="retrying" @click="loadStatistics">
          {{ retrying ? "正在重试…" : "重试加载失败的统计" }}
        </button>
      </div>

      <!-- GeoJSON 降级提示 -->
      <div
        v-if="geoFallback && geoData?.length"
        class="mb-4 p-3 rounded border-l-4 border-mogao-ochre-400 bg-mogao-ochre-50 text-sm text-mogao-ochre-700"
      >
        地图底图加载失败，已切换为散点图模式。
        <span class="text-mogao-ochre-500">（仍可正常查看各省数据）</span>
      </div>

      <!-- 概览统计卡片 -->
      <div v-if="overview" class="grid grid-cols-2 md:grid-cols-4 gap-4 mb-8">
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

      <!-- 图表区域：地图 + 工艺饼图 -->
      <div class="grid grid-cols-1 lg:grid-cols-2 gap-8">
        <!-- 地理分布地图 -->
        <div class="card-mogao min-w-0 p-4 sm:p-6">
          <h3 class="font-serif text-lg font-semibold text-mogao-lapis-800 mb-4">
            站内馆藏地理分布
          </h3>
          <div v-if="geoData?.length" class="relative h-72 md:h-[500px]" :aria-busy="geoLoading">
            <div ref="geoChartRef" class="h-full" />
            <p v-if="geoLoading" role="status" class="absolute inset-0 grid place-items-center text-sm text-mogao-ochre-700">
              正在加载地图底图…
            </p>
          </div>
          <p v-else class="text-sm text-mogao-ochre-700">{{ geoData ? "暂无地理分布数据" : "地理分布数据加载失败" }}</p>
        </div>

        <!-- 工艺柱状图 -->
        <div class="card-mogao min-w-0 p-4 sm:p-6">
          <h3 class="font-serif text-lg font-semibold text-mogao-lapis-800 mb-4">
            工艺类型分布
          </h3>
          <div v-if="craftFlow?.length" ref="craftChartRef" class="h-80 md:h-[600px]" />
          <p v-else class="text-sm text-mogao-ochre-700">{{ craftFlow ? "暂无工艺数据" : "工艺数据加载失败" }}</p>
        </div>
      </div>

      <!-- 工艺流向旭日图 -->
      <div class="card-mogao mt-8 p-4 sm:p-6">
        <h3 class="font-serif text-lg font-semibold text-mogao-lapis-800 mb-4">
          朝代 → 民族 → 工艺 流向图
        </h3>
        <p v-if="sankeyData?.links.length" class="text-xs text-mogao-ochre-500 -mt-2 mb-4">
          内圈为朝代，中圈为民族，外圈为工艺 — 点击扇区可深入查看
        </p>
        <div
          v-if="!sankeyData || sankeyData.links.length === 0"
          class="aspect-[2/1] bg-gradient-to-br from-mogao-leadwhite-50 to-mogao-ochre-50 rounded flex items-center justify-center"
        >
          <div class="text-center">
            <span class="text-5xl block mb-3">&#x26b3;</span>
            <p class="text-sm text-mogao-ochre-700">{{ sankeyData ? "暂无足够数据生成流向图" : "流向图数据加载失败" }}</p>
          </div>
        </div>
        <div v-else ref="sunburstChartRef" class="h-80 md:h-[600px]" />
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
                <th scope="row" class="px-2 py-2 font-normal">{{ row.name }}</th>
                <td class="px-2 py-2 text-right tabular-nums">{{ row.count }}</td>
              </tr>
              <tr v-if="!table.rows.length"><td colspan="2" class="px-2 py-2 text-mogao-ochre-700">{{ table.unavailable ? "数据加载失败" : "暂无数据" }}</td></tr>
            </tbody>
          </table>
        </div>
      </section>
    </template>
  </div>
</template>

<script setup lang="ts">
import { ref, computed, nextTick, onMounted, onUnmounted, type Ref, type ComputedRef } from 'vue'
import * as echarts from 'echarts/core'
import { PieChart, MapChart, ScatterChart, EffectScatterChart, BarChart, SunburstChart } from 'echarts/charts'
import {
  GridComponent, TooltipComponent, LegendComponent,
  GeoComponent, VisualMapComponent,
} from 'echarts/components'
import { CanvasRenderer } from 'echarts/renderers'
import { statisticsAPI } from '@/services/api'
import { provinceCoordinates, mogaoColors, craftColors } from '@/utils'
import Skeleton from '@/components/Common/Skeleton.vue'
import type {
  GeoDataItem, CraftFlowItem, OverviewStats, SankeyData,
} from '@/types/statistics'
import type { ApiResponse } from '@/types/api'
import type { EChartsOption } from 'echarts'

echarts.use([
  PieChart, MapChart, ScatterChart, EffectScatterChart, BarChart, SunburstChart,
  GridComponent, TooltipComponent, LegendComponent,
  GeoComponent, VisualMapComponent,
  CanvasRenderer,
])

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

const loading: Ref<boolean> = ref(true)
const retrying = ref(false);
const geoLoading = ref(true);
const geoRequest = new AbortController();
const geoData: Ref<GeoDataItem[] | null> = ref(null)
const craftFlow: Ref<CraftFlowItem[] | null> = ref(null)
const overview: Ref<OverviewStats | null> = ref(null)
const sankeyData: Ref<SankeyData | null> = ref(null)
const unavailableSections = computed(() => [
  !overview.value && "概览统计",
  !geoData.value && "地理分布",
  !craftFlow.value && "工艺统计",
  !sankeyData.value && "流向图",
].filter(Boolean));
const tables = computed(() => [
  { label: "省份", unavailable: !geoData.value, rows: (geoData.value ?? []).map(({ province, count }) => ({ name: province, count })) },
  { label: "工艺", unavailable: !craftFlow.value, rows: (craftFlow.value ?? []).map(({ craft, count }) => ({ name: craft, count })) },
]);

/** 是否有注册好的 GeoJSON（用于 MapChart） */
const chinaGeoRegistered: Ref<boolean> = ref(false)
/** 是否触发了降级模式（散点图） */
const geoFallback: Ref<boolean> = ref(false)

// ───────── DOM refs ─────────

const geoChartRef: Ref<HTMLElement | null> = ref(null)
const craftChartRef: Ref<HTMLElement | null> = ref(null)
const sunburstChartRef: Ref<HTMLElement | null> = ref(null)

let geoChart: echarts.ECharts | null = null
let craftChart: echarts.ECharts | null = null
let sunburstChart: echarts.ECharts | null = null
let resizeHandler: (() => void) | null = null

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
 * 全部失败则标记 geoFallback=true 切换为散点图
 */
async function loadChinaGeoJSON(signal: AbortSignal): Promise<void> {
  const sources = [
    { url: '/geojson/china.json', label: 'local' },
    { url: 'https://geo.datav.aliyun.com/areas_v3/bound/100000_full.json', label: 'CDN' },
  ]

  for (const src of sources) {
    try {
      const resp = await fetch(src.url, { signal: AbortSignal.any([signal, AbortSignal.timeout(8000)]) });
      if (!resp.ok) continue
      const json = await resp.json()
      if (signal.aborted) return;
      echarts.registerMap('china', json)
      chinaGeoRegistered.value = true
      return
    } catch {
      if (signal.aborted) return;
    }
  }

  // 全部失败 → 降级
  geoFallback.value = true
  chinaGeoRegistered.value = false
}

// ───────── 图表 Option 构建 ─────────

function buildGeoOption(): EChartsOption {
  if (!geoData.value) return {}

  // 有地图底图 → MapChart + effectScatter 叠加
  if (chinaGeoRegistered.value) {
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

/**
 * 将桑基图数据（nodes + links）转换为旭日图层级数据
 * 链路结构：朝代 → 民族 → 工艺
 */
function buildSunburstData(): Record<string, any> | null {
  if (!sankeyData.value) return null

  const { nodes, links } = sankeyData.value

  // 推断节点层级：仅 source → dynasty；source+target → ethnic；仅 target → craft
  const allSources = new Set(links.map((l) => l.source))
  const allTargets = new Set(links.map((l) => l.target))
  const nodeLevel: Record<string, 'dynasty' | 'ethnic' | 'craft'> = {}

  for (const node of nodes) {
    if (allSources.has(node.name) && !allTargets.has(node.name)) {
      nodeLevel[node.name] = 'dynasty'
    } else if (allSources.has(node.name) && allTargets.has(node.name)) {
      nodeLevel[node.name] = 'ethnic'
    } else if (!allSources.has(node.name) && allTargets.has(node.name)) {
      nodeLevel[node.name] = 'craft'
    }
  }

  // 构建 ethnic → craft 映射
  const ethnicCrafts: Record<string, Array<{ name: string; value: number }>> = {}
  for (const l of links) {
    const srcLevel = nodeLevel[l.source]
    const tgtLevel = nodeLevel[l.target]
    if (srcLevel === 'ethnic' && tgtLevel === 'craft') {
      if (!ethnicCrafts[l.source]) ethnicCrafts[l.source] = []
      ethnicCrafts[l.source].push({ name: l.target, value: l.value })
    }
  }

  // 构建 dynasty → ethnic 映射
  const dynastyChildren: Record<string, Array<{ name: string; value: number; children: any[] }>> = {}
  for (const l of links) {
    const srcLevel = nodeLevel[l.source]
    const tgtLevel = nodeLevel[l.target]
    if (srcLevel === 'dynasty' && tgtLevel === 'ethnic') {
      if (!dynastyChildren[l.source]) dynastyChildren[l.source] = []
      dynastyChildren[l.source].push({
        name: l.target,
        value: l.value,
        children: (ethnicCrafts[l.target] || []).map((c) => ({
          name: c.name,
          value: c.value,
        })),
      })
    }
  }

  // 构建顶级 sunburst data
  const result: Record<string, any>[] = []
  for (const dynasty of Object.keys(dynastyChildren)) {
    result.push({
      name: dynasty,
      itemStyle: { color: '#2E4A7A' },
      children: dynastyChildren[dynasty].map((eth) => ({
        name: eth.name,
        itemStyle: { color: '#C43A31' },
        children: eth.children.map((craft) => ({
          name: craft.name,
          value: craft.value,
          itemStyle: { color: '#2E7D5A' },
        })),
      })),
    })
  }

  return result
}

/**
 * 旭日图：朝代 → 民族 → 工艺 三层环形展示
 * 内圈=朝代，中圈=民族，外圈=工艺
 */
function buildSunburstOption(): EChartsOption {
  const data = buildSunburstData()
  if (!data) return {}

  return {
    tooltip: {
      trigger: 'item',
      formatter: (params: any) => {
        // 构建完整路径
        const path: string[] = []
        let node = params
        while (node) {
          if (node.name) path.unshift(node.name)
          node = node.parentNode
        }
        const pct = params.percent ? ` (${params.percent}%)` : ''
        return `${path.join(' → ')}<br/>关联数量：${params.value ?? '-'} 件${pct}`
      },
    },
    series: [{
      type: 'sunburst',
      data: data as any[],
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

// ───────── 图表生命周期 ─────────

function initCharts(): void {
  if (!geoLoading.value && !geoChart && geoChartRef.value) {
    geoChart = echarts.init(geoChartRef.value);
    geoChart.setOption(buildGeoOption());
  }

  // 工艺柱状图
  if (!craftChart && craftChartRef.value) {
    craftChart = echarts.init(craftChartRef.value)
    craftChart.setOption(buildCraftOption())
  }

  // 旭日图（仅在有数据时渲染）
  if (!sunburstChart && sunburstChartRef.value) {
    sunburstChart = echarts.init(sunburstChartRef.value)
    sunburstChart.setOption(buildSunburstOption())
  }

  if (resizeHandler) return;
  resizeHandler = () => {
    geoChart?.resize()
    craftChart?.resize()
    sunburstChart?.resize()
  }
  window.addEventListener('resize', resizeHandler)
}

function disposeCharts(): void {
  geoChart?.dispose()
  craftChart?.dispose()
  sunburstChart?.dispose()
  geoChart = null
  craftChart = null
  sunburstChart = null
  if (resizeHandler) {
    window.removeEventListener('resize', resizeHandler)
    resizeHandler = null
  }
}

// ───────── 数据获取 ─────────

async function loadSection<T>(target: Ref<T | null>, get: () => Promise<ApiResponse<T>>): Promise<void> {
  if (target.value !== null) return;
  try {
    const result = await get();
    if (!geoRequest.signal.aborted && result.code === 0 && result.data != null) {
      target.value = result.data;
    }
  } catch {
    // An unavailable section stays eligible for retry.
  }
}

async function loadStatistics(): Promise<void> {
  if (retrying.value) return;
  retrying.value = true;
  await Promise.all([
    loadSection(geoData, statisticsAPI.getGeoDistribution),
    loadSection(craftFlow, statisticsAPI.getCraftFlow),
    loadSection(overview, statisticsAPI.getOverview),
    loadSection(sankeyData, statisticsAPI.getSankey),
  ]);
  if (geoRequest.signal.aborted) return;
  loading.value = false;
  retrying.value = false;
  await nextTick();
  if (!geoRequest.signal.aborted) initCharts();
}

onMounted(async () => {
  void loadStatistics();
  await loadChinaGeoJSON(geoRequest.signal);
  if (geoRequest.signal.aborted) return;
  geoLoading.value = false;
  await nextTick();
  if (!geoRequest.signal.aborted) initCharts();
});

onUnmounted(() => {
  geoRequest.abort();
  disposeCharts();
});
</script>
