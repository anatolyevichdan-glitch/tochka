import assert from 'node:assert/strict'
import { readFile } from 'node:fs/promises'
import { test } from 'node:test'
import ts from 'typescript'

const source = await readFile(new URL('../src/api/appeals.ts', import.meta.url), 'utf8')
const code = ts.transpileModule(source, {
  compilerOptions: { target: ts.ScriptTarget.ES2022, module: ts.ModuleKind.ESNext },
}).outputText
const api = await import(`data:text/javascript;base64,${Buffer.from(code).toString('base64')}`)

test('creation sends only category and trimmed description without retry', async (t) => {
  const calls = []
  t.mock.method(globalThis, 'fetch', async (...args) => { calls.push(args); return Response.json({ trackingNumber: 'OTK-test' }) })
  await api.createAppeal('anxiety', '  Synthetic description  ')
  assert.equal(calls.length, 1)
  assert.equal(calls[0][0], '/api/appeals')
  assert.deepEqual(JSON.parse(calls[0][1].body), { category: 'anxiety', description: 'Synthetic description' })
  assert.equal(calls[0][1].cache, 'no-store')
  assert.equal(calls[0][1].redirect, 'error')
})

test('tracking number stays in POST body and cancellation is forwarded', async (t) => {
  const controller = new AbortController()
  t.mock.method(globalThis, 'fetch', async (url, options) => {
    assert.equal(url, '/api/appeals/check')
    assert.deepEqual(JSON.parse(options.body), { trackingNumber: 'OTK-SECRET' })
    assert.equal(options.signal, controller.signal)
    return new Response('private diagnostic', { status: 404 })
  })
  await assert.rejects(api.checkAppeal(' otk-secret ', controller.signal), { message: 'Обращение не найдено.' })
})
