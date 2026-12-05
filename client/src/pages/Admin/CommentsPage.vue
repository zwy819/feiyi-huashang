<template>
  <div>
    <div class="flex items-center justify-between mb-6">
      <h1 class="text-2xl font-bold text-mogao-lapis-900">评论审核</h1>
    </div>
    <section class="mb-4 rounded-xl border border-mogao-ochre-200 bg-white px-4 py-3">
      <div class="flex items-center justify-between gap-4">
        <div>
          <label id="auto-moderation-label" for="auto-moderation" class="font-medium text-mogao-lapis-900">百炼自动审核</label>
          <p id="auto-moderation-description" class="mt-1 text-sm text-mogao-lapis-700">
            {{ moderationSettings && !moderationSettings.configured
              ? "请先配置 AI 对话的百炼业务空间地址和 API Key，或单独配置评论审核。"
              : "审核新发布和编辑的评论。合规概率达到 95% 的评论自动公开，其余交由人工审核。" }}
          </p>
        </div>
        <button
          id="auto-moderation"
          type="button"
          role="switch"
          aria-labelledby="auto-moderation-label"
          aria-describedby="auto-moderation-description"
          :aria-checked="moderationSettings?.enabled ?? false"
          :disabled="!moderationSettings || savingModeration || (!moderationSettings.configured && !moderationSettings.enabled)"
          class="flex min-h-10 shrink-0 items-center gap-2 rounded-md px-2 text-sm font-medium text-mogao-lapis-900 focus-visible:outline focus-visible:outline-mogao-gold-500 disabled:opacity-50"
          @click="toggleAutoModeration"
        >
          <span>{{ savingModeration ? "保存中…" : moderationSettings ? (moderationSettings.enabled ? "已开启" : "已关闭") : "未获取" }}</span>
          <span
            aria-hidden="true"
            class="flex h-6 w-11 items-center rounded-full p-0.5"
            :class="moderationSettings?.enabled ? 'justify-end bg-mogao-lapis-700' : 'bg-gray-500'"
          >
            <span class="h-5 w-5 rounded-full bg-white" />
          </span>
        </button>
      </div>
      <p v-if="moderationError" role="alert" class="mt-2 text-sm text-mogao-cinnabar-700">{{ moderationError }}</p>
    </section>
    <p v-if="actionError" role="alert" class="mb-3 rounded-lg border border-mogao-cinnabar-200 bg-mogao-cinnabar-50 px-4 py-3 text-sm text-mogao-cinnabar-700">{{ actionError }}</p>

    <TabsRoot :model-value="activeStatus" activation-mode="manual" @update:model-value="selectStatus">
      <TabsList aria-label="评论状态" class="mb-4 grid w-full grid-cols-4 gap-1 rounded-lg bg-mogao-ochre-100 p-1 sm:inline-grid sm:w-auto">
        <TabsTrigger
          v-for="tab in tabs"
          :key="tab.key"
          :value="tab.key"
          class="min-h-10 rounded-md px-2 text-sm font-medium text-mogao-lapis-700 transition-colors hover:bg-white/60 focus-visible:outline focus-visible:outline-mogao-gold-500 data-[state=active]:bg-white data-[state=active]:text-mogao-lapis-900 data-[state=active]:shadow-sm sm:px-4"
        >
          {{ tab.label }}
        </TabsTrigger>
      </TabsList>

    <TabsContent :value="activeStatus" class="rounded-xl border border-mogao-ochre-200 bg-white shadow-sm" :aria-busy="loading">
      <div class="flex min-h-10 items-center border-b border-mogao-ochre-100 px-4 text-sm text-mogao-lapis-700" role="status">
        {{ loading ? "正在获取评论…" : `共 ${total} 条评论` }}
      </div>
      <p v-if="error" role="alert" class="px-4 py-3 text-sm text-mogao-cinnabar-700">{{ error }}</p>
      <div v-if="loading && !hasLoaded" aria-hidden="true" class="grid gap-4 px-4 py-6">
        <span v-for="row in 3" :key="row" class="h-5 w-full animate-pulse rounded-md bg-mogao-ochre-100 motion-reduce:animate-none" />
      </div>
      <div v-else-if="!loading && !error && comments.length === 0" class="p-8 text-center text-mogao-lapis-700/60">
        暂无评论记录
      </div>

      <AdminTableRegion v-if="comments.length" label="评论列表">
      <table class="w-full min-w-[53rem] text-sm" :inert="loading">
        <thead>
          <tr class="bg-mogao-ochre-50 text-left text-mogao-lapis-700">
            <th class="px-4 py-3 font-medium">ID</th>
            <th class="px-4 py-3 font-medium">评论内容</th>
            <th class="px-4 py-3 font-medium">服饰</th>
            <th class="px-4 py-3 font-medium">评论人</th>
            <th class="px-4 py-3 font-medium">状态</th>
            <th class="px-4 py-3 font-medium">点赞</th>
            <th class="px-4 py-3 font-medium">发表时间（北京时间）</th>
            <th class="px-4 py-3 font-medium">操作</th>
          </tr>
        </thead>
        <tbody>
          <tr
            v-for="comment in comments"
            :key="comment.id"
            class="border-t border-mogao-ochre-100 hover:bg-mogao-ochre-50/50 transition-colors"
          >
            <td class="px-4 py-3 text-mogao-lapis-700/60">{{ comment.id }}</td>
            <td class="px-4 py-3 max-w-[280px]">
              <p class="line-clamp-2 whitespace-pre-wrap break-words" :title="comment.content">
                {{ comment.content }}
              </p>
              <p v-if="comment.status === 'rejected' && comment.reject_reason" class="text-xs text-red-500 mt-1">
                驳回原因：{{ comment.reject_reason }}
              </p>
            </td>
            <td class="px-4 py-3">
              <router-link
                :to="`/detail/${comment.garment_id}`"
                class="text-mogao-lapis-700 hover:text-mogao-cinnabar-500 transition-colors"
                :title="comment.garment_name || `服饰 #${comment.garment_id}`"
              >
                <span class="underline underline-offset-2">{{ comment.garment_name || `#${comment.garment_id}` }}</span>
                <span class="ml-1" aria-hidden="true">↗</span>
              </router-link>
            </td>
            <td class="px-4 py-3 text-mogao-lapis-700/60">{{ comment.username || '-' }}</td>
            <td class="px-4 py-3">
              <span
                class="text-xs px-2 py-0.5 rounded-full font-medium"
                :class="statusColors[comment.status]"
              >
                {{ statusLabels[comment.status] }}
              </span>
            </td>
            <td class="px-4 py-3 text-mogao-lapis-700/60">{{ comment.like_count }}</td>
            <td class="px-4 py-3 text-mogao-lapis-700/60 text-xs whitespace-nowrap">
              <time :datetime="comment.created_at">{{ formatPublishedAt(comment.created_at) }}</time>
            </td>
            <td class="px-4 py-3">
              <div class="flex gap-2 flex-wrap">
                <!-- pending → approve / reject -->
                <template v-if="comment.status === 'pending'">
                  <button
                    type="button"
                    :disabled="busyId === comment.id"
                    @click="handleApprove(comment.id)"
                    class="text-xs px-2 py-1 bg-green-100 text-green-700 rounded hover:bg-green-200 transition-colors disabled:opacity-50"
                  >
                    {{ busyId === comment.id ? "处理中…" : "通过" }}
                  </button>
                  <button
                    type="button"
                    :disabled="busyId === comment.id"
                    @click="openRejectModal(comment)"
                    class="text-xs px-2 py-1 bg-red-100 text-red-700 rounded hover:bg-red-200 transition-colors"
                  >
                    驳回
                  </button>
                </template>

                <!-- rejected → re-review -->
                <template v-if="comment.status === 'rejected'">
                  <button
                    type="button"
                    :disabled="busyId === comment.id"
                    @click="handleApprove(comment.id)"
                    class="text-xs px-2 py-1 bg-amber-100 text-amber-700 rounded hover:bg-amber-200 transition-colors"
                  >
                    重新通过
                  </button>
                </template>

                <!-- delete -->
                <button
                  type="button"
                  :disabled="busyId === comment.id"
                  @click="openDeleteConfirm(comment)"
                  class="text-xs px-2 py-1 text-mogao-ochre-600 hover:text-red-600 hover:bg-red-50 rounded transition-colors"
                  title="删除此评论"
                >
                  删除
                </button>
              </div>
            </td>
          </tr>
        </tbody>
      </table>
      </AdminTableRegion>

      <!-- Pagination -->
      <div
        v-if="total > limit"
        class="flex items-center justify-end px-4 py-3 border-t border-mogao-ochre-100"
      >
        <div class="flex gap-2">
          <button
            @click="page--; loadComments()"
            :disabled="loading || page <= 1"
            class="px-3 py-1 text-sm rounded border border-mogao-ochre-200 hover:bg-mogao-ochre-100 disabled:opacity-50 disabled:cursor-not-allowed transition-colors"
          >
            上一页
          </button>
          <span class="px-3 py-1 text-sm text-mogao-lapis-700">
            {{ page }} / {{ Math.ceil(total / limit) }}
          </span>
          <button
            @click="page++; loadComments()"
            :disabled="loading || page >= Math.ceil(total / limit)"
            class="px-3 py-1 text-sm rounded border border-mogao-ochre-200 hover:bg-mogao-ochre-100 disabled:opacity-50 disabled:cursor-not-allowed transition-colors"
          >
            下一页
          </button>
        </div>
      </div>
    </TabsContent>
    </TabsRoot>

    <AppSheet
      :open="!!rejectTarget"
      title="驳回评论"
      content-class="absolute left-1/2 top-1/2 max-h-[calc(100dvh-2rem)] w-[calc(100%-2rem)] max-w-md -translate-x-1/2 -translate-y-1/2 overflow-y-auto rounded-xl bg-white p-5 shadow-2xl"
      @close="closeReject"
      @focus-close="restoreActionFocus"
    >
      <form v-if="rejectTarget" @submit.prevent="handleReject">
        <h2 class="text-lg font-semibold text-mogao-lapis-900 mb-4">驳回评论</h2>
        <p class="text-sm text-mogao-lapis-700/70 bg-mogao-ochre-50 rounded-lg p-3 mb-3">
          {{ rejectTarget.content }}
        </p>
        <textarea
          v-model="rejectReason"
          rows="3"
          aria-label="驳回原因"
          class="w-full px-3.5 py-2.5 text-sm border border-mogao-ochre-300 rounded-mogao
                 focus:outline-none focus:border-mogao-cinnabar focus:ring-1 focus:ring-mogao-cinnabar-300
                 placeholder:text-mogao-ochre-400 resize-none"
          placeholder="输入驳回原因（如：内容不当、与服饰无关等）"
        />
        <p v-if="actionError" role="alert" class="mt-2 text-sm text-mogao-cinnabar-700">{{ actionError }}</p>
        <div class="flex justify-end gap-3 mt-4">
          <button
            type="button"
            :disabled="busyId === rejectTarget.id"
            @click="closeReject"
            class="px-4 py-2 text-sm text-mogao-lapis-700 hover:bg-mogao-ochre-100 rounded-lg transition-colors"
          >
            取消
          </button>
          <button
            type="submit"
            :disabled="busyId === rejectTarget.id"
            class="px-5 py-2 text-sm bg-red-500 text-white rounded-lg hover:bg-red-600 transition-colors disabled:opacity-50"
          >
            {{ busyId === rejectTarget.id ? "正在驳回…" : "确认驳回" }}
          </button>
        </div>
      </form>
    </AppSheet>

    <AppSheet
      :open="!!deleteTarget"
      title="确认删除"
      content-class="absolute left-1/2 top-1/2 max-h-[calc(100dvh-2rem)] w-[calc(100%-2rem)] max-w-sm -translate-x-1/2 -translate-y-1/2 overflow-y-auto rounded-xl bg-white p-5 shadow-2xl"
      @close="closeDelete"
      @focus-close="restoreActionFocus"
    >
      <div v-if="deleteTarget">
        <h2 class="text-lg font-semibold text-mogao-lapis-900 mb-3">确认删除</h2>
        <p class="text-sm text-mogao-lapis-700/70 mb-2">
          将删除评论 <span class="font-medium text-mogao-lapis-900">#{{ deleteTarget.id }}</span>（{{ deleteTarget.username }}），点赞记录也将一并删除。
        </p>
        <p class="text-xs text-red-500 mb-4">此操作不可恢复，请确认。</p>
        <p v-if="actionError" role="alert" class="mt-2 text-sm text-mogao-cinnabar-700">{{ actionError }}</p>
        <div class="flex justify-end gap-3">
          <button
            type="button"
            :disabled="busyId === deleteTarget.id"
            @click="closeDelete"
            class="px-4 py-2 text-sm text-mogao-lapis-700 hover:bg-mogao-ochre-100 rounded-lg transition-colors"
          >
            取消
          </button>
          <button
            type="button"
            :disabled="busyId === deleteTarget.id"
            @click="handleDelete"
            class="px-5 py-2 text-sm bg-red-500 text-white rounded-lg hover:bg-red-600 transition-colors disabled:opacity-50"
          >
            {{ busyId === deleteTarget.id ? "正在删除…" : "确认删除" }}
          </button>
        </div>
      </div>
    </AppSheet>
  </div>
