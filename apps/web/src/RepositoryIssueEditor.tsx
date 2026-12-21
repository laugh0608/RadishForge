import { useEffect, useRef, useState } from 'react';
import type { FormEvent } from 'react';
import { editProjectIssue, getGiteaIssueWriteAuthorization, readProjectIssue } from './api/generated';
import type { IssueEditResult, ProjectIssueDetail } from './api/generated';
import { RepositoryIssueSelection } from './RepositoryIssueSelection';
import { RepositoryIssueActions } from './RepositoryIssueActions';
import { issueWriteOptions } from './useIssueWriteReceipt';

type Draft = { base: ProjectIssueDetail; title: string; body: string };

function editMessage(result: IssueEditResult) {
  switch (result.status) {
    case 'saved':
      return '已从 Gitea 核对保存结果。';
    case 'observed':
      return 'Gitea 当前值已符合草稿。本次写入的响应仍未确认。';
    case 'partial':
      return 'Gitea 只显示了部分修改。草稿已保留。';
    case 'conflict':
      return result.reason === 'edit_in_progress'
        ? '此 Issue 正在处理另一笔编辑。请读取当前版本后继续。'
        : 'Issue 已变化。请核对当前版本，草稿已保留。';
    case 'rejected':
      return result.reason === 'denied'
        ? '当前 Gitea 账号无权编辑此 Issue。草稿已保留。'
        : 'Gitea 拒绝了本次编辑。草稿已保留。';
    case 'unconfirmed':
      return result.reason === 'timeout'
        ? '保存超时，结果待确认。草稿已保留。'
        : '保存结果待确认。草稿已保留。';
  }
}

function isEditResult(value: unknown): value is IssueEditResult {
  return typeof value === 'object' && value !== null && 'status' in value;
}

