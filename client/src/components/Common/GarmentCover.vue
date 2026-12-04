<template>
  <figure class="relative grid place-items-center overflow-hidden bg-mogao-ochre-100">
    <img
      v-if="src && failedUrl !== src"
      :src="src"
      :alt="name"
      width="720"
      height="540"
      :loading="priority ? 'eager' : 'lazy'"
      :fetchpriority="priority ? 'high' : 'auto'"
      class="h-full w-full object-cover"
      @error="failedUrl = src"
    />
    <div v-else class="grid h-full w-full place-items-center bg-gradient-to-br from-mogao-leadwhite-50 to-mogao-ochre-100 text-sm text-mogao-ochre-700">
      暂无馆藏图
    </div>
    <figcaption
      v-if="reconstruction && failedUrl !== src"
      class="absolute bottom-2 left-2 rounded bg-mogao-lapis-900/90 px-2 py-1 text-[11px] text-white"
    >数字复原图</figcaption>
  </figure>
</template>

<script setup lang="ts">
import { computed, ref } from "vue";

const props = defineProps<{ name: string; image?: string; priority?: boolean }>();
const failedUrl = ref("");
const renders: Record<string, string> = {
  "苗族百褶裙": "/covers/miao-pleated-skirt.webp",
  "苗族银衣": "/covers/miao-silver-garment.webp",
  "布依族蜡染裙": "/covers/buyi-batik-skirt.webp",
  "苏绣旗袍": "/covers/suzhou-embroidered-qipao.webp",
};
const src = computed(() => props.image || renders[props.name] || "");
const reconstruction = computed(() => src.value.startsWith("/covers/"));
</script>
