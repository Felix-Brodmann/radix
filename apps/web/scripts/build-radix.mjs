import { spawnSync } from 'node:child_process'
import { cpSync, mkdirSync, readFileSync, rmSync } from 'node:fs'
import { join } from 'node:path'
import { fileURLToPath } from 'node:url'

const repo = fileURLToPath(new URL('../../../', import.meta.url))
const web = join(repo, 'apps', 'web')
const api = join(repo, 'apps', 'api')
const embed = join(api, 'internal', 'webassets', 'dist')
const bin = join(repo, 'bin')
const toolchain = readFileSync(join(api, 'go.mod'), 'utf8').match(/^go (\d+\.\d+\.\d+)$/m)?.[1]

if (!toolchain || !process.env.npm_execpath) {
  throw new Error('Rufe den Release-Build mit npm run build:radix auf. go.mod muss die Go-Toolchain angeben.')
}

function run(command, args, cwd, env = process.env) {
  const result = spawnSync(command, args, { cwd, env, stdio: 'inherit' })
  if (result.error) throw result.error
  if (result.status !== 0) process.exit(result.status ?? 1)
}

run(process.execPath, [process.env.npm_execpath, 'ci'], web)
run(process.execPath, [process.env.npm_execpath, 'run', 'build'], web)

rmSync(embed, { recursive: true, force: true })
cpSync(join(web, 'dist'), embed, {
  recursive: true,
  filter: (source) => source !== join(web, 'dist', 'mockServiceWorker.js'),
})
mkdirSync(bin, { recursive: true })
const target = process.env.GOOS ?? (process.platform === 'win32' ? 'windows' : process.platform)
const artifact = join(bin, target === 'windows' ? 'radix.exe' : 'radix')
run('go', ['build', '-trimpath', '-tags=radix_release', '-o', artifact, './cmd/radix'],
  api, { ...process.env, GOTOOLCHAIN: 'go' + toolchain, CGO_ENABLED: '0' })
console.log(artifact)
