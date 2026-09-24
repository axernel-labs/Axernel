import path from 'node:path'
import process from 'node:process'
import { fileURLToPath } from 'node:url'

const packageRoot = path.resolve(path.dirname(fileURLToPath(import.meta.url)), '..')
const target = process.env.AXERNEL_BUILD_TARGET ?? `bun-${process.platform}-${process.arch}`
const outfile = process.env.AXERNEL_BUILD_OUTFILE ?? path.join(packageRoot, 'dist/axernel-strands-runner')
const supportedTargets = new Set(['bun-darwin-arm64', 'bun-darwin-x64', 'bun-linux-arm64', 'bun-linux-x64'])

if (!supportedTargets.has(target)) {
  throw new Error(`Unsupported runner executable target: ${target}`)
}
if (!path.isAbsolute(outfile)) throw new Error('AXERNEL_BUILD_OUTFILE must be an absolute path')

// The SDK's root export references these optional integrations even though this
// runner configures none of them. Keep unexpected use an explicit failure.
const unusedOptionalPackage =
  /^(@aws-sdk\/client-s3|@anthropic-ai\/sdk|@google\/genai|@cedar-policy\/cedar-wasm\/nodejs|@cedar-policy\/mcp-schema-generator-wasm)$/u
const unavailableModule = `const unavailable = () => { throw new Error('Optional Strands integration is not packaged in the Axernel runner') }
export default unavailable
export const S3Client = unavailable
export const PutObjectCommand = unavailable
export const GetObjectCommand = unavailable
export const DeleteObjectCommand = unavailable
export const ListObjectsV2Command = unavailable
export const GoogleGenAI = unavailable
export const FunctionCallingConfigMode = unavailable
export const FunctionResponse = unavailable
export const FinishReason = unavailable
export const isAuthorized = unavailable
export const checkParsePolicySet = unavailable
export const validate = unavailable`

const result = await globalThis.Bun.build({
  entrypoints: [path.join(packageRoot, 'src/main.ts')],
  compile: { target, outfile },
  plugins: [
    {
      name: 'unused-strands-integrations',
      setup(build) {
        build.onResolve({ filter: unusedOptionalPackage }, ({ path }) => ({
          path,
          namespace: 'unused-strands-integration',
        }))
        build.onLoad({ filter: /.*/u, namespace: 'unused-strands-integration' }, () => ({
          contents: unavailableModule,
          loader: 'js',
        }))
      },
    },
  ],
})

for (const log of result.logs) process.stderr.write(`${log}\n`)
if (!result.success) throw new Error('Runner executable build failed')
process.stdout.write(`Built ${result.outputs[0]?.path ?? 'runner executable'} for ${target}\n`)
