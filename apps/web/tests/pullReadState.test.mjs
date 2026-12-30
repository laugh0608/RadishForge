import assert from 'node:assert/strict';
import test from 'node:test';
import { finishPullRead } from '../src/pullReadState.ts';

const success = {
  data: {
    repository: { id: '17', full_name: 'alice/work', private: true, default_branch: 'main' },
    items: [{ number: '1', title: 'Private', state: 'merged', url: 'https://forge.example.test/alice/work/pulls/1' }],
    has_more: false,
  },
};

test('a denied PR read drops the old page, including through a failed retry', () => {
  for (const error of [401, 403, 404, 409]) {
    const request = { page: 2 };
    const denied = finishPullRead(request, request, { error });
    assert.deepEqual(denied, { page: 1, result: { error } });
    const retry = { page: denied.page };
    const offline = finishPullRead(retry, retry, { error: 503 });
    assert.deepEqual(offline, { page: 1, result: { error: 503 } });
    assert.equal(finishPullRead(offline, request, success), offline);
  }
});

test('a late PR result cannot replace a new page, a retry, or its rejection', () => {
  const first = { page: 2 };
  for (const page of [1, 2]) {
    const current = { page };
    assert.equal(finishPullRead(current, first, success), current);
    const denied = finishPullRead(current, current, { error: 403 });
    assert.equal(finishPullRead(denied, first, success), denied);
    assert.equal(finishPullRead(denied, current, success), denied);
  }
});

test('a transient PR failure permits an explicit retry at the same page', () => {
  const request = { page: 2 };
  const offline = finishPullRead(request, request, { error: 503 });
  assert.deepEqual(offline, { page: 2, result: { error: 503 } });
  const retry = { page: offline.page };
  assert.deepEqual(finishPullRead(retry, retry, success), { page: 2, result: success });
});