</template>

<script setup lang="ts">
import { onMounted, ref } from "vue";
import { TabsContent, TabsList, TabsRoot, TabsTrigger } from "reka-ui";
import AppSheet from "@/components/Common/AppSheet.vue";
import AdminTableRegion from "./AdminTableRegion.vue";
import { adminCommentAPI } from "@/services/api";
import {
  CommentStatusLabels,
  CommentStatusColors,
  type Comment,
  type CommentModerationSettings,
} from "@/types/comment";
import type { ApiResponse, PaginatedData } from '@/types/api'

const loading = ref(true);
const hasLoaded = ref(false);
const error = ref<string | null>(null);
const actionError = ref("");
const moderationSettings = ref<CommentModerationSettings>();
const savingModeration = ref(false);
const moderationError = ref("");
const comments = ref<Comment[]>([]);
const page = ref(1);
const limit = 20;
const total = ref(0);
const activeStatus = ref("pending");
const busyId = ref<number>();
const rejectTarget = ref<Comment | null>(null);
const rejectReason = ref("");
const deleteTarget = ref<Comment | null>(null);
let listRequest = 0;
let actionTrigger: HTMLElement | null = null;

const statusLabels = CommentStatusLabels
const statusColors = CommentStatusColors

const tabs = [
  { key: 'pending', label: '待审核' },
  { key: 'approved', label: '已通过' },
  { key: 'rejected', label: '已驳回' },
  { key: 'all', label: '全部' },
]

