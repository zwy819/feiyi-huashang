import { ref, watch, type Ref } from "vue";
import { submissionAPI } from "@/services/api";
import type { Submission } from "@/types/submission";

export function useSubmissionImages(submissions: Ref<Submission[]>) {
  const imageUrls = ref<Record<number, string>>({});

  watch(submissions, (items, _, onCleanup) => {
    const controller = new AbortController();
    imageUrls.value = {};
    onCleanup(() => {
      controller.abort();
      Object.values(imageUrls.value).forEach(url => URL.revokeObjectURL(url));
    });

    items.forEach(async ({ id }) => {
      try {
        const blob = await submissionAPI.getImage(id, controller.signal);
        if (!controller.signal.aborted) imageUrls.value[id] = URL.createObjectURL(blob);
      } catch {
        if (!controller.signal.aborted) imageUrls.value[id] = "";
      }
    });
  });

  return imageUrls;
}
