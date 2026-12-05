export interface TourStop {
  order: number
  garment_id: number
  name: string
  ethnic: string
  craft: string
  province: string
  image_url?: string;
  annotation_id: number
  annotation_title: string
  duration_min: number
  reason: string
}

export interface TourPlan {
  title: string
  minutes: number
  total_minutes: number
  stops: TourStop[]
}

interface TourProgress {
  plan: TourPlan;
  index: number;
  revision?: string;
}

export interface TourContext {
  stops: Pick<TourStop, "garment_id" | "annotation_id">[];
  completed: number;
  remaining_minutes: number;
}

export interface TourPreview {
  mode: "start" | "adjust";
  plan?: TourPlan;
  message?: string;
}

export function readTourProgress(): TourProgress | null {
  try {
    const progress = JSON.parse(sessionStorage.getItem("feiyi-route") ?? "null") as TourProgress | null;
    if (progress?.plan.stops[progress.index]) return progress;
  } catch {
    return null;
  }
  return null;
}

export function tourProgressKey(progress: TourProgress): string {
  return `${progress.revision ?? JSON.stringify(progress.plan)}:${progress.index}`;
}

export function tourContext(progress: TourProgress): TourContext {
  const spent = progress.plan.stops.slice(0, progress.index).reduce((sum, stop) => sum + stop.duration_min, 0);
  return {
    stops: progress.plan.stops.map(({ garment_id, annotation_id }) => ({ garment_id, annotation_id })),
    completed: progress.index,
    remaining_minutes: Math.max(0, progress.plan.minutes - spent),
  };
}

export function visitTourStop(plan: TourPlan, index = 0) {
  const stop = plan.stops[index];
  const revision = `${Date.now()}-${Math.random().toString(36).slice(2)}`;
  sessionStorage.setItem("feiyi-route", JSON.stringify({ plan, index, revision }));
  return {
    path: `/detail/${stop.garment_id}`,
    query: { annotation: String(stop.annotation_id), route: "1", tour_revision: revision },
  };
}

export const tourAPI = {
  async plan(query: string, signal?: AbortSignal): Promise<TourPlan> {
    const response = await fetch('/api/tour/plan', {
      method: 'POST',
      headers: { 'Content-Type': 'application/json' },
      body: JSON.stringify({ query }),
      signal,
    })
    const payload = await response.json()
    if (!response.ok) throw new Error(payload?.message || '路线生成失败')
    return payload.data as TourPlan
  },
}
