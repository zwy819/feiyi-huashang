import { Box3, LoaderUtils, Vector3, type BufferGeometry, type Group, type Material, type Mesh, type Texture } from "three";
import { GLTFLoader } from "three/examples/jsm/loaders/GLTFLoader.js";
import { MeshoptDecoder } from "three/examples/jsm/libs/meshopt_decoder.module.js";

const LOAD_TIMEOUT_MS = 180_000;

export function disposeModel(model: Group): void {
  const geometries = new Set<BufferGeometry>();
  const materials = new Set<Material>();
  const textures = new Set<Texture>();
  model.traverse(object => {
    const mesh = object as Mesh;
    if (mesh.geometry) geometries.add(mesh.geometry);
    if (Array.isArray(mesh.material)) {
      for (const material of mesh.material) materials.add(material);
    } else if (mesh.material) {
      materials.add(mesh.material);
    }
  });
  for (const material of materials) {
    for (const value of Object.values(material)) {
      if (value?.isTexture) textures.add(value as Texture);
    }
    material.dispose();
  }
  for (const geometry of geometries) geometry.dispose();
  const bitmaps = new Set<ImageBitmap>();
  for (const texture of textures) {
    if (typeof ImageBitmap !== "undefined" && texture.image instanceof ImageBitmap) bitmaps.add(texture.image);
    texture.dispose();
  }
  for (const bitmap of bitmaps) bitmap.close();
}

export function loadModel(
  url: string,
  onLoad: (scene: Group) => void,
  onProgress?: (progress: number | "parsing") => void,
  onError?: (message: string) => void,
): () => void {
  if (!url) return () => {};

  const request = new AbortController();
  const signal = request.signal;
  const timeout = setTimeout(() => {
    request.abort();
    onError?.(`模型加载超时（超过 ${LOAD_TIMEOUT_MS / 1000} 秒），请重试`);
  }, LOAD_TIMEOUT_MS);

  void (async () => {
    let scene: Group;
    try {
      const response = await fetch(url, { signal });
      if (!response.ok) throw new Error(`模型下载失败（HTTP ${response.status}）`);

      const total = Number(response.headers.get("content-length"));
      let data: ArrayBuffer;
      if (onProgress && response.body && total > 0) {
        let loaded = 0;
        const progress = new TransformStream<Uint8Array, Uint8Array>({
          transform(chunk, controller) {
            loaded += chunk.byteLength;
            if (!signal.aborted) onProgress(Math.min(100, Math.floor(loaded / total * 100)));
            controller.enqueue(chunk);
          },
        });
        data = await new Response(response.body.pipeThrough(progress)).arrayBuffer();
      } else {
        data = await response.arrayBuffer();
      }
      if (signal.aborted) return;

      onProgress?.("parsing");
      const base = LoaderUtils.extractUrlBase(url);
      ({ scene } = await new GLTFLoader().setMeshoptDecoder(MeshoptDecoder).parseAsync(data, base));
    } catch (error: unknown) {
      if (!signal.aborted) onError?.(error instanceof Error ? error.message : "模型加载失败");
      return;
    } finally {
      clearTimeout(timeout);
    }

    if (signal.aborted) {
      disposeModel(scene);
      return;
    }

    const center = new Box3().setFromObject(scene).getCenter(new Vector3());
    scene.position.sub(center);
    scene.traverse(object => {
      if ((object as Mesh).isMesh) {
        object.castShadow = true;
        object.receiveShadow = true;
      }
    });
    onLoad(scene);
  })();

  return () => {
    clearTimeout(timeout);
    request.abort();
  };
}
