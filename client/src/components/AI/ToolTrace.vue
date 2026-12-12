<template>
  <div v-if="tools.length" class="mt-3 rounded-lg border border-mogao-ochre-200 bg-mogao-ochre-50/60 overflow-hidden">
    <button
      class="w-full flex items-center justify-between gap-3 px-3 py-2 text-left"
      :aria-expanded="expanded"
      @click="expanded = !expanded"
    >
      <span class="flex items-center gap-2 text-xs text-mogao-lapis-600">
        <span class="w-1.5 h-1.5 rounded-full bg-mogao-malachite-500" />
        工具调用 {{ tools.length }} 次 · 完成 {{ tools.filter(tool => tool.status === 'done').length }} 次<span v-if="tools.some(tool => tool.status === 'error')">，失败 {{ tools.filter(tool => tool.status === 'error').length }} 次</span>
      </span>
      <span class="text-[11px] text-mogao-ochre-500">{{ expanded ? '收起' : '查看过程' }}</span>
    </button>
    <Transition name="trace">
      <ol v-if="expanded" class="px-3 pb-3 space-y-2 border-t border-mogao-ochre-200 pt-2">
        <li v-for="(tool, index) in tools" :key="`${tool.name}-${index}`" class="flex items-start gap-2 text-[11px]">
          <AppIcon
            :name="tool.status === 'error' ? 'warning' : toolIcon(tool.name)"
            class="mt-0.5 text-sm"
            :class="tool.status === 'error' ? 'text-mogao-cinnabar' : 'text-mogao-gold-600'"
          />
          <span class="flex-1">
            <span class="text-mogao-lapis-700">{{ toolLabel(tool.name) }}</span>
            <span class="text-mogao-ochre-500"> · {{ tool.summary }}</span>
          </span>
          <span class="text-mogao-ochre-400 tabular-nums">{{ tool.elapsed_ms }}ms</span>
        </li>
      </ol>
    </Transition>
  </div>
</template>

<script setup lang="ts">
import AppIcon from "@/components/Common/AppIcon.vue";
import type { IconName } from "@/components/Common/iconPaths";
import { ref } from 'vue'
import type { AiToolEvent } from '@/types/ai'

defineProps<{ tools: AiToolEvent[] }>()
const expanded = ref(false)

function toolLabel(name: string): string {
  switch (name) {
    case 'search_garments': return '检索馆藏'
    case 'get_garment_detail': return '查看馆藏档案'
    case 'resolve_spatial_context': return '定位当前热点'
    case 'get_annotations': return '查找 3D 热点'
    case "get_reconstruction": return "查询数字复原依据";
    case "plan_tour": return "规划参观路线";
    case "compare_garments": return "核对两侧馆藏";
    case 'find_similar': return '寻找相似馆藏'
    case 'get_statistics': return '查询馆藏统计'
    default: return name
  }
}

function toolIcon(name: string): IconName {
  switch (name) {
    case "get_statistics": return "chart";
    case "get_annotations": return "tag";
    case "get_reconstruction": return "tag";
    case "find_similar": return "similar";
    default: return "search";
  }
}
</script>

<style scoped>
.trace-enter-active,
.trace-leave-active {
  transition: opacity 0.18s ease;
}
.trace-enter-from,
.trace-leave-to {
  opacity: 0;
}
</style>
