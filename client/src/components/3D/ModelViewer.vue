<template>
  <div ref="containerRef" class="viewport-3d relative" :style="{ height: `${height}px` }">
    <!-- 无模型路径占位 -->
    <div
      v-if="!modelPath"
      class="absolute inset-0 flex items-center justify-center"
    >
      <div class="text-center">
        <AppIcon name="robe" class="mb-3 text-6xl text-mogao-ochre-500" />
        <p class="text-sm text-mogao-ochre-500">3D 服饰展示</p>
        <p class="text-xs text-mogao-ochre-400 mt-1">暂无 3D 模型</p>
      </div>
    </div>

    <!-- WebGL 上下文丢失 -->
    <div
      v-else-if="webglLost"
      class="absolute inset-0 z-10 flex items-center justify-center"
    >
      <div v-if="$slots.fallback" class="absolute inset-0"><slot name="fallback" /></div>
      <div class="relative rounded-xl bg-mogao-leadwhite-50/95 p-5 text-center">
        <AppIcon name="warning" class="mb-3 text-4xl text-mogao-gold-600" />
        <p class="text-sm text-mogao-ochre-600">3D 渲染引擎暂时中断</p>
        <p class="text-xs text-mogao-ochre-500 mt-1">正在尝试恢复…</p>
        <button
          @click="retryLoad"
          class="btn-mogao-secondary text-xs mt-4"
        >
          手动重试
        </button>
      </div>
    </div>

    <!-- 加载错误 -->
    <div
      v-else-if="loadError"
      class="absolute inset-0 z-10 flex items-center justify-center"
    >
      <div v-if="$slots.fallback" class="absolute inset-0"><slot name="fallback" /></div>
      <div class="relative rounded-xl bg-mogao-leadwhite-50/95 p-5 text-center">
        <AppIcon name="warning" class="mb-3 text-4xl text-mogao-cinnabar-400" />
        <p class="text-sm text-mogao-cinnabar-600">3D 模型加载失败</p>
        <p class="text-xs text-mogao-ochre-500 mt-1 max-w-xs mx-auto break-all">{{ loadError }}</p>
        <button
          @click="retryLoad"
          class="btn-mogao-secondary text-xs mt-4"
        >
          重新加载
        </button>
      </div>
    </div>

    <!-- 加载中指示器 -->
    <div
      v-if="loading && modelPath && !loadError && !webglLost"
      class="absolute inset-0 flex items-center justify-center pointer-events-none z-10"
    >
      <div v-if="$slots.fallback" class="absolute inset-0"><slot name="fallback" /></div>
      <div role="status" class="relative flex flex-col items-center gap-2 rounded-xl bg-mogao-leadwhite-50/95 p-3">
        <div class="w-8 h-8 border-2 border-mogao-cinnabar border-t-transparent rounded-full animate-spin" />
        <span class="text-xs text-mogao-ochre-600 whitespace-nowrap">加载模型中…</span>
      </div>
    </div>

    <!-- 热点标注层（投影驱动的 HTML 圆点，指针事件仅落在圆点上） -->
    <div
      v-if="!loading && hotspotsActive"
      class="absolute inset-0 z-10 pointer-events-none"
    >
      <button
        v-for="(spot, i) in visibleHotspots"
        :key="spot.annotation.id"
        class="hotspot-dot"
        :class="{
          'hotspot-dot--active': activeAnnotationId === spot.annotation.id,
          'hotspot-dot--dim': activeAnnotationId !== null && activeAnnotationId !== spot.annotation.id,
        }"
        :style="{ left: `${spot.x}px`, top: `${spot.y}px`, opacity: spot.visible ? undefined : 0.3 }"
        :title="spot.annotation.title"
        :aria-label="`讲解点：${spot.annotation.title}`"
        @click.stop="onHotspotClick(spot.annotation)"
      >{{ i + 1 }}</button>
    </div>

    <!-- 讲解点开关（放置模式下预览点常显，无需开关；导览模式下隐藏底部控件） -->
    <div
      v-if="!loading && !placementMode && !tourMode && annotations.length > 0 && modelPath && !loadError && !webglLost"
      class="absolute bottom-3 left-3 z-20"
    >
      <button
        @click="showAnnotations = !showAnnotations"
        class="flex items-center gap-1.5 px-3 py-2 rounded-full text-xs text-white transition-all duration-300 hover:scale-105"
        style="background: rgba(60, 50, 40, 0.45); backdrop-filter: blur(12px); border: 1px solid rgba(255,255,255,0.1);"
      >
        <span class="h-5 w-5 rounded-full flex items-center justify-center"
          :class="showAnnotations ? 'bg-mogao-cinnabar' : 'bg-white/25'">
          <AppIcon name="tag" />
        </span>
        {{ showAnnotations ? '隐藏讲解点' : '显示讲解点' }}
      </button>
    </div>

    <!-- 背景选择器（导览模式下隐藏，避免和导览控制条重叠） -->
    <div
      v-if="!loading && showBackgroundPicker && !tourMode && modelPath && !loadError && !webglLost"
      class="absolute bottom-3 left-1/2 -translate-x-1/2 z-20 flex items-center gap-2 px-3 py-2 rounded-full transition-all duration-300"
      style="background: rgba(60, 50, 40, 0.45); backdrop-filter: blur(12px); border: 1px solid rgba(255,255,255,0.1);"
    >
      <button
        v-for="bg in BACKGROUND_OPTIONS"
        :key="bg.value"
        @click="currentBg = bg.value"
        :title="bg.label"
        class="w-7 h-7 rounded-full border-2 transition-all duration-200 hover:scale-115 flex-shrink-0"
        :class="currentBg === bg.value
          ? 'border-white shadow-lg scale-110'
          : 'border-white/20 opacity-65 hover:opacity-90 hover:border-white/50'"
        :style="{ background: bg.preview }"
      />
    </div>
  </div>
