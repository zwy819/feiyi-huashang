import { createHash } from "node:crypto";
import { mkdtemp, readFile, writeFile } from "node:fs/promises";
import { tmpdir } from "node:os";
import { basename, join } from "node:path";
import { fileURLToPath } from "node:url";
import { chromium } from "playwright-core";

const [, , garmentId, angle = "12", elevation = "5"] = process.argv;
const azimuth = Number(angle);
const heightAngle = Number(elevation);
if (!/^\d+$/.test(garmentId ?? "") || !Number.isFinite(azimuth) || !Number.isFinite(heightAngle)) {
  throw new Error("用法：node scripts/render-museum-cover.mjs <馆藏 ID> [水平角度] [俯视角度]");
}

const project = fileURLToPath(new URL("../../", import.meta.url));
const manifest = JSON.parse(await readFile(join(project, "docs/vision-clear-manifest.json"), "utf8"));
const catalog = JSON.parse(await readFile(join(project, "server/seed/catalog.json"), "utf8"));
const sample = manifest.samples.find(entry => entry.garment_ids.includes(Number(garmentId)));
const cover = sample && catalog.find(entry => entry.image_url === `/covers/museum/${basename(sample.image)}`);
if (!cover?.model_file) {
  throw new Error(`馆藏 ${garmentId} 未关联封面和模型`);
}

const model = await readFile(join(project, "server/data/models", garmentId, cover.model_file));
const browser = await chromium.launch({
  channel: "msedge",
  args: ["--enable-unsafe-swiftshader"],
});

try {
  const page = await browser.newPage();
  await page.route("http://museum-cover.local/**", async route => {
    const { pathname } = new URL(route.request().url());
    if (pathname === "/") {
      await route.fulfill({
        contentType: "text/html",
        body: '<script type="importmap">{"imports":{"three":"/three/build/three.module.js"}}</script>',
      });
    } else if (pathname === "/model.glb") {
      await route.fulfill({ contentType: "model/gltf-binary", body: model });
    } else if (pathname.startsWith("/three/")) {
      await route.fulfill({
        contentType: "text/javascript",
        path: fileURLToPath(new URL(`../node_modules${pathname}`, import.meta.url)),
      });
    } else {
      await route.abort();
    }
  });
  await page.goto("http://museum-cover.local/");
  const dataUrl = await page.evaluate(async ({ azimuth, heightAngle }) => {
    const THREE = await import("/three/build/three.module.js");
    const { GLTFLoader } = await import("/three/examples/jsm/loaders/GLTFLoader.js");
    const { scene: modelScene } = await new GLTFLoader().loadAsync("/model.glb");
    const bounds = new THREE.Box3().setFromObject(modelScene);
    modelScene.position.sub(bounds.getCenter(new THREE.Vector3()));
    const radius = bounds.getBoundingSphere(new THREE.Sphere()).radius;

    const scene = new THREE.Scene();
    scene.add(modelScene);
    scene.add(new THREE.AmbientLight(0xffffff, 1.5));
    scene.add(new THREE.HemisphereLight(0xddeeff, 0x889966, 0.8));
    const keyLight = new THREE.DirectionalLight(0xffffff, 1.8);
    keyLight.position.set(5, 5, 5);
    scene.add(keyLight);
    const fillLight = new THREE.DirectionalLight(0xffffff, 0.6);
    fillLight.position.set(-3, 2, -3);
    scene.add(fillLight);

    const width = 1448;
    const height = 1086;
    const size = 1920;
    const extent = radius * 1.04;
    const camera = new THREE.OrthographicCamera(-extent, extent, extent, -extent, radius * 0.1, radius * 6);
    camera.position.setFromSphericalCoords(
      radius * 3,
      THREE.MathUtils.degToRad(90 - heightAngle),
      THREE.MathUtils.degToRad(azimuth),
    );
    camera.lookAt(0, 0, 0);

    const renderer = new THREE.WebGLRenderer({ alpha: true, antialias: true, preserveDrawingBuffer: true });
    renderer.setSize(size, size);
    renderer.toneMapping = THREE.ACESFilmicToneMapping;
    renderer.toneMappingExposure = 1.2;
    renderer.outputColorSpace = THREE.SRGBColorSpace;
    renderer.render(scene, camera);

    // 按服饰的可见像素统一留白，避免局部裁切。
    const rendered = document.createElement("canvas");
    rendered.width = size;
    rendered.height = size;
    const renderedContext = rendered.getContext("2d");
    renderedContext.drawImage(renderer.domElement, 0, 0);
    const { data } = renderedContext.getImageData(0, 0, size, size);
    let left = size;
    let top = size;
    let right = -1;
    let bottom = -1;
    for (let y = 0; y < size; y += 1) {
      for (let x = 0; x < size; x += 1) {
        if (data[(y * size + x) * 4 + 3] === 0) continue;
        left = Math.min(left, x);
        top = Math.min(top, y);
        right = Math.max(right, x);
        bottom = Math.max(bottom, y);
      }
    }
    if (right < left) throw new Error("画布中没有可见的模型");

    const image = document.createElement("canvas");
    image.width = width;
    image.height = height;
    const ctx = image.getContext("2d");
    ctx.fillStyle = "#F7F0E5";
    ctx.fillRect(0, 0, width, height);
    ctx.imageSmoothingQuality = "high";
    const sourceWidth = right - left + 1;
    const sourceHeight = bottom - top + 1;
    const scale = Math.min(width * 0.77 / sourceWidth, height * 0.86 / sourceHeight);
    const drawnWidth = sourceWidth * scale;
    const drawnHeight = sourceHeight * scale;
    ctx.drawImage(
      rendered, left, top, sourceWidth, sourceHeight,
      (width - drawnWidth) / 2, (height - drawnHeight) / 2, drawnWidth, drawnHeight,
    );
    return image.toDataURL("image/webp", 0.92);
  }, { azimuth, heightAngle });

  const output = join(await mkdtemp(join(tmpdir(), "museum-cover-")), basename(cover.image_url));
  if (!dataUrl.startsWith("data:image/webp;base64,")) throw new Error("浏览器未输出 WebP");
  await writeFile(output, Buffer.from(dataUrl.split(",")[1], "base64"));
  console.log(JSON.stringify({
    garmentId: Number(garmentId),
    name: cover.name,
    modelFile: cover.model_file,
    modelSha256: createHash("sha256").update(model).digest("hex"),
    cover: `client/public${cover.image_url}`,
    output,
    azimuth,
    elevation: heightAngle,
  }));
} finally {
  await browser.close();
}