export function RepositoryIssueEditor({ projectID, componentID, number, issue, onCurrent, onReadFailure, busy, setBusy }: {
  projectID: string;
  componentID: string;
  number: string;
  issue: ProjectIssueDetail | null;
  busy: boolean;
  setBusy: (busy: boolean) => void;
  onCurrent: (issue: ProjectIssueDetail) => void;
  onReadFailure: (status: number) => void;
}) {
  const [mayEdit, setMayEdit] = useState(false);
  const [draft, setDraft] = useState<Draft>();
  const [result, setResult] = useState<IssueEditResult>();
  const [message, setMessage] = useState('');
  const pending = useRef<AbortController | null>(null);
  const titleInput = useRef<HTMLInputElement>(null);
  const editButton = useRef<HTMLButtonElement>(null);
  const editing = Boolean(draft);
  const wasEditing = useRef(false);

  useEffect(() => {
    const controller = new AbortController();
    const signal = AbortSignal.any([controller.signal, AbortSignal.timeout(5000)]);
    void getGiteaIssueWriteAuthorization({ baseUrl: window.location.origin, redirect: 'error', signal })
      .then(({ data, response }) => {
        if (controller.signal.aborted) return;
        if (response?.status === 401) onReadFailure(401);
        setMayEdit(data?.status === 'active');
      })
      .catch(() => {
        if (!controller.signal.aborted) setMayEdit(false);
      });
    return () => {
      controller.abort();
    };
  }, [onReadFailure]);

  useEffect(() => () => {
    pending.current?.abort();
    setBusy(false);
  }, [setBusy]);

  useEffect(() => {
    if (editing) titleInput.current?.focus();
    else if (wasEditing.current) editButton.current?.focus();
    wasEditing.current = editing;
  }, [editing]);

  const path = { project_id: projectID, component_id: componentID, number };
  const trimmed = draft?.title.trim();
  const titleChanged = draft !== undefined && trimmed !== draft.base.title;
  const bodyChanged = draft !== undefined && draft.body !== draft.base.body;
  const titleValid = !titleChanged || (trimmed && Array.from(trimmed).length <= 255 && !/\p{Cc}/u.test(trimmed));
  const bodyValid = !bodyChanged || (draft && Array.from(draft.body).length <= 32768 && !draft.body.includes('\0'));
  const review = result?.status !== 'saved' ? result : undefined;

  async function save(event: FormEvent<HTMLFormElement>) {
    event.preventDefault();
    if (!issue || !draft?.base.edit_revision || !titleValid || !bodyValid || (!titleChanged && !bodyChanged) || review || pending.current) return;
    const controller = new AbortController();
    pending.current = controller;
    setBusy(true);
    setMessage('');
    try {
      const { data, error, response } = await editProjectIssue({
        ...issueWriteOptions(controller.signal), path,
        body: { revision: draft.base.edit_revision, title: titleChanged ? trimmed : undefined, body: bodyChanged ? draft.body : undefined },
      });
      if (controller.signal.aborted) return;
      const update = data ?? (isEditResult(error) ? error : undefined);
      if (update?.current) onCurrent(update.current);
      if (update?.status === 'saved') {
        setDraft(undefined);
        setResult(undefined);
        setMessage(editMessage(update));
      } else if (update) {
        setResult(update);
      } else {
        switch (response?.status) {
          case 400:
            setMessage('请检查标题与正文。草稿已保留。');
            break;
          case 401:
            onReadFailure(401);
            break;
          case 403:
          case 404:
            setResult({ status: 'rejected', reason: 'denied' });
            break;
          case 409:
            setMessage('Issue 写授权或仓库状态已变化。');
            setResult({ status: 'conflict' });
            break;
          default:
            setResult({ status: 'unconfirmed' });
        }
      }
    } catch {
      if (!controller.signal.aborted) setResult({ status: 'unconfirmed', reason: 'transport_error' });
    } finally {
      pending.current = null;
      if (!controller.signal.aborted) setBusy(false);
    }
  }

  async function readCurrent() {
    if (!review || pending.current) return;
    const controller = new AbortController();
    pending.current = controller;
    setBusy(true);
    setMessage('');
    setResult({ ...review, current: undefined });
    try {
      const { data, response } = await readProjectIssue({ ...issueWriteOptions(controller.signal), path });
      if (controller.signal.aborted) return;
      if (data && data.issue_id === draft?.base.issue_id && data.repository.id === draft.base.repository.id) {
        onCurrent(data);
        setResult({ ...review, current: data });
      } else {
        onReadFailure(data ? 409 : response?.status ?? 503);
        setMessage('暂时无法读取当前 Issue。');
      }
    } catch {
      if (!controller.signal.aborted) setMessage('暂时无法读取当前 Issue。');
    } finally {
      pending.current = null;
      if (!controller.signal.aborted) setBusy(false);
    }
  }

  function adoptCurrent() {
    const current = result?.current;
    if (!draft || !current?.edit_revision) return;
    setDraft({
      base: current,
      title: titleChanged ? draft.title : current.title,
      body: bodyChanged ? draft.body : current.body,
    });
    setResult(undefined);
    setMessage('已用当前版本作比较基准，你的修改仍在草稿中。');
    titleInput.current?.focus();
  }

  if (!draft && !issue && !message) return null;
  return (
    <section className="issue-creation" aria-label="Issue 分类、分配与编辑">
      {issue ? (['labels', 'assignees', 'milestones'] as const).map(kind => (
        <RepositoryIssueSelection key={kind + issue.issue_id} kind={kind} issueID={issue.issue_id} repositoryID={issue.repository.id}
          projectID={projectID} componentID={componentID} number={number} mayEdit={mayEdit} onReadFailure={onReadFailure} />
      )) : null}
      {!draft && mayEdit && issue ? (
        <RepositoryIssueActions key={issue.issue_id} issue={issue} path={path} onCurrent={onCurrent} onReadFailure={onReadFailure}
          editButton={editButton} onEdit={() => {
            setMessage('');
            setDraft({ base: issue, title: issue.title, body: issue.body });
          }} />
      ) : null}
      {draft ? (
        <form className="issue-form" onSubmit={save}>
          <label><span id="issue-edit-title-label">编辑标题</span>
            <input ref={titleInput} aria-labelledby="issue-edit-title-label" value={draft.title} readOnly={busy} required maxLength={510}
            onChange={(event) => setDraft({ ...draft, title: event.target.value })} /></label>
          <label><span id="issue-edit-body-label">编辑正文</span>
            <textarea aria-labelledby="issue-edit-body-label" rows={6} value={draft.body} readOnly={busy} maxLength={65536}
            onChange={(event) => setDraft({ ...draft, body: event.target.value })} /></label>
          {!titleValid || !bodyValid ? <p>标题最多 255 个字符，正文最多 32768 个字符。</p> : null}
          <div className="workbench-controls">
            <button type="submit" disabled={busy || !issue || Boolean(review) || !titleValid || !bodyValid || (!titleChanged && !bodyChanged)}>保存修改</button>
            <button type="button" disabled={busy} onClick={() => {
              setDraft(undefined);
              setResult(undefined);
              setMessage('');
            }}>取消编辑</button>
          </div>
        </form>
      ) : null}
      {busy || message || result ? <p role="status">{busy ? '正在与 Gitea 核对 Issue。' : [message, result && editMessage(result)].filter(Boolean).join(' ')}</p> : null}
      {review ? (
        <>
          {review.current ? (
            <div className="issue-comparison" aria-label="Gitea 当前值">
              <h5 className="issue-title">Gitea 当前值</h5>
              <p>{review.current.title}</p>
              <div className="issue-body">{review.current.body || '此 Issue 没有正文。'}</div>
            </div>
          ) : null}
          <div className="workbench-controls">
            <button type="button" disabled={busy} onClick={() => void readCurrent()}>重新读取当前 Issue</button>
            {review.current?.edit_revision ? <button type="button" disabled={busy} onClick={adoptCurrent}>使用当前版本继续编辑</button> : null}
          </div>
        </>
      ) : null}
    </section>
  );
}