</template>

<script setup lang="ts">
import AppIcon from "@/components/Common/AppIcon.vue";
import { ref, watch, computed, onMounted, onUnmounted, nextTick, type Ref } from 'vue'
import * as THREE from 'three'
import { OrbitControls } from 'three/examples/jsm/controls/OrbitControls.js'
import { disposeModel, loadModel } from "./ModelLoader";
import type { Annotation } from '@/types/annotation'

interface Props {
  modelPath?: string
  autoRotate?: boolean
  height?: number
  /** 背景主题: 'white' | 'forest' | 'seaside' | 'park' */
  background?: string
  /** 是否显示背景选择器 */
  showBackgroundPicker?: boolean
  /** 热点标注（纹样/工艺讲解点，坐标为展示场景世界坐标） */
  annotations?: Annotation[]
  /** 放置模式：单击模型表面时触发 surface-click（管理后台选点用） */
  placementMode?: boolean
  /** 导览模式：隐藏底部热点/背景控件，把注意力留给外部导览控制条 */
  tourMode?: boolean
}

const props = withDefaults(defineProps<Props>(), {
  modelPath: '',
  autoRotate: true,
  height: 480,
  background: 'white',
  showBackgroundPicker: true,
  annotations: () => [],
  placementMode: false,
  tourMode: false,
})

const emit = defineEmits<{
  (e: 'hotspot-click', annotation: Annotation): void
  (e: 'surface-click', position: { x: number; y: number; z: number }): void
  (e: 'model-ready'): void
  (e: "model-unavailable"): void;
}>()

interface HTMLElementWithCleanup extends HTMLCanvasElement {
  _webglCleanup?: () => void
}

// ============================================
// 背景主题配置
// ============================================
interface BgTheme {
  value: string
  label: string
  preview: string          // CSS 渐变预览色
  skyColor: string         // 半球光天空色
  groundColor: string      // 半球光地面色
  bgColor?: string         // 纯色背景
  gradientTop?: string     // 渐变纹理顶部色
  gradientBottom?: string  // 渐变纹理底部色
}

const BACKGROUND_OPTIONS: BgTheme[] = [
  {
    value: 'white', label: '素白', preview: 'linear-gradient(135deg, #F5F0E8 0%, #E8E0D5 100%)',
    skyColor: '#ddeeff', groundColor: '#889966',
    bgColor: '#F5F0E8',
  },
  {
    value: 'forest', label: '竹林', preview: 'linear-gradient(135deg, #2D5A3D 0%, #1A3020 100%)',
    skyColor: '#3a5c3f', groundColor: '#2a3a1a',
    gradientTop: '#2D5A3D', gradientBottom: '#1A3020',
  },
  {
    value: 'seaside', label: '海岸', preview: 'linear-gradient(135deg, #7BA3B8 0%, #3D6878 100%)',
    skyColor: '#9bc3d8', groundColor: '#5a7a90',
    gradientTop: '#7BA3B8', gradientBottom: '#3D6878',
  },
  {
    value: 'park', label: '园林', preview: 'linear-gradient(135deg, #C4A96A 0%, #5A7D3A 100%)',
    skyColor: '#d4b97a', groundColor: '#6a8a4a',
    gradientTop: '#C4A96A', gradientBottom: '#5A7D3A',
  },
]

