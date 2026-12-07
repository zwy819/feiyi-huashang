import { annotationAPI, garmentAPI } from "@/services/api";

const stations = {
  diagnosis: { garment: "彝族蜡染百褶裙", hotspot: "蜡染火焰纹" },
  applique: { garment: "彝族蜡染百褶裙", hotspot: "贴布绣饰" },
  batik: { garment: "苗族百褶裙", hotspot: "蜡染底纹" },
  transfer: { garment: "布依族蜡染裙", hotspot: "蜡染漩涡纹" },
};
export type StudyStage = keyof typeof stations;

export interface StudyProgress {
  stage: StudyStage;
  garmentId: number;
  annotationId: number;
  answer?: number;
  diagnosis?: number;
  transferJudgment?: { craft: string; clue: string };
}

const storageKey = "feiyi-study-tour";
export const studyChoices = [
  "裙身火焰纹是蜡染，裙摆彩色布片是贴布绣",
  "裙身火焰纹是贴布绣，裙摆彩色布片是贴布绣",
  "裙身火焰纹是蜡染，裙摆彩色布片也是蜡染",
];
export const studyFeedback = [
  "已分清两种工艺。下一站观察同为蜡染的不同纹样，练习凭制作线索识别工艺。",
  "火焰是图案形状。下一站观察绘蜡、浸染、脱蜡，找出能证明蜡染的线索。",
  "裙摆的彩色几何纹来自另加的布片。下一站观察布片边缘和贴缝。",
];

export function readStudyProgress(): StudyProgress | null {
  try {
    return JSON.parse(sessionStorage.getItem(storageKey) ?? "null");
  } catch {
    return null;
  }
}

export function saveStudyProgress(progress: StudyProgress) {
  sessionStorage.setItem(storageKey, JSON.stringify(progress));
}

export function clearStudyProgress() {
  sessionStorage.removeItem(storageKey);
}

export async function loadStudyStation(stage: StudyStage, signal: AbortSignal, diagnosis?: number): Promise<StudyProgress> {
  const station = stations[stage];
  const { data } = await garmentAPI.list({ search: station.garment }, signal);
  const garment = data.items.find(item => item.name === station.garment);
  if (!garment) throw new Error(`馆藏暂缺${station.garment}`);
  const { data: annotations } = await annotationAPI.listByGarment(garment.id, signal);
  const annotation = annotations.find(item => item.title === station.hotspot);
  if (!annotation) throw new Error(`馆藏暂缺${station.hotspot}讲解点`);
  return { stage, garmentId: garment.id, annotationId: annotation.id, diagnosis };
}

export function studyLocation(progress: StudyProgress) {
  return {
    name: "Detail",
    params: { id: progress.garmentId },
    query: { study: progress.stage, annotation: progress.annotationId },
  };
}

export async function diagnoseStudyAnswer(answer: string, signal: AbortSignal): Promise<number | undefined> {
  const response = await fetch("/api/ai/study-diagnosis", {
    method: "POST",
    headers: { "Content-Type": "application/json" },
    body: JSON.stringify({ answer }),
    signal,
  });
  const result = await response.json();
  if (!response.ok) throw new Error(result.message || "暂时无法分析观察");
  switch (result.data.diagnosis) {
    case "clear": return 0;
    case "batik": return 1;
    case "applique": return 2;
    default: return undefined;
  }
}
