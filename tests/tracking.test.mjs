import assert from 'node:assert/strict'
import {readFile} from 'node:fs/promises'
import {test} from 'node:test'
import ts from 'typescript'
const source=await readFile(new URL('../src/api/tracking.ts',import.meta.url),'utf8')
const code=ts.transpileModule(source,{compilerOptions:{target:ts.ScriptTarget.ES2022,module:ts.ModuleKind.ESNext}}).outputText
const api=await import(`data:text/javascript;base64,${Buffer.from(code).toString('base64')}`)
test('tracking validation accepts normalized secrets and rejects incomplete or URL-shaped input',()=>{
  const valid='OTK-'+'A'.repeat(64)
  assert.equal(api.normalizeTracking(' '+valid.toLowerCase()+' '),valid)
  for(const bad of ['',valid.slice(1),valid+'A',valid.replace('A','G'),'https://example.test/'+valid]) assert.equal(api.normalizeTracking(bad),null)
})
test('tracking handoff is consumed once and never accepts malformed values',()=>{
  const valid='OTK-'+'B'.repeat(64)
  api.handoffTracking(valid); assert.equal(api.takeTracking(),valid); assert.equal(api.takeTracking(),'')
  api.handoffTracking('bad'); assert.equal(api.takeTracking(),'')
})

test('switching appeals replaces the pending secret instead of retaining the previous one',()=>{
  const first='OTK-'+'A'.repeat(64)
  const second='OTK-'+'B'.repeat(64)
  api.handoffTracking(first)
  api.handoffTracking(second)
  assert.equal(api.takeTracking(),second)
  assert.equal(api.takeTracking(),'')
})

test('invalid handoff clears an earlier pending secret',()=>{
  api.handoffTracking('OTK-'+'C'.repeat(64))
  api.handoffTracking('invalid')
  assert.equal(api.takeTracking(),'')
})
