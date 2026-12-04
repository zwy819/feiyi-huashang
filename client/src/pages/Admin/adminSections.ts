export const adminSections = [
  { to: "/admin", label: "仪表盘" },
  { to: "/admin/submissions", label: "投稿审核" },
  { to: "/admin/comments", label: "评论审核" },
  { to: "/admin/annotations", label: "热点标注" },
  { to: "/admin/models", label: "模型管理" },
  { to: "/admin/garments", label: "服饰管理" },
];

export function isAdminSection(path: string, section: string): boolean {
  return path === section || (section !== "/admin" && path.startsWith(`${section}/`));
}
