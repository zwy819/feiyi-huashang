<template>
  <nav aria-label="后台菜单" class="flex-1 space-y-1 p-3">
    <RouterLink
      v-for="section in adminSections"
      :key="section.to"
      :to="section.to"
      :aria-current="isAdminSection(route.path, section.to) ? 'page' : undefined"
      class="flex min-h-10 items-center rounded-control px-4 py-2 text-sm font-medium transition-colors duration-[180ms] [--focus-color:white]"
      :class="isAdminSection(route.path, section.to)
        ? 'bg-white/15 text-mogao-gold-200'
        : 'text-white/75 hover:bg-white/10 hover:text-white'"
      @click="$emit('navigate')"
    >
      {{ section.label }}
    </RouterLink>
  </nav>
</template>

<script setup lang="ts">
import { RouterLink, useRoute } from "vue-router";
import { adminSections, isAdminSection } from "./adminSections";

const route = useRoute();
defineEmits<{ navigate: [] }>();
</script>
