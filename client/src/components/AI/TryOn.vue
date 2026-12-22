<template>
  <button ref="trigger" type="button" class="btn-mogao-primary mb-4 inline-flex items-center gap-2 text-sm" @click="open = true">
    <AppIcon name="camera" class="text-base" />
    拍照试衣
  </button>

  <AppSheet
    :open="open"
    title="拍照试衣"
    content-class="absolute inset-x-0 bottom-0 max-h-[90dvh] overflow-y-auto rounded-t-2xl border border-mogao-ochre-200 bg-mogao-leadwhite-50 shadow-mogao-lg sm:inset-x-auto sm:bottom-auto sm:left-1/2 sm:top-1/2 sm:w-[min(44rem,calc(100vw-2rem))] sm:-translate-x-1/2 sm:-translate-y-1/2 sm:rounded-2xl"
    @close="close"
    @focus-close="restoreFocus"
  >
    <header class="flex items-start justify-between gap-4 border-b border-mogao-ochre-200 px-5 py-4 sm:px-6">
      <div>
        <p class="font-serif text-lg font-semibold text-mogao-lapis-800">拍照试衣</p>
        <p class="mt-1 text-sm text-mogao-ochre-700">{{ garment.name }}</p>
      </div>
      <button type="button" aria-label="关闭试衣" class="btn-mogao-secondary text-sm" @click="close">关闭</button>
    </header>

    <div class="space-y-4 px-5 pb-[max(1.25rem,env(safe-area-inset-bottom))] pt-4 sm:px-6">
      <div v-if="photoUrl" class="grid grid-cols-2 gap-3">
        <figure class="min-w-0">
          <img :src="photoUrl" alt="人物照片" class="h-[min(48dvh,22rem)] w-full rounded-lg bg-mogao-ochre-100 object-contain" />
          <figcaption class="mt-2 text-sm font-medium text-mogao-lapis-800">人物照片</figcaption>
        </figure>
        <figure class="min-w-0">
          <div class="relative h-[min(48dvh,22rem)] overflow-hidden rounded-lg bg-mogao-ochre-100">
            <img
              :src="resultUrl || garment.image_url"
              :alt="resultUrl ? 'AI 生成的试衣效果' : garment.name"
              class="h-full w-full object-contain"
            />
            <div
              v-if="progress"
              class="absolute inset-0 flex flex-col items-center justify-center gap-3 bg-mogao-lapis-900/80 px-2 text-white backdrop-blur-sm"
            >
              <div class="relative grid size-12 place-items-center rounded-full border border-mogao-gold-200/30 sm:size-16">
                <span class="absolute -inset-px animate-spin rounded-full border-2 border-transparent border-t-mogao-gold-200" />
                <AppIcon name="robe" class="text-2xl text-mogao-gold-100 sm:text-3xl" />
              </div>
              <p role="status" class="text-center text-sm font-medium">{{ phaseLabels[progress.phase] }}</p>
              <div
                role="progressbar"
                :aria-label="phaseLabels[progress.phase]"
                :aria-valuenow="progress.percent"
                class="h-1.5 w-4/5 max-w-48 overflow-hidden rounded-full bg-white/20"
              >
                <div
                  class="h-full rounded-full bg-mogao-gold-200"
                  :class="{ 'try-on-sweep': progress.percent === undefined }"
                  :style="progress.percent === undefined ? undefined : { width: progress.percent + '%' }"
                />
              </div>
              <span class="text-xs tabular-nums text-mogao-leadwhite-200">
                {{ progress.percent === undefined ? `已等待 ${elapsed} 秒` : `${progress.percent}%` }}
              </span>
            </div>
          </div>
          <figcaption class="mt-2 text-sm font-medium text-mogao-lapis-800">{{ resultUrl ? "AI 试衣效果" : "馆藏参考图" }}</figcaption>
        </figure>
      </div>
      <div v-else class="flex items-center gap-4 rounded-lg border border-mogao-ochre-200 bg-white p-3">
        <img :src="garment.image_url" :alt="garment.name" class="h-24 w-24 shrink-0 rounded-md bg-mogao-ochre-100 object-contain" />
        <p class="text-sm leading-relaxed text-mogao-lapis-700">请拍摄或上传一张光线充足的单人正面照，尽量拍到全身。</p>
      </div>

      <p v-if="!resultUrl" class="text-xs leading-relaxed text-mogao-ochre-700">请使用本人或已获授权的照片。点击生成后，照片会发送至阿里云百炼处理。</p>
      <p v-if="error" role="alert" class="text-sm text-mogao-cinnabar">{{ error }}</p>
      <p v-if="preparing" role="status" class="flex items-center gap-2 text-sm text-mogao-lapis-700">
        <AppIcon name="loading" class="animate-spin" />
        正在准备照片…
      </p>

      <input ref="upload" type="file" accept="image/*" class="hidden" @change="selectPhoto" />
      <input ref="camera" type="file" accept="image/*" capture="user" class="hidden" @change="selectPhoto" />
      <div class="flex flex-wrap items-center gap-2">
        <button type="button" class="btn-mogao-secondary text-sm disabled:opacity-50" :disabled="!!progress" @click="camera?.click()">拍照</button>
        <button type="button" class="btn-mogao-secondary text-sm disabled:opacity-50" :disabled="!!progress" @click="upload?.click()">
          {{ photoUrl ? "更换照片" : "上传照片" }}
        </button>
        <a v-if="resultUrl" :href="resultUrl" :download="`${garment.name}-试衣.png`" class="btn-mogao-primary text-sm">下载试衣照</a>
        <button
          v-else-if="photoUrl"
          type="button"
          :disabled="preparing || !!progress"
          class="btn-mogao-primary text-sm disabled:opacity-70"
          @click="generate"
        >
          <span class="block min-w-[5em]">{{ progress ? "生成中…" : "生成试衣照" }}</span>
        </button>
      </div>
    </div>
  </AppSheet>
