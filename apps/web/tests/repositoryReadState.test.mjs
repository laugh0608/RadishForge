import assert from 'node:assert/strict';
import test from 'node:test';
import { finishCodeRead, initialQuery, startCodeRead } from '../src/repositoryReadState.ts';

const selected = { ...initialQuery, path: 'private/notes.txt', ref: 'ab'.repeat(20) };
const success = {
  data: {
    repository: { id: '49', full_name: 'alice/demo', private: true, pulls_url: 'https://forge.example.test/alice/demo/pulls' },
    file: { path: selected.path, text: 'private preview', preview: 'text' },
  },
};

test('an unavailable repository drops its location through offline retry and recovery', () => {
  for (const error of [401, 403, 404, 409]) {
    const first = startCodeRead(selected);
    const visible = finishCodeRead(first, first.query, success);
    const pending = startCodeRead(visible.query);
    assert.equal(pending.result, undefined);
    const denied = finishCodeRead(pending, pending.query, { error });
    assert.deepEqual(denied, { query: initialQuery, result: { error } });
    assert.equal(finishCodeRead(denied, pending.query, success), denied);

    const retry = startCodeRead(denied.query);
    const offline = finishCodeRead(retry, retry.query, { error: 503 });
    assert.deepEqual(offline, { query: initialQuery, result: { error: 503 } });
    const recovery = startCodeRead(offline.query);
    const root = { data: { repository: success.data.repository, entries: [] } };
    assert.deepEqual(finishCodeRead(recovery, recovery.query, root), { query: initialQuery, result: root });
  }
});

test('a late response cannot replace a retry of the same location or its denial', () => {
  const first = startCodeRead(selected);
  const retry = startCodeRead(first.query);
  assert.equal(finishCodeRead(retry, first.query, success), retry);
  const denied = finishCodeRead(retry, retry.query, { error: 403 });
  assert.equal(finishCodeRead(denied, first.query, success), denied);
});

test('a transient error keeps only the requested location for an explicit retry', () => {
  const pending = startCodeRead(selected);
  const offline = finishCodeRead(pending, pending.query, { error: 503 });
  assert.deepEqual(offline, { query: selected, result: { error: 503 } });
  const retry = startCodeRead(offline.query);
  assert.equal(finishCodeRead(retry, retry.query, success).result, success);
});

test('a denied commit list keeps the view but resets pagination and revision', () => {
  const read = startCodeRead({ ...initialQuery, view: 'commits', page: 3, ref: selected.ref });
  const denied = finishCodeRead(read, read.query, { error: 409 });
  assert.deepEqual(denied.query, { ...initialQuery, view: 'commits' });
});