const containerRef: Ref<HTMLElement | null> = ref(null)
const loading: Ref<boolean> = ref(true)
const loadError: Ref<string | null> = ref(null)
const webglLost: Ref<boolean> = ref(false)
const currentBg: Ref<string> = ref(props.background)

// ============================================
// 热点标注（投影 HTML 层 + 逐帧遮挡检测）
// ============================================
interface HotspotScreen {
  annotation: Annotation
  x: number
  y: number
  visible: boolean
}

const showAnnotations: Ref<boolean> = ref(true)
const activeAnnotationId: Ref<number | null> = ref(null)
const hotspotScreens: Ref<HotspotScreen[]> = ref([])

const visibleHotspots = computed<HotspotScreen[]>(() =>
  showAnnotations.value ? hotspotScreens.value : [],
)
const hotspotsActive = computed<boolean>(() =>
  props.annotations.length > 0 && !!props.modelPath && !loadError.value && !webglLost.value,
)

// 复用对象避免每帧分配
const _spotVec = new THREE.Vector3()
const _spotNdc = new THREE.Vector3()
const _spotDir = new THREE.Vector3()
const hotspotRaycaster = new THREE.Raycaster()

/** 逐帧把热点投影为屏幕坐标并做遮挡检测（被模型挡住时淡出并禁点） */
function updateHotspots(): void {
  if (!hotspotsActive.value || !showAnnotations.value) return
  if (!renderer || !camera || !currentModel) return

  const width = renderer.domElement.clientWidth
  const height = renderer.domElement.clientHeight
  const camPos = camera.position

  for (const spot of hotspotScreens.value) {
    _spotVec.set(
      spot.annotation.position_x,
      spot.annotation.position_y,
      spot.annotation.position_z,
    )
    const distance = _spotVec.distanceTo(camPos)

    // 投影到视口外或相机背后时隐藏
    _spotNdc.copy(_spotVec).project(camera)
    if (_spotNdc.z > 1 || _spotNdc.x < -1.1 || _spotNdc.x > 1.1 || _spotNdc.y < -1.1 || _spotNdc.y > 1.1) {
      spot.visible = false
      continue
    }

    // 从相机向热点做射线检测，路径上被模型挡住则视为遮挡
    _spotDir.copy(_spotVec).sub(camPos).normalize()
    hotspotRaycaster.set(camPos, _spotDir)
    hotspotRaycaster.far = Math.max(distance - 0.05, 0.01)
    const hits = hotspotRaycaster.intersectObject(currentModel, true)
    spot.visible = hits.length === 0

    spot.x = (_spotNdc.x * 0.5 + 0.5) * width
    spot.y = (-_spotNdc.y * 0.5 + 0.5) * height
  }
}

function onHotspotClick(annotation: Annotation): void {
  activeAnnotationId.value = annotation.id
  emit('hotspot-click', annotation)
}

// 标注列表变化时重建屏幕点位（保留已激活状态）
watch(
  () => props.annotations,
  (list) => {
    hotspotScreens.value = list.map((annotation) => ({
      annotation,
      x: 0,
      y: 0,
      visible: false,
    }))
    if (activeAnnotationId.value && !list.some((a) => a.id === activeAnnotationId.value)) {
      activeAnnotationId.value = null
    }
  },
  { immediate: true, deep: false },
)

let renderer: THREE.WebGLRenderer | null = null
let scene: THREE.Scene | null = null
let camera: THREE.PerspectiveCamera | null = null
let controls: OrbitControls | null = null
let animationId: number | null = null
let modelCleanup: (() => void) | null = null
let currentModel: THREE.Group | null = null
let groundMesh: THREE.Mesh | null = null
let hemiLight: THREE.HemisphereLight | null = null
let bgTexture: THREE.Texture | THREE.CanvasTexture | null = null
let resizeObserver: ResizeObserver | null = null
let intersectionObserver: IntersectionObserver | null = null;
let inViewport = true;
let pausedAt: number | null = null;
let lastHotspotUpdate = -Infinity;

