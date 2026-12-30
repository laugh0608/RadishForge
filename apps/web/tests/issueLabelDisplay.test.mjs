import assert from 'node:assert/strict';
import test from 'node:test';
import { issueLabelDisplay, labelOptions } from '../src/issueLabelDisplay.ts';

test('same-name labels retain distinct string IDs and keep the name first for keyboard selection', () => {
  const labels = [
    { id: '9007199254740992', name: 'Bug' },
    { id: '9007199254740993', name: 'Bug' },
  ];
  assert.deepEqual(labelOptions(labels), [
    { id: '9007199254740992', name: 'Bug #9007199254740992（仓库）' },
    { id: '9007199254740993', name: 'Bug #9007199254740993（仓库）' },
  ]);
  assert.deepEqual(labels.map(label => label.name), ['Bug', 'Bug']);
});

test('selected labels outside the catalog are read-only without inferring ownership from the name', () => {
  const label = { id: '2', name: '发布', selected: true, available: false };
  assert.equal(issueLabelDisplay(label), '发布 #2（目录外，只读）');
  assert.equal(issueLabelDisplay({ ...label, id: '7', available: true }), '发布 #7（仓库）');
  assert.equal(issueLabelDisplay({ ...label, name: '发布准备' }), '发布准备 #2（目录外，只读）');
});

test('an ambiguous filter remains unavailable without turning its catalog label into an outside label', () => {
  const item = { id: '4', name: 'API, UI', unavailable: true };
  assert.deepEqual(labelOptions([item]), [{ ...item, name: 'API, UI #4（仓库）' }]);
  assert.equal(labelOptions(undefined), undefined);
  assert.deepEqual(labelOptions([]), []);
});
