<template>
  <section class="space-y-3 rounded-xl border border-mogao-ochre-200 bg-white p-4 text-sm">
    <header class="flex flex-wrap items-center justify-between gap-2">
      <h2 class="font-serif text-lg font-semibold">研学路线 · 区分蜡染与贴布绣</h2>
      <button type="button" class="text-xs underline" @click="exit">退出研学</button>
    </header>
    <p class="font-medium">{{ stageLabel }}</p>
    <div v-if="progress.stage !== 'transfer' || progress.answer !== undefined" class="flex flex-wrap gap-2">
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
    <fieldset v-if="progress.stage === 'diagnosis' && progress.answer === undefined" class="space-y-2">
      <legend class="mb-2 font-medium">裙身的火焰纹和裙摆的彩色几何纹分别怎样做成？</legend>
      <button v-for="(choice, index) in studyChoices" :key="choice" type="button" class="btn-mogao-secondary block w-full text-left" :disabled="pending" @click="answer(index)">
        {{ choice }}
      </button>
    </fieldset>
    <form v-if="progress.stage === 'transfer' && progress.answer === undefined" class="grid gap-3" @submit.prevent="submitJudgment">
      <p class="rounded bg-mogao-ochre-50 p-3">观察记录：裙身呈蓝白漩涡纹。制作时，匠人用铜刀在布上画线，再把布放入蓝靛染缸。</p>
      <label class="grid gap-1">你判断用了哪种工艺？
        <select v-model="craft" required class="rounded border p-2"><option value="" disabled>选择工艺</option><option>贴布绣</option><option>蜡染</option><option>扎染</option></select>
      </label>
      <label class="grid gap-1">哪一条线索最能支持你的判断？
        <select v-model="clue" required class="rounded border p-2"><option value="" disabled>选择线索</option><option v-for="option in clues" :key="option">{{ option }}</option></select>
      </label>
      <button type="submit" class="btn-mogao-primary justify-self-start" :disabled="!craft || !clue">提交并查看出处</button>
    </form>
    <p v-if="progress.transferJudgment">你的判断：{{ progress.transferJudgment.craft }}。选择的线索：{{ progress.transferJudgment.clue }}。</p>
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
const craft = ref("");
const clue = ref("");
const clues = ["纹样呈漩涡形", "染色前用铜刀在布上绘纹", "底色和花纹一蓝一白"];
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
  transfer: props.progress.answer === undefined ? "观察裙身局部，结合制作记录，分别选择工艺和依据。" : "对照馆藏展签和热点原文，核对你的判断。",
})[props.progress.stage]);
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

function submitJudgment() {
  if (!craft.value || !clue.value || props.progress.answer !== undefined) return;
  const updated = {
    ...props.progress,
    answer: craft.value === "蜡染" && clue.value === clues[1] ? 0 : 1,
    transferJudgment: { craft: craft.value, clue: clue.value },
  };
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