// 模型空间信息 / 镜头导览状态
const modelCenter = new THREE.Vector3()
const modelSize = new THREE.Vector3()
const initialCameraPosition = new THREE.Vector3(0, 1.5, 4)
const initialTarget = new THREE.Vector3(0, 0, 0)

interface CameraFlight {
  startPosition: THREE.Vector3
  endPosition: THREE.Vector3
  startTarget: THREE.Vector3
  endTarget: THREE.Vector3
  startedAt: number
  duration: number
  autoRotateAfter: boolean
}

let cameraFlight: CameraFlight | null = null

function prefersReducedMotion(): boolean {
  return typeof window !== 'undefined'
    && window.matchMedia?.('(prefers-reduced-motion: reduce)').matches === true
}

function easeInOutCubic(t: number): number {
  return t < 0.5 ? 4 * t * t * t : 1 - Math.pow(-2 * t + 2, 3) / 2
}

function startCameraFlight(
  endPosition: THREE.Vector3,
  endTarget: THREE.Vector3,
  duration = 760,
  autoRotateAfter = false,
): void {
  if (!camera || !controls) return

  if (prefersReducedMotion() || duration <= 0) {
    cameraFlight = null
    controls.enabled = true
    camera.position.copy(endPosition)
    controls.target.copy(endTarget)
    controls.autoRotate = autoRotateAfter && !prefersReducedMotion()
    controls.update()
    syncRendering()
    return
  }

  controls.autoRotate = false
  controls.enabled = false
  cameraFlight = {
    startPosition: camera.position.clone(),
    endPosition: endPosition.clone(),
    startTarget: controls.target.clone(),
    endTarget: endTarget.clone(),
    startedAt: pausedAt ?? performance.now(),
    duration,
    autoRotateAfter,
  }
  syncRendering()
}

function updateCameraFlight(now: number): void {
  if (!cameraFlight || !camera || !controls) return

  const progress = Math.min((now - cameraFlight.startedAt) / cameraFlight.duration, 1)
  const eased = easeInOutCubic(progress)
  camera.position.lerpVectors(cameraFlight.startPosition, cameraFlight.endPosition, eased)
  controls.target.lerpVectors(cameraFlight.startTarget, cameraFlight.endTarget, eased)

  if (progress >= 1) {
    const autoRotateAfter = cameraFlight.autoRotateAfter
    cameraFlight = null
    controls.enabled = true
    controls.autoRotate = autoRotateAfter
    controls.update()
  }
}

