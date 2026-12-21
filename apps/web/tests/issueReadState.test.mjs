import assert from 'node:assert/strict';
import test from 'node:test';
import { failRead, finishRead, restricted, sessionExpired, updateDetail } from '../src/issueReadState.ts';

const query = { filters: {}, state: 'open', page: 1, number: '24' };
const data = { repository: { id: '1' }, issue_id: '91', number: '24', title: 'private', body: 'content' };
const original = { query, data };

test('a denied panel read removes the detail and blocks late writes', () => {
  for (const status of [401, 403, 404, 409]) {
    const denied = failRead(original, query, status);
    assert.deepEqual(denied, { query, error: status });
    assert.ok(restricted(denied));
    assert.equal(updateDetail(denied, query, data), denied);
  }
});

test('a failed retry keeps restricted content hidden until a verified read', () => {
  const denied = failRead(original, query, 403);
  const offline = finishRead(denied, { query: { ...query }, error: 503 });
  assert.ok(restricted(offline));
  assert.equal(offline.error, 503);
  assert.equal(finishRead(offline, original), original);
  const filtered = { query: { ...query, number: undefined }, error: 422, options: { repository_id: '1' } };
  assert.equal(finishRead(offline, filtered), filtered);
  assert.equal(restricted(filtered), false);
});

test('ordinary read failures keep the editor mounted and panel errors local', () => {
  assert.equal(failRead(original, query, 503), original);
  assert.equal(restricted(finishRead(original, { query, error: 503 })), false);
});

test('late callbacks from a different navigation cannot change the current detail', () => {
  const previousQuery = { ...query };
  assert.equal(failRead(original, previousQuery, 403), original);
  assert.equal(updateDetail(original, previousQuery, { ...data, title: 'old' }), original);
  assert.equal(updateDetail(original, query, { ...data, title: 'new' }).data.title, 'new');
});

test('a session failure takes priority over navigation and pending successful reads', () => {
  const expired = failRead(original, { ...query }, 401);
  assert.ok(sessionExpired(expired));
  assert.equal(finishRead(expired, original), expired);
  assert.equal(failRead(expired, expired.query, 404), expired);
  assert.ok(sessionExpired(failRead(undefined, query, 401)));
});

test('a changed repository, Issue ID or number invalidates the read', () => {
  for (const change of [{ repository: { id: '2' } }, { issue_id: '92' }, { number: '25' }]) {
    assert.deepEqual(updateDetail(original, query, { ...data, ...change }), { query, error: 409 });
  }
});
