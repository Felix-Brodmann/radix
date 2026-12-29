import { readFile, writeFile } from 'node:fs/promises'
import openapiTS, { astToString } from 'openapi-typescript'
import ts from 'typescript'

const check = process.argv.includes('--check')
const contract = new URL('../../../openapi/openapi.yaml', import.meta.url)
const output = new URL('../src/api/contract/schema.d.ts', import.meta.url)

const ast = await openapiTS(contract, {
  transform(schema) {
    if (schema.type === 'string' && schema.format === 'binary') {
      return ts.factory.createTypeReferenceNode('Blob')
    }
  },
})
const generated = '/* Generated from openapi/openapi.yaml. Do not edit. */\n\n' + astToString(ast)

if (check) {
  if (await readFile(output, 'utf8') !== generated) {
    throw new Error('Der TypeScript-Vertrag ist veraltet. Führe npm run api:generate aus.')
  }
} else {
  await writeFile(output, generated)
}
