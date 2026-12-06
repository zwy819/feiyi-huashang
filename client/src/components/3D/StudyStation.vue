<template>
  <section class="space-y-3 rounded-xl border border-mogao-ochre-200 bg-white p-4 text-sm">
    <header class="flex flex-wrap items-center justify-between gap-2">
      <h2 class="font-serif text-lg font-semibold">研学路线 · 区分蜡染与贴布绣</h2>
      <button type="button" class="text-xs underline" @click="exit">退出研学</button>
    </header>
    <p class="font-medium">{{ stageLabel }}</p>
    <div class="flex flex-wrap gap-2">
      <button
        v-for="hotspot in hotspots" :key="hotspot.id" type="button" class="btn-mogao-secondary text-xs"
        @click="$emit('focus', hotspot.id)"
      >查看{{ hotspot.title }}</button>
    </div>
    <p>{{ instruction }}</p>
    <form
      v-if="progress.stage === 'diagnosis' && progress.answer === undefined"
      class="space-y-2"
      @submit.prevent="diagnose"
    >
      <label for="study-observation" class="block font-medium">用自己的话描述两处纹样的制作方法</label>
      <textarea
        id="study-observation" v-model="observation" rows="2" maxlength="240"
        class="w-full rounded border border-mogao-ochre-200 p-2"
      />
      <button type="submit" class="btn-mogao-primary text-xs" :disabled="pending || !observation.trim()">
        {{ pending ? "正在分析…" : "请 AI 分析我的观察" }}
      </button>
    </form>
    <fieldset v-if="choices.length && progress.answer === undefined" class="space-y-2">
      <legend class="mb-2 font-medium">{{ question }}</legend>
      <button v-for="(choice, index) in choices" :key="choice" type="button" class="btn-mogao-secondary block w-full text-left" :disabled="pending" @click="answer(index)">
        {{ choice }}
      </button>
    </fieldset>
    <div v-if="feedback" aria-live="polite" class="rounded-lg bg-mogao-ochre-50 p-3">{{ feedback }}</div>
    <p v-if="error" role="alert" class="text-mogao-cinnabar">{{ error }}</p>
    <button
      v-if="nextStage" type="button" class="btn-mogao-primary" :disabled="pending" @click="next"
    >{{ pending ? "正在加载…" : "前往下一站" }}</button>
    <button v-if="progress.stage === 'transfer' && progress.answer !== undefined" type="button" class="btn-mogao-primary" @click="exit">完成研学</button>
  </section>
</template>

<script setup lang="ts">
import { computed, onBeforeUnmount, ref } from "vue";
import { useRouter } from "vue-router";
import type { Annotation } from "@/types/annotation";
import {
  clearStudyProgress, diagnoseStudyAnswer, loadStudyStation, saveStudyProgress, studyChoices, studyFeedback, studyLocation,
  type StudyProgress, type StudyStage,
} from "@/services/studyTour";

const props = defineProps<{ progress: StudyProgress; annotations: Annotation[] }>();
const emit = defineEmits<{ focus: [id: number]; update: [progress: StudyProgress] }>();
const router = useRouter();
const pending = ref(false);
const error = ref("");
const observation = ref("");
const controller = new AbortController();
onBeforeUnmount(() => controller.abort());

const hotspots = computed(() => props.annotations.filter(item =>
  item.id === props.progress.annotationId || (props.progress.stage === "diagnosis" && item.title === "贴布绣饰"),
));
const stageLabel = computed(() => ({
  diagnosis: "第 1 站 · 观察彝族蜡染百褶裙",
  batik: "第 2 站 · 从制作过程辨认蜡染",
  applique: "第 2 站 · 从布片与接缝辨认贴布绣",
  transfer: "第 3 站 · 用新展品检验判断",
})[props.progress.stage]);
const instruction = computed(() => ({
  diagnosis: "打开裙身和裙摆的热点，分别观察纹样所在的位置。",
  applique: "打开贴布绣饰，找出另加的彩色布片与裙身底布的边界。",
  batik: "打开蜡染底纹，按绘蜡、浸染、脱蜡的顺序找出生成纹样的步骤。",
  transfer: "观察布依族蜡染裙的漩涡纹，试着从制作线索判断这件新展品的工艺。",
})[props.progress.stage]);
const question = computed(() => props.progress.stage === "diagnosis"
  ? "裙身的火焰纹和裙摆的彩色几何纹分别怎样做成？"
  : "漩涡纹用了什么工艺？哪条观察支持你的判断？");
const choices = computed(() => {
  if (props.progress.stage === "diagnosis") return studyChoices;
  if (props.progress.stage === "transfer") return [
    "蜡染。馆藏讲解记录了铜刀蘸蜡绘纹、蓝靛浸染、脱蜡显花。",
    "贴布绣。蓝底白花说明图案由白色布片拼缝而成。",
    "蜡染。判断依据是图案呈漩涡形。",
  ];
  return [];
});
const feedback = computed(() => {
  const { stage, answer: selected, diagnosis } = props.progress;
  if (stage === "diagnosis" && selected !== undefined) return studyFeedback[selected];
  if ((stage === "applique" || stage === "batik") && diagnosis !== undefined) return studyFeedback[diagnosis];
  if (stage !== "transfer" || selected === undefined) return "";
  return selected === 0
    ? "判断正确。绘蜡、浸染和脱蜡说明了纹样如何形成。"
    : "再看「蜡染漩涡纹」的讲解。能支持蜡染判断的是绘蜡、靛染和脱蜡的过程，颜色或纹样形状只能作为观察线索。";
});
const nextStage = computed<StudyStage | undefined>(() => {
  const { stage, answer: selected } = props.progress;
  if (stage === "diagnosis" && selected !== undefined) return selected === 2 ? "applique" : "batik";
  if (stage === "applique" || stage === "batik") return "transfer";
  return undefined;
});

function answer(index: number) {
  error.value = "";
  const updated = { ...props.progress, answer: index };
  saveStudyProgress(updated);
  emit("update", updated);
}

async function diagnose() {
  if (pending.value || !observation.value.trim()) return;
  pending.value = true;
  error.value = "";
  try {
    const result = await diagnoseStudyAnswer(observation.value.trim(), controller.signal);
    if (controller.signal.aborted) return;
    if (result === undefined) {
      error.value = "请分别说明裙身和裙摆是怎样做成的，也可以直接选择下方的判断。";
      return;
    }
    answer(result);
  } catch (cause) {
    if (!controller.signal.aborted) error.value = cause instanceof Error ? cause.message : "暂时无法分析观察";
  } finally {
    pending.value = false;
  }
}

async function next() {
  const stage = nextStage.value;
  if (!stage || pending.value) return;
  pending.value = true;
  error.value = "";
  try {
    const progress = await loadStudyStation(stage, controller.signal, props.progress.diagnosis ?? props.progress.answer);
    if (controller.signal.aborted) return;
    saveStudyProgress(progress);
    await router.push(studyLocation(progress));
  } catch (cause) {
    if (!controller.signal.aborted) error.value = cause instanceof Error ? cause.message : "无法加载下一站";
  } finally {
    pending.value = false;
  }
}

function exit() {
  controller.abort();
  clearStudyProgress();
  void router.push({ name: "Explore" });
}
</script>
