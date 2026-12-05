<template>
  <section class="mt-3 rounded-lg border border-mogao-ochre-200 bg-mogao-ochre-50 p-3" aria-label="路线预览">
    <h3 class="text-sm font-semibold text-mogao-lapis-800">
      {{ preview.mode === "adjust" ? "剩余路线调整" : "参观路线预览" }}
    </h3>
    <p v-if="preview.message" class="mt-2 text-xs text-mogao-cinnabar-700">{{ preview.message }}</p>
    <template v-else-if="preview.plan">
      <p class="mt-1 text-xs text-mogao-ochre-600">{{ preview.plan.title }} · 预计 {{ preview.plan.total_minutes }} 分钟</p>
      <ol class="mt-2 list-decimal space-y-2 pl-5 text-xs text-mogao-lapis-700">
        <li v-for="stop in preview.plan.stops" :key="stop.annotation_id">
          <div class="flex items-start gap-2">
            <GarmentCover :name="stop.name" :image="stop.image_url" class="aspect-[4/3] w-20 shrink-0 rounded-md" />
            <div class="min-w-0">
              <span class="font-semibold">{{ stop.name }} · {{ stop.annotation_title }}</span>
              <p class="mt-0.5 text-mogao-ochre-700">{{ stop.duration_min }} 分钟 · {{ stop.reason }}</p>
            </div>
          </div>
        </li>
      </ol>
      <p v-if="notice" role="status" class="mt-2 text-xs text-mogao-ochre-700">{{ notice }}</p>
      <button v-else type="button" class="btn-mogao-primary mt-3 text-xs" @click="$emit('apply')">
        {{ preview.mode === "adjust" ? "应用调整" : "开始参观" }}
      </button>
    </template>
  </section>
</template>

<script setup lang="ts">
import GarmentCover from "@/components/Common/GarmentCover.vue";
import type { TourPreview } from "@/services/tour";

defineProps<{ preview: TourPreview; notice?: string }>();
defineEmits<{ apply: [] }>();
</script>
