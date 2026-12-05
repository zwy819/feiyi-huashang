import { stat, writeFile } from "node:fs/promises";
import { NodeIO } from "@gltf-transform/core";
import { ALL_EXTENSIONS, EXTMeshoptCompression } from "@gltf-transform/extensions";
import { MeshoptDecoder, MeshoptEncoder } from "meshoptimizer";

const [input, output] = process.argv.slice(2);
if (!input?.toLowerCase().endsWith(".glb") || !output?.toLowerCase().endsWith(".glb")) {
  throw new Error("用法：node pack-model.mjs <源文件.glb> <输出文件.glb>");
}

await Promise.all([MeshoptEncoder.ready, MeshoptDecoder.ready]);
const io = new NodeIO()
  .registerExtensions(ALL_EXTENSIONS)
  .registerDependencies({ "meshopt.encoder": MeshoptEncoder, "meshopt.decoder": MeshoptDecoder });
const document = await io.read(input);
// 对现有顶点数据做编码，保留原始精度和纹理。
document.createExtension(EXTMeshoptCompression)
  .setRequired(true)
  .setEncoderOptions({ method: EXTMeshoptCompression.EncoderMethod.QUANTIZE });

const packed = await io.writeBinary(document);
const { size } = await stat(input);
if (packed.byteLength >= size) throw new Error("压缩后文件未缩小。");
await writeFile(output, packed, { flag: "wx" });
console.log(`${size} → ${packed.byteLength} bytes (${((1 - packed.byteLength / size) * 100).toFixed(1)}% smaller)`);
