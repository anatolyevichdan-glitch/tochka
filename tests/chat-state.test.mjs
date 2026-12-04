import assert from 'node:assert/strict'
import { readFile } from 'node:fs/promises'
import { test } from 'node:test'
import ts from 'typescript'

async function compile(path) {
  const source = await readFile(new URL(path, import.meta.url), 'utf8')
  return ts.transpileModule(source, {
    compilerOptions: { target: ts.ScriptTarget.ES2022, module: ts.ModuleKind.ESNext },
  }).outputText
}
const asURL = code => `data:text/javascript;base64,${Buffer.from(code).toString('base64')}`
const messagesURL = asURL(await compile('../src/api/messages.ts'))
const source = (await compile('../src/api/chat-state.ts')).replace(/(['"])\.\/messages\1/g, JSON.stringify(messagesURL))
const { mergeMessages, chatError, isCancelled } = await import(asURL(source))
const { ChatApiError } = await import(messagesURL)
const message = (id, sequence, text = id) => ({ id, sequence, text })

test('overlapping history and send responses produce one ordered message', () => {
  const current = [message('b', '9007199254740993'), message('a', '9007199254740992')]
  const incoming = [message('b', '9007199254740993', 'updated'), message('c', '9007199254740994')]
  const merged = mergeMessages(current, incoming)
  assert.deepEqual(merged.map(item => item.id), ['a', 'b', 'c'])
  assert.equal(merged[1].text, 'updated')
  assert.equal(current[0].text, 'b')
  assert.equal(incoming.length, 2)
})

test('empty updates preserve history and large sequence numbers', () => {
  assert.deepEqual(mergeMessages([], []), [])
  const history = [message('last', '9223372036854775807')]
  assert.deepEqual(mergeMessages(history, []), history)
  assert.notEqual(mergeMessages(history, []), history)
})

test('server errors retain user wording while unexpected errors hide details', () => {
  assert.equal(chatError(new ChatApiError(409, 'Обращение завершено')), 'Обращение завершено')
  assert.equal(chatError(new Error('private database detail')).includes('private'), false)
  assert.equal(isCancelled(new DOMException('Stopped', 'AbortError')), true)
  assert.equal(isCancelled(new DOMException('Failed', 'NetworkError')), false)
  assert.equal(isCancelled(null), false)
})
