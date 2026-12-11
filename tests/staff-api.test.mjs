import assert from 'node:assert/strict'
import { readFile } from 'node:fs/promises'
import { test } from 'node:test'
import ts from 'typescript'

const source=await readFile(new URL('../src/api/staff.ts',import.meta.url),'utf8')
const code=ts.transpileModule(source,{compilerOptions:{target:ts.ScriptTarget.ES2022,module:ts.ModuleKind.ESNext}}).outputText
const {staffRequest,StaffError}=await import(`data:text/javascript;base64,${Buffer.from(code).toString('base64')}`)

test('staff requests use server cookies and explicit mutation header',async t=>{
  t.mock.method(globalThis,'fetch',async(url,options)=>{
    assert.equal(url,'/api/staff/login')
    assert.equal(options.credentials,'same-origin')
    assert.equal(options.headers['X-Otklik-Request'],'1')
    assert.equal(options.redirect,'error')
    assert.equal(options.cache,'no-store')
    assert.deepEqual(JSON.parse(options.body),{username:'synthetic',password:'synthetic-password'})
    return Response.json({id:'test'})
  })
  assert.deepEqual(await staffRequest('/login','POST',{username:'synthetic',password:'synthetic-password'}),{id:'test'})
})

test('authorization failures never expose raw server diagnostics',async t=>{
  t.mock.method(globalThis,'fetch',async()=>new Response('private diagnostic',{status:403}))
  await assert.rejects(staffRequest('/employees'),error=>{
    assert.ok(error instanceof StaffError)
    assert.equal(error.status,403)
    assert.equal(error.message,'Недостаточно прав.')
    return true
  })
})

test('expired private requests notify the workspace, login failures do not',async t=>{
  let expired=0
  const previous=Object.getOwnPropertyDescriptor(globalThis,'window');Object.defineProperty(globalThis,'window',{configurable:true,value:{dispatchEvent:()=>{expired++}}});t.after(()=>{if(previous)Object.defineProperty(globalThis,'window',previous);else delete globalThis.window})
  t.mock.method(globalThis,'fetch',async()=>new Response('',{status:401}))
  await assert.rejects(staffRequest('/employees'));assert.equal(expired,1)
  await assert.rejects(staffRequest('/login','POST',{}));assert.equal(expired,1)
})

test('readonly staff requests keep caller cancellation and mutations are not retried',async t=>{
  const controller=new AbortController();controller.abort()
  t.mock.method(globalThis,'fetch',async(_url,options)=>{assert.equal(options.signal.aborted,true);return Response.json({})})
  await staffRequest('/me','GET',undefined,controller.signal)
  let calls=0;t.mock.method(globalThis,'fetch',async()=>{calls++;throw new TypeError('offline')})
  await assert.rejects(staffRequest('/employees','POST',{}));assert.equal(calls,1)
})