function initScene(): void {
  if (!containerRef.value) return

  const container = containerRef.value
  const width = container.clientWidth
  const height = container.clientHeight

  // Renderer
  renderer = new THREE.WebGLRenderer({
    antialias: true,
    alpha: true,
    powerPreference: 'high-performance',
    failIfMajorPerformanceCaveat: false,
  })
  renderer.setPixelRatio(Math.min(window.devicePixelRatio, 2))
  renderer.setSize(width, height)
  renderer.shadowMap.enabled = true
  // 导览只移动镜头，模型和灯光未变化时可复用阴影贴图。
  renderer.shadowMap.autoUpdate = false;
  renderer.shadowMap.type = THREE.PCFSoftShadowMap
  // 色调映射 + 曝光（提亮暗部，保留高光细节）
  renderer.toneMapping = THREE.ACESFilmicToneMapping
  renderer.toneMappingExposure = 1.2
  renderer.outputColorSpace = THREE.SRGBColorSpace
  container.appendChild(renderer.domElement)

  // Scene
  scene = new THREE.Scene()

  // Camera
  camera = new THREE.PerspectiveCamera(45, width / height, 0.1, 50)
  camera.position.set(0, 1.5, 4)

  // ============================================
  // 灯光系统（方案一：增强光照 + 方案二：Tone Mapping）
  // ============================================

  // 环境光 — 整体基础亮度
  const ambientLight = new THREE.AmbientLight(0xffffff, 1.5)
  scene.add(ambientLight)

  // 半球光 — 模拟天空/地面漫反射，消除死黑暗面
  const hemi = new THREE.HemisphereLight(
    0xddeeff, // 天空色（冷白）
    0x889966, // 地面色（暖土色）
    0.8,      // 强度
  )
  hemiLight = hemi
  scene.add(hemi)

  // 主方向光（Key Light）— 右前方 45° 打光
  const keyLight = new THREE.DirectionalLight(0xffffff, 1.8)
  keyLight.position.set(5, 5, 5)
  keyLight.castShadow = true
  keyLight.shadow.mapSize.width = 1024
  keyLight.shadow.mapSize.height = 1024
  scene.add(keyLight)

  // 补光（Fill Light）— 左下方弱光，减轻阴影
  const fillLight = new THREE.DirectionalLight(0xffffff, 0.6)
  fillLight.position.set(-3, 2, -3)
  scene.add(fillLight)

  // Ground plane for contact shadows
  const groundGeometry = new THREE.PlaneGeometry(10, 10)
  const groundMaterial = new THREE.ShadowMaterial({ opacity: 0.4 })
  const ground = new THREE.Mesh(groundGeometry, groundMaterial)
  ground.rotation.x = -Math.PI / 2
  ground.position.y = -1.5
  ground.receiveShadow = true
  scene.add(ground)
  groundMesh = ground

  // Orbit Controls
  controls = new OrbitControls(camera, renderer.domElement)
  controls.enablePan = true
  controls.enableZoom = true
  controls.enableRotate = true
  controls.autoRotate = props.autoRotate && !prefersReducedMotion()
  controls.autoRotateSpeed = 1.5
  controls.minDistance = 1.2
  controls.maxDistance = 8
  controls.maxPolarAngle = Math.PI / 1.5
  controls.update()
  controls.addEventListener("change", syncRendering)

  // 应用初始背景
  applyBackground(currentBg.value)

  // WebGL context events
  const canvas = renderer.domElement as HTMLElementWithCleanup
  const onContextLost = (event: Event) => {
    event.preventDefault()
    console.warn('[ModelViewer] WebGL 上下文丢失')
    webglLost.value = true
    emit("model-unavailable");
  }
  const onContextRestored = () => {
    console.log('[ModelViewer] WebGL 上下文已恢复')
    webglLost.value = false
    retryLoad()
  }

  // 放置模式：区分拖拽旋转与单击选点（位移小于阈值视为单击）
  let pointerDownX = 0
  let pointerDownY = 0
  const onPointerDown = (e: PointerEvent): void => {
    pointerDownX = e.clientX
    pointerDownY = e.clientY
    // 用户上手即暂停自动巡展，避免热点等目标持续漂移
    if (controls && controls.autoRotate) {
      controls.autoRotate = false
      syncRendering();
    }
  }
  const onPointerUp = (e: PointerEvent): void => {
    if (!props.placementMode) return
    if (Math.hypot(e.clientX - pointerDownX, e.clientY - pointerDownY) > 6) return
    if (!renderer || !camera || !currentModel) return

    const rect = renderer.domElement.getBoundingClientRect()
    const ndc = new THREE.Vector2(
      ((e.clientX - rect.left) / rect.width) * 2 - 1,
      -((e.clientY - rect.top) / rect.height) * 2 + 1,
    )
    const ray = new THREE.Raycaster()
    ray.setFromCamera(ndc, camera)
    const hits = ray.intersectObject(currentModel, true)
    if (hits.length > 0) {
      const p = hits[0].point
      emit('surface-click', { x: p.x, y: p.y, z: p.z })
    }
  }

  canvas.addEventListener('webglcontextlost', onContextLost)
  canvas.addEventListener('webglcontextrestored', onContextRestored)
  canvas.addEventListener('pointerdown', onPointerDown)
  canvas.addEventListener('pointerup', onPointerUp)
  canvas._webglCleanup = (): void => {
    canvas.removeEventListener('webglcontextlost', onContextLost)
    canvas.removeEventListener('webglcontextrestored', onContextRestored)
    canvas.removeEventListener('pointerdown', onPointerDown)
    canvas.removeEventListener('pointerup', onPointerUp)
  }

  // Resize handler
  resizeObserver = new ResizeObserver(() => {
    if (renderer && container) {
      const w = container.clientWidth
      const h = container.clientHeight
      renderer.setSize(w, h)
      if (camera) {
        camera.aspect = w / h
        camera.updateProjectionMatrix()
      }
      syncRendering()
    }
  })
  resizeObserver.observe(container)

  intersectionObserver = new IntersectionObserver(([entry]) => {
    inViewport = entry.isIntersecting;
    syncRendering();
  });
  intersectionObserver.observe(container);
  document.addEventListener("visibilitychange", syncRendering);
  syncRendering();
}