const publishedAtFormatter = new Intl.DateTimeFormat("en", {
  timeZone: "Asia/Shanghai",
  year: "numeric",
  month: "2-digit",
  day: "2-digit",
  hour: "2-digit",
  minute: "2-digit",
  second: "2-digit",
  hourCycle: "h23",
});

function formatPublishedAt(value: string): string {
  const { year, month, day, hour, minute, second } = Object.fromEntries(
    publishedAtFormatter.formatToParts(new Date(value)).map(({ type, value }) => [type, value]),
  );
  return `${year.padStart(4, "0")}-${month}-${day} ${hour}:${minute}:${second}`;
}

function selectStatus(status: string | number): void {
  if (typeof status !== "string" || status === activeStatus.value) return;
  activeStatus.value = status;
  page.value = 1;
  void loadComments();
}

async function loadModerationSettings(): Promise<void> {
  try {
    const response = await adminCommentAPI.moderationSettings();
    moderationSettings.value = response.data;
  } catch (err) {
    moderationError.value = err instanceof Error ? err.message : "获取评论审核设置失败";
  }
}

async function toggleAutoModeration(): Promise<void> {
  if (!moderationSettings.value || savingModeration.value) return;
  savingModeration.value = true;
  moderationError.value = "";
  try {
    const response = await adminCommentAPI.setAutoModeration(!moderationSettings.value.enabled);
    moderationSettings.value = response.data;
  } catch (err) {
    moderationError.value = err instanceof Error ? err.message : "保存评论审核设置失败";
  } finally {
    savingModeration.value = false;
  }
}

