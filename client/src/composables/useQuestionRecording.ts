import { onUnmounted, ref, watch, type Ref } from "vue";
import { aiAPI } from "@/services/ai";

const maxSeconds = 30;
const wavRate = 16000;

export function useQuestionRecording(draft: Ref<string>, panelOpen: Ref<boolean>) {
  const audioSupported = !!navigator.mediaDevices?.getUserMedia && typeof AudioContext !== "undefined";
  const audioState = ref<"idle" | "permission" | "recording" | "transcribing">("idle");
  const audioError = ref("");
  let request: AbortController | null = null;
  let stream: MediaStream | null = null;
  let context: AudioContext | null = null;
  let samples: Float32Array[] = [];
  let sampleCount = 0;
  let timeout: number;
  let generation = 0;

  function releaseMicrophone(): void {
    window.clearTimeout(timeout);
    stream?.getTracks().forEach(track => track.stop());
    stream = null;
    if (context) void context.close().catch(() => {});
    context = null;
  }

  function cancel(): void {
    generation++;
    releaseMicrophone();
    request?.abort();
    request = null;
    samples = [];
    sampleCount = 0;
    audioState.value = "idle";
    audioError.value = "";
  }

  async function start(): Promise<void> {
    if (!audioSupported || audioState.value !== "idle") return;
    audioError.value = "";
    audioState.value = "permission";
    const recording = ++generation;
    try {
      const microphone = await navigator.mediaDevices.getUserMedia({ audio: { channelCount: 1 } });
      if (generation !== recording) {
        microphone.getTracks().forEach(track => track.stop());
        return;
      }
      stream = microphone;
      for (const track of microphone.getTracks()) {
        track.addEventListener("ended", () => {
          if (stream !== microphone) return;
          cancel();
          audioError.value = "麦克风已断开或权限已撤销，请重新录音或直接输入文字。";
        }, { once: true });
      }
      context = new AudioContext({ sampleRate: wavRate });
      const rate = context.sampleRate;
      const source = context.createMediaStreamSource(stream);
      const processor = context.createScriptProcessor(2048, 1, 1);
      processor.onaudioprocess = event => {
        if (generation !== recording || audioState.value !== "recording") return;
        const data = event.inputBuffer.getChannelData(0);
        const length = Math.min(data.length, maxSeconds * rate - sampleCount);
        if (length > 0) {
          samples.push(data.slice(0, length));
          sampleCount += length;
        }
        if (sampleCount >= maxSeconds * rate) void stop();
      };
      source.connect(processor);
      processor.connect(context.destination);
      await context.resume();
      if (generation !== recording) return;
      audioState.value = "recording";
      timeout = window.setTimeout(() => void stop(), 31_000);
    } catch {
      if (generation !== recording) return;
      cancel();
      audioError.value = "无法使用麦克风，请检查权限或直接输入文字。";
    }
  }

  async function stop(): Promise<void> {
    if (!context || audioState.value !== "recording") return;
    const inputRate = context.sampleRate;
    const buffers = samples;
    const length = sampleCount;
    samples = [];
    sampleCount = 0;
    releaseMicrophone();
    if (length < inputRate * 0.3) {
      audioState.value = "idle";
      audioError.value = "录音太短，请再说一次。";
      return;
    }
    const transcription = new AbortController();
    request = transcription;
    audioState.value = "transcribing";
    try {
      const text = await aiAPI.transcribe(makeWav(buffers, length, inputRate), transcription.signal);
      if (request !== transcription) return;
      draft.value = [draft.value.trim(), text].filter(Boolean).join(" ").slice(0, 500);
    } catch (error) {
      if (request !== transcription) return;
      audioError.value = error instanceof Error ? error.message : "语音转写失败，请直接输入文字。";
    } finally {
      if (request === transcription) {
        request = null;
        audioState.value = "idle";
      }
    }
  }

  watch(panelOpen, open => { if (!open) cancel(); });
  onUnmounted(cancel);
  return { audioSupported, audioState, audioError, start, stop, cancel };
}

function makeWav(buffers: Float32Array[], length: number, inputRate: number): Blob {
  const input = new Float32Array(length);
  let offset = 0;
  for (const buffer of buffers) {
    input.set(buffer, offset);
    offset += buffer.length;
  }
  const ratio = inputRate / wavRate;
  const count = Math.min(Math.floor(length / ratio), maxSeconds * wavRate);
  const wav = new ArrayBuffer(44 + count * 2);
  const header = new DataView(wav);
  header.setUint32(0, 0x52494646);
  header.setUint32(4, wav.byteLength - 8, true);
  header.setUint32(8, 0x57415645);
  header.setUint32(12, 0x666d7420);
  header.setUint32(16, 16, true);
  header.setUint16(20, 1, true);
  header.setUint16(22, 1, true);
  header.setUint32(24, wavRate, true);
  header.setUint32(28, wavRate * 2, true);
  header.setUint16(32, 2, true);
  header.setUint16(34, 16, true);
  header.setUint32(36, 0x64617461);
  header.setUint32(40, count * 2, true);
  for (let i = 0; i < count; i++) {
    const start = Math.floor(i * ratio);
    const end = Math.min(length, Math.max(start + 1, Math.floor((i + 1) * ratio)));
    let sum = 0;
    for (let j = start; j < end; j++) sum += input[j];
    const sample = Math.max(-1, Math.min(1, sum / (end - start)));
    header.setInt16(44 + i * 2, Math.round(sample * (sample < 0 ? 32768 : 32767)), true);
  }
  return new Blob([wav], { type: "audio/wav" });
}