function animate(now: number): void {
  updateCameraFlight(now);
  const autoRotating = controls?.autoRotate === true;
  if (autoRotating) controls?.update();
  if (renderer && scene && camera) renderer.render(scene, camera);
  if (!autoRotating || now - lastHotspotUpdate >= 50) {
    updateHotspots();
    lastHotspotUpdate = now;
  }
  animationId = null;
  if (cameraFlight || controls?.autoRotate) syncRendering();
}

function syncRendering(): void {
  const now = performance.now();
  if (!inViewport || document.hidden || webglLost.value) {
    if (animationId !== null) cancelAnimationFrame(animationId);
    animationId = null;
    pausedAt ??= now;
    return;
  }
  if (!renderer || animationId !== null) return;
  if (pausedAt !== null && cameraFlight) cameraFlight.startedAt += now - pausedAt;
  pausedAt = null;
  animationId = requestAnimationFrame(animate);
}

function loadModelIntoScene(url: string): void {
  if (!url || !scene) return

  // 清除旧模型
  if (currentModel) {
    scene.remove(currentModel)
    disposeModel(currentModel);
    currentModel = null
  }

  // 取消之前的加载
  if (modelCleanup) {
    modelCleanup()
    modelCleanup = null
  }

  loading.value = true
  loadError.value = null

  modelCleanup = loadModel(
    url,
    // onLoad
    (modelScene: THREE.Group) => {
      if (!scene) return
      currentModel = modelScene
      scene.add(modelScene)

      // 模型已居中于原点，更新旋转中心、默认镜头和地面阴影位置
      const box = new THREE.Box3().setFromObject(modelScene)
      box.getCenter(modelCenter)
      box.getSize(modelSize)

      if (camera) {
        // 按模型尺寸自动取景，避免 3D 卡片里模型只占中间一小块
        const fov = THREE.MathUtils.degToRad(camera.fov)
        const aspect = camera.aspect || 1
        const fitHeight = modelSize.y / (2 * Math.tan(fov / 2))
        const fitWidth = modelSize.x / (2 * Math.tan(fov / 2) * aspect)
        const distance = Math.max(2.2, Math.max(fitHeight, fitWidth) * 1.25)
        camera.position.set(
          modelCenter.x,
          modelCenter.y + modelSize.y * 0.08,
          modelCenter.z + distance,
        )
        initialCameraPosition.copy(camera.position)
      }
      initialTarget.copy(modelCenter)

      if (controls) {
        controls.target.copy(modelCenter)
        controls.update()
      }

      // 地面阴影跟随模型底部
      if (groundMesh) {
        groundMesh.position.y = modelCenter.y - modelSize.y / 2 - 0.05
      }

      if (renderer) renderer.shadowMap.needsUpdate = true;
      lastHotspotUpdate = -Infinity;
      loading.value = false
      syncRendering()
      emit('model-ready')
    },
    // onProgress (not used for now)
    undefined,
    // onError
    (msg: string) => {
      loading.value = false
      loadError.value = msg
      emit("model-unavailable");
    },
  )
}

function retryLoad(): void {
  webglLost.value = false
  loadError.value = null
  loading.value = true
  try {
    if (!renderer) initScene();
    loadModelIntoScene(props.modelPath);
  } catch {
    disposeScene();
    loadError.value = "当前设备无法启用 WebGL，可继续查看封面和热点讲解。";
    loading.value = false;
    emit("model-unavailable");
  }
}

watch(webglLost, syncRendering);
watch([showAnnotations, () => props.annotations], syncRendering);

// ============================================
// 背景纹理生成（Canvas2D 程序化渐变）
// ============================================

/**
 * 生成 256×256 纵向渐变纹理
 * 纹理会被映射为 scene.background，AlwaysStencil 使其自动适配视口
 */
