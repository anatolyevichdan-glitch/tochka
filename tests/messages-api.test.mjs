import assert from 'node:assert/strict'
import { readFile } from 'node:fs/promises'
import { test } from 'node:test'
import ts from 'typescript'

const source = await readFile(new URL('../src/api/messages.ts', import.meta.url), 'utf8')
const compiled = ts.transpileModule(source, {
  compilerOptions: { target: ts.ScriptTarget.ES2022, module: ts.ModuleKind.ESNext },
}).outputText
const api = await import(`data:text/javascript;base64,${Buffer.from(compiled).toString('base64')}`)

test('chat API preserves private credentials, cursors and cancellation', async (t) => {
  const calls = []
  const page = { messages: [], nextCursor: '9007199254740993', hasMore: false }
  t.mock.method(globalThis, 'fetch', async (...args) => {
    calls.push(args)
    return Response.json(page)
  })
  const controller = new AbortController()
  assert.deepEqual(await api.readMessages(' OTK-secret ', page.nextCursor, controller.signal), page)
  const [url, options] = calls[0]
  assert.equal(url, '/api/appeals/messages?after=9007199254740993')
  assert.equal(url.includes('secret'), false)
  assert.equal(options.headers.Authorization, 'Bearer OTK-secret')
  assert.equal(options.cache, 'no-store')
  assert.equal(options.credentials, 'omit')
  assert.equal(options.redirect, 'error')
  assert.equal(options.signal, controller.signal)
  await api.sendMessage('OTK-secret', 'Привет', controller.signal)
  assert.equal(calls[1][1].method, 'POST')
  assert.deepEqual(JSON.parse(calls[1][1].body), { text: 'Привет' })
  assert.equal(calls[1][1].signal, controller.signal)
})

test('chat API rejects invalid cursors before sending requests', async (t) => {
  const fetch = t.mock.method(globalThis, 'fetch', () => assert.fail('unexpected request'))
  for (const cursor of ['-1', '1.5', 'NaN', '', '9223372036854775808']) {
    await assert.rejects(api.readMessages('OTK-secret', cursor), { status: 400 })
  }
  assert.equal(fetch.mock.callCount(), 0)
})

test('HTTP failures expose stable user messages without server content', async (t) => {
  let status = 409
  t.mock.method(globalThis, 'fetch', async () => new Response('private server diagnostic', { status }))
  await assert.rejects(api.sendMessage('OTK-secret', 'Привет'), (error) => {
    assert.ok(error instanceof api.ChatApiError)
    assert.equal(error.status, 409)
    assert.match(error.message, /завершено/)
    return true
  })
  status = 503
  await assert.rejects(api.readMessages('OTK-secret'), {
    message: 'Сервис временно недоступен.',
  })
})

test('network cancellation reaches the caller without retrying a POST', async (t) => {
  const reason = new DOMException('Cancelled', 'AbortError')
  const fetch = t.mock.method(globalThis, 'fetch', async () => { throw reason })
  await assert.rejects(api.sendMessage('OTK-secret', 'Привет'), (error) => error === reason)
  assert.equal(fetch.mock.callCount(), 1)
})