async function loadComments() {
  const request = ++listRequest;
  loading.value = true;
  error.value = null;
  try {
    const status = activeStatus.value === "all" ? undefined : activeStatus.value;
    const res = await adminCommentAPI.list({ page: page.value, limit, status });
    if (request !== listRequest) return;
    const data = (res as unknown as ApiResponse<PaginatedData<Comment>>).data;
    comments.value = data.items;
    total.value = data.total;
    hasLoaded.value = true;
  } catch (err) {
    if (request === listRequest) error.value = err instanceof Error ? err.message : "获取评论列表失败";
  } finally {
    if (request === listRequest) loading.value = false;
  }
}

async function reviewComment(id: number, request: () => Promise<unknown>, onSuccess?: () => void) {
  if (busyId.value !== undefined) return;
  busyId.value = id;
  actionError.value = "";
  try {
    await request();
    onSuccess?.();
    await loadComments();
  } catch (err) {
    actionError.value = err instanceof Error ? err.message : "操作失败";
  } finally {
    busyId.value = undefined;
  }
}

function handleApprove(id: number): void {
  void reviewComment(id, () => adminCommentAPI.approve(id));
}

function openRejectModal(comment: Comment): void {
  actionTrigger = document.activeElement instanceof HTMLElement ? document.activeElement : null;
  rejectTarget.value = comment;
  rejectReason.value = "";
  actionError.value = "";
}

