<template>
  <template v-for="i in count" :key="i">
    <!-- Card 骨架 -->
    <div v-if="type === 'card'" :class="['loading-placeholder card-mogao overflow-hidden', className]" aria-hidden="true">
      <div class="aspect-[4/3] bg-mogao-ochre-100 animate-pulse" />
      <div class="p-4 space-y-2">
        <div class="h-4 w-3/4 bg-mogao-ochre-100 rounded animate-pulse" />
        <div class="h-3 w-1/2 bg-mogao-ochre-100 rounded animate-pulse" />
      </div>
    </div>

    <!-- Text 骨架 -->
    <div v-else-if="type === 'text'" :class="['loading-placeholder space-y-2', className]" aria-hidden="true">
      <div class="h-4 w-full bg-mogao-ochre-100 rounded animate-pulse" />
      <div class="h-4 w-5/6 bg-mogao-ochre-100 rounded animate-pulse" />
      <div class="h-4 w-2/3 bg-mogao-ochre-100 rounded animate-pulse" />
    </div>

    <!-- 默认 -->
    <div v-else :class="['loading-placeholder', className]" aria-hidden="true">
      <div class="h-full min-h-20 rounded bg-mogao-ochre-100 animate-pulse" />
    </div>
  </template>
</template>

<script setup lang="ts">
withDefaults(defineProps<{
  type?: "card" | "text";
  count?: number;
  className?: string;
}>(), { count: 1 });
</script>