function generateBackgroundTexture(topColor: string, bottomColor: string): THREE.CanvasTexture {
  const size = 256
  const canvas = document.createElement('canvas')
  canvas.width = size
  canvas.height = size
  const ctx = canvas.getContext('2d')!

  const gradient = ctx.createLinearGradient(0, 0, 0, size)
  gradient.addColorStop(0, topColor)
  gradient.addColorStop(1, bottomColor)
  ctx.fillStyle = gradient
  ctx.fillRect(0, 0, size, size)

  const tex = new THREE.CanvasTexture(canvas)
  tex.mapping = THREE.EquirectangularReflectionMapping
  tex.colorSpace = THREE.SRGBColorSpace
  tex.minFilter = THREE.LinearMipmapLinearFilter
  tex.magFilter = THREE.LinearFilter
  tex.generateMipmaps = true
  return tex
}

/**
 * 应用背景主题：纯色直接设 Color，渐变用 Canvas2D 纹理
 * 同时调整半球光颜色与背景协调
 */
function applyBackground(theme: string): void {
  if (!scene) return

  const cfg = BACKGROUND_OPTIONS.find(b => b.value === theme)
  if (!cfg) return

  // 清理旧纹理
  if (bgTexture) {
    bgTexture.dispose()
    bgTexture = null
  }

  // 设置场景背景
  if (cfg.bgColor) {
    // 纯色
    scene.background = new THREE.Color(cfg.bgColor)
  } else if (cfg.gradientTop && cfg.gradientBottom) {
    // 渐变纹理
    bgTexture = generateBackgroundTexture(cfg.gradientTop, cfg.gradientBottom)
    scene.background = bgTexture
  }

  // 同步半球光颜色
  if (hemiLight) {
    hemiLight.color.set(cfg.skyColor)
    hemiLight.groundColor.set(cfg.groundColor)
  }
}

// 监听背景切换
watch(currentBg, (newBg: string) => {
  applyBackground(newBg)
  syncRendering()
})

// 放置模式下光标用十字，提示可点选
watch(
  () => props.placementMode,
  (on) => {
    if (renderer) {
      renderer.domElement.style.cursor = on ? 'crosshair' : ''
    }
  },
)

function disposeScene(): void {
  // 取消模型加载
  if (modelCleanup) {
    modelCleanup()
    modelCleanup = null
  }

  // 停止动画循环
  if (animationId) {
    cancelAnimationFrame(animationId)
    animationId = null
  }

  // 清理模型
  if (currentModel && scene) {
    scene.remove(currentModel)
    disposeModel(currentModel);
    currentModel = null
  }

  // 清理控制器
  if (controls) {
    controls.removeEventListener("change", syncRendering)
    controls.dispose()
    controls = null
  }

  // 清理渲染器
  if (renderer) {
    const canvas = renderer.domElement as HTMLElementWithCleanup
    if (canvas._webglCleanup) {
      canvas._webglCleanup()
      delete canvas._webglCleanup
    }
    renderer.dispose()
    if (canvas.parentNode) {
      canvas.parentNode.removeChild(canvas)
    }
    renderer = null
  }

  // 清理背景纹理
  if (bgTexture) {
    bgTexture.dispose()
    bgTexture = null
  }

  if (resizeObserver) {
    resizeObserver.disconnect()
    resizeObserver = null
  }
  intersectionObserver?.disconnect();
  intersectionObserver = null;
  document.removeEventListener("visibilitychange", syncRendering);

  scene = null
  camera = null
}

// 监听 modelPath 变化
watch(
  () => props.modelPath,
  (newPath: string) => {
    if (newPath && scene) {
      loadModelIntoScene(newPath)
    }
  },
)

onMounted(async () => {
  await nextTick()
  if (props.modelPath && containerRef.value) {
    retryLoad();
  } else if (!props.modelPath) {
    loading.value = false
  }
})

onUnmounted(() => {
  disposeScene()
})

/** 截取当前 3D 视角为 PNG dataURL（先同步渲染一帧，无需 preserveDrawingBuffer） */
function capture(): string | null {
  if (!renderer || !scene || !camera) return null
  renderer.render(scene, camera)
  try {
    return renderer.domElement.toDataURL('image/png')
  } catch {
    return null
  }
}

