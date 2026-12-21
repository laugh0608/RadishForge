import { useEffect, useRef, useState } from 'react';
import type { Ref } from 'react';
import { changeProjectIssueState, readProjectIssue } from './api/generated';
import type { IssueState, IssueStateResult, ProjectIssueDetail, ProjectIssueStateChange } from './api/generated';
import { issueWriteOptions } from './useIssueWriteReceipt';

type Props = {
  issue: ProjectIssueDetail;
  path: { project_id: string; component_id: string; number: string };
  onCurrent: (issue: ProjectIssueDetail) => void;
  onReadFailure: (status: number) => void;
  editButton: Ref<HTMLButtonElement>;
  onEdit: () => void;
};

function stateMessage(result: IssueStateResult, target: IssueState) {
  const state = target === 'closed' ? '已关闭' : '已重新打开';
  switch (result.status) {
    case 'saved': return 'Issue ' + state + '，已与 Gitea 核对。';
    case 'unchanged': return 'Issue 已处于目标状态，未重复提交。';
    case 'observed': return 'Gitea 当前显示目标状态，无法确认是否由本次操作更改。';
    case 'rejected': return 'Gitea 拒绝了本次操作，请核对权限或仓库状态。';
    case 'conflict': return result.reason === 'edit_in_progress'
      ? '另一笔修改正在处理。请稍后核对状态。'
      : 'Issue 已发生变化，请核对当前状态。';
    case 'unconfirmed': return result.reason === 'timeout'
      ? '请求超时，结果待确认。请重新核对状态。'
      : '操作结果待确认，请重新核对状态。';
  }
}

function isStateResult(value: unknown): value is IssueStateResult {
  return typeof value === 'object' && value !== null && 'status' in value &&
    ['saved', 'unchanged', 'observed', 'conflict', 'rejected', 'unconfirmed'].includes(String(value.status));
}

export function RepositoryIssueActions({ issue, path, onCurrent, onReadFailure, editButton, onEdit }: Props) {
  const [message, setMessage] = useState('');
  const [busy, setBusy] = useState(false);
  const [review, setReview] = useState(false);
  const [confirming, setConfirming] = useState(false);
  const pending = useRef<AbortController | null>(null);
  const action = useRef<HTMLButtonElement>(null);
  const change: ProjectIssueStateChange = issue.state === 'open'
    ? { issue_id: issue.issue_id, expected_state: issue.state, target_state: 'closed' }
    : { issue_id: issue.issue_id, expected_state: issue.state, target_state: 'open' };
  const target = change.target_state;
  const label = target === 'closed' ? '关闭 Issue' : '重新打开 Issue';

  useEffect(() => () => pending.current?.abort(), []);

  async function perform() {
    if (pending.current) return;
    if (!review && !confirming) {
      setConfirming(true);
      setMessage('确认要' + label + ' #' + issue.number + ' 吗？');
      return;
    }
    const controller = new AbortController();
    pending.current = controller;
    setBusy(true);
    setConfirming(false);
    const options = { ...issueWriteOptions(controller.signal), path };
    try {
      if (review) {
        const { data, response } = await readProjectIssue(options);
        if (controller.signal.aborted) return;
        if (!data || data.issue_id !== issue.issue_id || data.repository.id !== issue.repository.id) {
          onReadFailure(data ? 409 : response?.status ?? 503);
          setMessage('仍无法确认当前状态，未重新提交。');
          return;
        }
        onCurrent(data);
        setReview(false);
        setMessage('已重新读取 Gitea 当前状态，未重新提交。');
        return;
      }
      const { data, error, response } = await changeProjectIssueState({ ...options, body: change });
      if (controller.signal.aborted) return;
      const result = data ?? (isStateResult(error) ? error : undefined);
      if (result) {
        if (result.current) onCurrent(result.current);
        setMessage(stateMessage(result, target));
        setReview(result.status === 'unconfirmed' || result.status === 'conflict');
      } else if (response?.status === 401) {
        onReadFailure(401);
      } else if (response?.status === 403 || response?.status === 404) {
        setMessage('此 Issue 已不可用或当前账号无权更改状态。');
      } else {
        setReview(true);
        setMessage(response?.status === 409 ? '授权或 Issue 已变化，请核对状态。' : '操作结果待确认，请重新核对状态。');
      }
    } catch {
      if (!controller.signal.aborted) {
        setReview(true);
        setMessage('暂时无法确认状态，请稍后核对。');
      }
    } finally {
      pending.current = null;
      if (!controller.signal.aborted) setBusy(false);
    }
  }

  return (
    <>
      <div className="workbench-controls">
        {issue.edit_revision ? <button type="button" ref={editButton} disabled={busy || confirming || review}
          onClick={onEdit}>编辑标题与正文</button> : null}
        <button type="button" ref={action} aria-disabled={busy} onClick={() => void perform()}>
          {review ? '重新核对状态' : confirming ? '确认' + label : label}
        </button>
        {confirming ? <button type="button" onClick={() => {
          setConfirming(false);
          setMessage('');
          action.current?.focus();
        }}>取消</button> : null}
      </div>
      <p role="status">{busy ? '正在与 Gitea 核对状态。' : message}</p>
    </>
  );
}
