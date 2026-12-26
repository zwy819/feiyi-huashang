<template>
  <div class="museum">
    <section class="carousel" :class="{ backwards, automatic }" aria-label="主题特展" aria-roledescription="轮播">
      <div
        v-for="(exhibit, index) in shows"
        :key="exhibit.theme"
        class="feature"
        :class="[exhibit.theme, { active: index === current, leaving: index === previous }]"
        :inert="index !== current"
      >
        <picture v-if="requested.has(index)">
          <source media="(max-width: 700px)" :srcset="exhibit.mobileImage" />
          <img :src="exhibit.image" :alt="exhibit.alt" :fetchpriority="index === current ? 'high' : 'low'" />
        </picture>
        <div class="feature-copy">
          <span class="kicker"><i aria-hidden="true"></i>{{ exhibit.region }}</span>
          <div class="title-row flex items-start">
            <h1>{{ exhibit.title }}</h1>
            <span class="seal">特展</span>
          </div>
          <p>{{ exhibit.intro }}<br />{{ exhibit.description }}</p>
          <RouterLink
            class="btn-mogao-primary btn-lg primary"
            :to="destination(exhibit.garment)"
            @focus="linkFocused = true"
            @blur="linkFocused = false"
            @pointerenter="linkHovered = $event.pointerType === 'mouse'"
            @pointerleave="linkHovered = false"
          >
            走进特展 <AppIcon name="arrowRight" class="text-xl" />
          </RouterLink>
        </div>
      </div>
      <div class="steps absolute flex items-center" :class="{ dark: show.theme !== 'silver' }">
        <button
          type="button"
          class="btn-mogao-icon circle"
          aria-label="上一场特展"
          @pointerenter="prepare(-1)"
          @focus="prepare(-1)"
          @click="switchShow(-1)"
        >
          <AppIcon name="arrowRight" class="rotate-180" />
        </button>
        <button
          type="button"
          class="btn-mogao-icon circle"
          aria-label="下一场特展"
          @pointerenter="prepare(1)"
          @focus="prepare(1)"
          @click="switchShow(1)"
        >
          <AppIcon name="arrowRight" />
        </button>
        <button
          type="button"
          class="btn-mogao-icon circle"
          :aria-label="paused ? '继续轮播' : '暂停轮播'"
          @click="paused = !paused"
        >
          <AppIcon :name="paused ? 'play' : 'pause'" />
        </button>
        <strong>{{ String(current + 1).padStart(2, "0") }}</strong>
        <span class="track">
          <span :style="{ width: `${100 / shows.length}%`, transform: `translateX(${current * 100}%)` }" />
        </span>
        <small>{{ String(shows.length).padStart(2, "0") }}</small>
      </div>
    </section>

    <section class="featured" :aria-busy="loading">
      <header class="mb-4 flex items-center justify-between">
        <h2 class="flex items-center">馆藏精选</h2>
        <RouterLink class="all" to="/explore">
          浏览全部{{ total === undefined ? "" : ` ${total} 件` }} <AppIcon name="arrowRight" class="text-lg" />
        </RouterLink>
      </header>
      <div v-if="loading" class="shelf loading-placeholder" aria-hidden="true">
        <div v-for="name in featuredNames" :key="name" class="piece" />
      </div>
      <div v-else-if="failed" class="flex items-center justify-center gap-4 py-8" role="status">
        馆藏加载失败
        <button type="button" class="btn-mogao-ghost btn-sm" @click="loadCollection">重新加载</button>
      </div>
      <div v-else-if="featured.length" class="shelf">
        <RouterLink v-for="item in featured" :key="item.id" class="piece" :to="`/detail/${item.id}`">
          <img v-if="item.image_url" :src="item.image_url" alt="" />
          <b>{{ item.name }}</b>
          <small>{{ item.province }} · {{ item.craft.split("+")[0] }}</small>
          <AppIcon name="arrowRight" class="mt-auto -rotate-45 text-lg" />
        </RouterLink>
      </div>
      <p v-else class="py-8 text-center">暂无精选馆藏</p>
    </section>
  </div>
</template>

<script setup lang="ts">
import { computed, onBeforeUnmount, onMounted, ref, watch, watchEffect } from "vue";
import AppIcon from "@/components/Common/AppIcon.vue";
import { useAiChat } from "@/composables/useAiChat";
import { garmentAPI } from "@/services/api";
import type { Garment } from "@/types/garment";
import silver from "./images/silver.webp";
import silverMobile from "./images/silver-mobile.webp";
import indigo from "./images/indigo.webp";
import indigoMobile from "./images/indigo-mobile.webp";
import phoenix from "./images/phoenix.webp";
import phoenixMobile from "./images/phoenix-mobile.webp";