</template>

<script setup lang="ts">
import { onBeforeUnmount, ref } from "vue";
import AppIcon from "@/components/Common/AppIcon.vue";
import AppSheet from "@/components/Common/AppSheet.vue";
import { aiAPI, type TryOnProgress } from "@/services/ai";
import type { Garment } from "@/types/garment";

const props = defineProps<{ garment: Garment }>();
const trigger = ref<HTMLButtonElement | null>(null);
const upload = ref<HTMLInputElement | null>(null);
const camera = ref<HTMLInputElement | null>(null);
const open = ref(false);
const preparing = ref(false);
const phaseLabels = {
  uploading: "正在上传照片",
  generating: "正在生成试衣照",
  receiving: "正在接收试衣照",
};
const progress = ref<TryOnProgress | null>(null);
const elapsed = ref(0);
const photoUrl = ref("");
const resultUrl = ref("");
const error = ref("");
let photo: Blob | null = null;
let photoVersion = 0;
let request: AbortController | null = null;

function clearPhotos(): void {
  URL.revokeObjectURL(photoUrl.value);
  URL.revokeObjectURL(resultUrl.value);
  photoUrl.value = "";
  resultUrl.value = "";
  photo = null;
}

function close(): void {
  open.value = false;
  photoVersion++;
  request?.abort();
  request = null;
  progress.value = null;
  preparing.value = false;
  error.value = "";
  clearPhotos();
}

function restoreFocus(event: Event): void {
  event.preventDefault();
  trigger.value?.focus();
}

async function selectPhoto(event: Event): Promise<void> {
  const input = event.target as HTMLInputElement;
  const file = input.files?.[0];
  input.value = "";
  if (!file || !open.value || progress.value) return;

  const version = ++photoVersion;
  clearPhotos();
  error.value = "";
  if (file.size > 20 * 1024 * 1024) {
    preparing.value = false;
    error.value = "请选择小于 20 MB 的照片";
    return;
  }
  preparing.value = true;
  try {
    const prepared = await preparePhoto(file);
    if (version !== photoVersion) return;
    photo = prepared;
    photoUrl.value = URL.createObjectURL(prepared);
  } catch {
    if (version === photoVersion) {
      error.value = "请使用清晰的正面照片，支持 JPG、PNG 或 WebP";
    }
  } finally {
    if (version === photoVersion) preparing.value = false;
  }
}

async function preparePhoto(file: File): Promise<Blob> {
  const image = await createImageBitmap(file, { imageOrientation: "from-image" });
  const canvas = document.createElement("canvas");
  try {
    const scale = Math.min(1, 1600 / Math.max(image.width, image.height));
    canvas.width = Math.round(image.width * scale);
    canvas.height = Math.round(image.height * scale);
    if (Math.min(canvas.width, canvas.height) < 128 ||
      Math.max(canvas.width, canvas.height) > Math.min(canvas.width, canvas.height) * 10) {
      throw new Error("请选择一张清晰的正面人物照片");
    }
    const context = canvas.getContext("2d", { alpha: false });
    if (!context) throw new Error("无法处理照片");
    context.fillStyle = "#fff";
    context.fillRect(0, 0, canvas.width, canvas.height);
    context.imageSmoothingQuality = "high";
    context.drawImage(image, 0, 0, canvas.width, canvas.height);
  } finally {
    image.close();
  }
  return new Promise((resolve, reject) => {
    canvas.toBlob(blob => {
      if (blob) resolve(blob);
      else reject(new Error("无法处理照片"));
    }, "image/jpeg", 0.9);
  });
}

async function generate(): Promise<void> {
  if (!photo || request) return;
  const controller = new AbortController();
  request = controller;
  progress.value = { phase: "uploading", percent: 0 };
  elapsed.value = 0;
  const started = performance.now();
  const timer = window.setInterval(() => {
    elapsed.value = Math.floor((performance.now() - started) / 1000);
  }, 1000);
  error.value = "";
  try {
    const result = await aiAPI.tryOn(props.garment.id, photo, controller.signal, update => {
      if (request === controller) progress.value = update;
    });
    if (!controller.signal.aborted) resultUrl.value = URL.createObjectURL(result);
  } catch (cause) {
    if (!controller.signal.aborted) {
      error.value = cause instanceof Error ? cause.message : "试衣生成失败，请稍后再试";
    }
  } finally {
    window.clearInterval(timer);
    if (request === controller) {
      request = null;
      progress.value = null;
    }
  }
}

onBeforeUnmount(close);
</script>

<style scoped>
.try-on-sweep {
  width: 40%;
  transform: translateX(75%);
  animation: try-on-sweep 1.6s ease-in-out infinite alternate;
}

@keyframes try-on-sweep {
  from { transform: translateX(0); }
  to { transform: translateX(150%); }
}
</style>
