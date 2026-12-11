import assert from 'node:assert/strict'
import { readFile } from 'node:fs/promises'
import { test } from 'node:test'
import ts from 'typescript'

const source=await readFile(new URL('../src/api/live-chat.ts',import.meta.url),'utf8')
const code=ts.transpileModule(source,{compilerOptions:{target:ts.ScriptTarget.ES2022,module:ts.ModuleKind.ESNext}}).outputText
const {subscribeChat}=await import(`data:text/javascript;base64,${Buffer.from(code).toString('base64')}`)

test('blocked WebSocket initialization preserves REST fallback and can be cancelled',t=>{
  const previousWindow=globalThis.window
  const previousSocket=globalThis.WebSocket
  globalThis.window={location:{protocol:'https:',host:'test.example'}}
  globalThis.WebSocket=class{constructor(){throw new DOMException('Blocked','SecurityError')}}
  t.after(()=>{globalThis.window=previousWindow;globalThis.WebSocket=previousSocket})
  let stop
  assert.doesNotThrow(()=>{stop=subscribeChat('/api/appeals/ws','synthetic',()=>{})})
  assert.doesNotThrow(()=>stop())
})

test('WebSocket authenticates in a frame without a secret in the URL',t=>{
  const previousWindow=globalThis.window
  const previousSocket=globalThis.WebSocket
  let connection
  globalThis.window={location:{protocol:'https:',host:'test.example'}}
  globalThis.WebSocket=class{
    constructor(url){this.url=url;connection=this}
    send(value){this.sent=value}
    close(){this.closed=true}
  }
  t.after(()=>{globalThis.window=previousWindow;globalThis.WebSocket=previousSocket})
  const pages=[]
  const stop=subscribeChat('/api/appeals/ws','secret-number',page=>pages.push(page))
  connection.onopen()
  assert.equal(connection.url,'wss://test.example/api/appeals/ws')
  assert.deepEqual(JSON.parse(connection.sent),{number:'secret-number',after:'0'})
  connection.onmessage({data:JSON.stringify({messages:[],nextCursor:'9007199254740993',hasMore:false})})
  assert.equal(pages[0].nextCursor,'9007199254740993')
  connection.onmessage({data:'invalid JSON'})
  assert.equal(pages.length,1)
  stop()
  assert.equal(connection.closed,true)
  connection.onmessage({data:JSON.stringify({messages:[],nextCursor:'1'})})
  assert.equal(pages.length,1)
})
