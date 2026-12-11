import assert from 'node:assert/strict'
import {readFile} from 'node:fs/promises'
import {test} from 'node:test'
import ts from 'typescript'
const source=await readFile(new URL('../src/api/attachment-validation.ts',import.meta.url),'utf8')
const code=ts.transpileModule(source,{compilerOptions:{target:ts.ScriptTarget.ES2022,module:ts.ModuleKind.ESNext}}).outputText
const api=await import(`data:text/javascript;base64,${Buffer.from(code).toString('base64')}`)
test('attachment batch rejects overflowing and empty files before upload',()=>{
  assert.equal(api.validateAttachments(4,[{size:1}]),null)
  assert.ok(api.validateAttachments(4,[{size:1},{size:1}]))
  assert.ok(api.validateAttachments(0,[{size:1},{size:0}]))
  assert.ok(api.validateAttachments(0,[{size:10485761}]))
  assert.equal(api.validateAttachments(0,[{size:10485760}]),null)
})