function restoreActionFocus(event: Event): void {
  event.preventDefault();
  if (actionTrigger?.isConnected) actionTrigger.focus({ preventScroll: true });
  actionTrigger = null;
}

function closeReject(): void {
  if (busyId.value === rejectTarget.value?.id) return;
  rejectTarget.value = null;
  actionError.value = "";
}

function handleReject(): void {
  const id = rejectTarget.value?.id;
  if (id === undefined) return;
  const reason = rejectReason.value.trim() || "内容不符合展示要求";
  void reviewComment(id, () => adminCommentAPI.reject(id, reason), () => { rejectTarget.value = null; });
}

function openDeleteConfirm(comment: Comment): void {
  actionTrigger = document.activeElement instanceof HTMLElement ? document.activeElement : null;
  deleteTarget.value = comment;
  actionError.value = "";
}

function closeDelete(): void {
  if (busyId.value === deleteTarget.value?.id) return;
  deleteTarget.value = null;
  actionError.value = "";
}

function handleDelete(): void {
  const id = deleteTarget.value?.id;
  if (id === undefined) return;
  void reviewComment(id, () => adminCommentAPI.remove(id), () => { deleteTarget.value = null; });
}

onMounted(() => {
  void loadComments();
  void loadModerationSettings();
});
</script>