const shows = [
  {
    title: "苗岭银装",
    garment: "苗族银衣",
    region: "贵州 · 苗族银饰锻造",
    theme: "silver",
    image: silver,
    mobileImage: silverMobile,
    alt: "身着刺绣盛装与苗银头饰的女子",
    intro: "从领口的银铃到衣摆的银坠，",
    description: "看苗族银匠如何把一片银锻成一身盛装。",
  },
  {
    title: "蜡绘靛蓝",
    garment: "布依族蜡染裙",
    region: "贵州 · 布依族蜡染",
    theme: "indigo",
    image: indigo,
    mobileImage: indigoMobile,
    alt: "深蓝棉布上的蜡染漩涡与冰裂纹",
    intro: "铜刀蘸蜡，落笔成纹。",
    description: "循着裙上的漩涡，细看靛蓝里自然生长的冰裂纹。",
  },
  {
    title: "金线绣凤",
    garment: "广东潮绣婚服",
    region: "广东 · 潮绣",
    theme: "silk",
    image: phoenix,
    mobileImage: phoenixMobile,
    alt: "绛红绸面上的金线凤凰与牡丹",
    intro: "以金银线盘出龙凤与牡丹，",
    description: "近看潮绣婚服上如浮雕般隆起的针脚。",
  },
];
const current = ref(0);
const previous = ref<number>();
const backwards = ref(false);
const automatic = ref(false);
const requested = ref(new Set([0]));
const paused = ref(window.matchMedia("(prefers-reduced-motion: reduce)").matches);
const linkFocused = ref(false);
const linkHovered = ref(false);
const hidden = ref(document.hidden);
const show = computed(() => shows[current.value]);
const featuredNames = ["苗族银衣", "布依族蜡染裙", "四川蜀绣嫁衣", "傣族筒裙"];
const collection = ref(new Map<string, Garment>());
const featured = computed(() => featuredNames.map(name => collection.value.get(name)).filter(item => !!item));
const total = ref<number>();
const loading = ref(true);
const failed = ref(false);
const request = new AbortController();
const ai = useAiChat();

function prepare(step: number) {
  const index = (current.value + step + shows.length) % shows.length;
  requested.value.add(index);
  return index;
}

function switchShow(step: number, source: "manual" | "auto" = "manual") {
  backwards.value = step < 0;
  automatic.value = source === "auto";
  previous.value = current.value;
  current.value = prepare(step);
}

function syncVisibility() {
  hidden.value = document.hidden;
}

watch([current, paused, hidden, linkFocused, linkHovered, ai.isOpen], (_, __, onCleanup) => {
  if (paused.value || hidden.value || linkFocused.value || linkHovered.value || ai.isOpen.value) return;
  const preload = window.setTimeout(() => prepare(1), 4000);
  const timer = window.setTimeout(() => switchShow(1, "auto"), 6000);
  onCleanup(() => {
    window.clearTimeout(preload);
    window.clearTimeout(timer);
  });
}, { immediate: true });

watchEffect(() => {
  const name = show.value.garment;
  ai.homeExhibit.value = { page: "home", garment_id: collection.value.get(name)?.id, garment_name: name };
});

async function loadCollection() {
  loading.value = true;
  failed.value = false;
  const names = new Set([...featuredNames, ...shows.map(item => item.garment)]);
  try {
    for (let page = 1; names.size > 0; page++) {
      const { data } = await garmentAPI.list({ page, limit: 100 }, request.signal);
      total.value = data.total;
      for (const item of data.items) {
        if (names.delete(item.name)) collection.value.set(item.name, item);
      }
      if (page * data.limit >= data.total) break;
    }
  } catch {
    if (!request.signal.aborted) failed.value = true;
  } finally {
    loading.value = false;
  }
}

function destination(name: string) {
  const item = collection.value.get(name);
  return item ? `/detail/${item.id}` : { path: "/explore", query: { search: name } };
}

onMounted(() => {
  document.addEventListener("visibilitychange", syncVisibility);
  void loadCollection();
});

onBeforeUnmount(() => {
  document.removeEventListener("visibilitychange", syncVisibility);
  ai.homeExhibit.value = undefined;
  request.abort();
});
</script>

<style scoped src="./exhibitions.css"></style>
