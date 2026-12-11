import assert from 'node:assert/strict'
import {readFile} from 'node:fs/promises'
import {test} from 'node:test'
import ts from 'typescript'
const source=await readFile(new URL('../src/api/preferences.ts',import.meta.url),'utf8')
const code=ts.transpileModule(source,{compilerOptions:{target:ts.ScriptTarget.ES2022,module:ts.ModuleKind.ESNext}}).outputText
const api=await import(`data:text/javascript;base64,${Buffer.from(code).toString('base64')}`)
test('denied browser storage uses safe defaults instead of crashing',t=>{
  const previous=Object.getOwnPropertyDescriptor(globalThis,'localStorage');Object.defineProperty(globalThis,'localStorage',{configurable:true,value:{getItem(){throw new Error('denied')},setItem(){throw new Error('denied')}}});t.after(()=>{if(previous)Object.defineProperty(globalThis,'localStorage',previous);else delete globalThis.localStorage})
  assert.equal(api.readPreference('tone'),null)
  assert.doesNotThrow(()=>api.writePreference('tone','вы'))
})