/** 聚焦指定热点（AI 导览/3D 导览调用），并把镜头平滑飞到热点附近 */
function focusAnnotation(id: number, animateCamera = true): boolean {
  const annotation = props.annotations.find((item) => item.id === id)
  if (!annotation) return false
  showAnnotations.value = true
  activeAnnotationId.value = id
  emit('hotspot-click', annotation)

  if (animateCamera && camera && controls) {
    const target = new THREE.Vector3(annotation.position_x, annotation.position_y, annotation.position_z)
    // 稍微把视觉中心拉回模型中心，避免只盯着裙摆导致衣服上半部分被裁掉
    const focusTarget = target.clone().lerp(modelCenter, 0.45)
    const direction = target.clone().sub(modelCenter)
    if (direction.lengthSq() < 0.0001) {
      direction.copy(camera.position).sub(controls.target)
    }
    direction.y = THREE.MathUtils.clamp(direction.y, 0.12, 0.65)
    if (direction.lengthSq() < 0.0001) direction.set(0, 0.2, 1)
    direction.normalize()

    const maxDimension = Math.max(modelSize.x, modelSize.y, modelSize.z, 1)
    const distance = THREE.MathUtils.clamp(maxDimension * 1.5, 1.9, 4.8)
    const endPosition = focusTarget.clone().add(direction.multiplyScalar(distance))
    endPosition.y = Math.max(endPosition.y, focusTarget.y + 0.25)
    startCameraFlight(endPosition, focusTarget, 780, false)
  }

  return true
}

/** 退出导览：镜头回到进入详情页时的初始视角 */
function resetView(enableAutoRotate = true): boolean {
  if (!camera || !controls) return false
  startCameraFlight(initialCameraPosition, initialTarget, 760, enableAutoRotate)
  return true
}

function setAutoRotate(enabled: boolean): void {
  if (controls) {
    controls.autoRotate = enabled && !prefersReducedMotion()
    syncRendering()
  }
}

function isReady(): boolean {
  return !!currentModel && !!camera && !!controls
}

/** 供“边看边问”把当前镜头位姿作为空间上下文提交给 AI。 */
function getCameraState(): {
  position: [number, number, number]
  target: [number, number, number]
  fov: number
} | null {
  if (!camera || !controls) return null
  return {
    position: [camera.position.x, camera.position.y, camera.position.z],
    target: [controls.target.x, controls.target.y, controls.target.z],
    fov: camera.fov,
  }
}

defineExpose({ capture, focusAnnotation, resetView, setAutoRotate, isReady, getCameraState })
</script>

<style scoped>
.hotspot-dot {
  position: absolute;
  transform: translate(-50%, -50%);
  width: 26px;
  height: 26px;
  border-radius: 50%;
  background: rgba(196, 58, 49, 0.92);
  border: 2px solid rgba(255, 255, 255, 0.9);
  color: #fff;
  font-size: 12px;
  font-weight: 600;
  line-height: 1;
  display: flex;
  align-items: center;
  justify-content: center;
  pointer-events: auto;
  cursor: pointer;
  box-shadow: 0 0 0 4px rgba(196, 58, 49, 0.22);
  transition: transform 0.2s ease, box-shadow 0.2s ease, opacity 0.25s ease;
}
.hotspot-dot:hover {
  transform: translate(-50%, -50%) scale(1.18);
  box-shadow: 0 0 0 6px rgba(196, 58, 49, 0.3);
}
.hotspot-dot--active {
  background: #8a6a2f;
  transform: translate(-50%, -50%) scale(1.18);
  box-shadow: 0 0 0 6px rgba(138, 106, 47, 0.32), 0 0 0 12px rgba(138, 106, 47, 0.12);
  animation: hotspot-pulse 2.2s ease-in-out infinite;
}
.hotspot-dot--dim {
  opacity: 0.25;
  transform: translate(-50%, -50%) scale(0.86);
}
@keyframes hotspot-pulse {
  0%, 100% { box-shadow: 0 0 0 6px rgba(138, 106, 47, 0.32), 0 0 0 12px rgba(138, 106, 47, 0.08); }
  50% { box-shadow: 0 0 0 8px rgba(138, 106, 47, 0.38), 0 0 0 18px rgba(138, 106, 47, 0.14); }
}
@media (prefers-reduced-motion: reduce) {
  .hotspot-dot--active { animation: none; }
}
</style>
