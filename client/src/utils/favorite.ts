import type { FavoriteItem } from "@/types/favorite";

export function favoriteModelPath(favorite: FavoriteItem): string {
  return favorite.garment_model_id && favorite.garment_model_id > 0
    ? `/api/models/${favorite.garment_model_id}/file`
    : favorite.garment_model_url?.trim() || "";
}
