import { useEffect, useRef, useState } from 'react';
import type { FormEvent } from 'react';
import { acknowledgeProjectIssueCreation, createProjectIssue, getLatestProjectIssueCreation, getProjectIssueCreation } from './api/generated';
import type { IssueCreation, ProjectIssueDraft } from './api/generated';

const statuses: Record<IssueCreation['status'], string> = {
  idle: '',
  sending: '请求正在处理，请稍后查询结果。',
  unknown: '结果待确认。请读取 Issue 列表核对，再决定是否重新创建。',
  created: '已在 Gitea 确认创建。',
  rejected: '创建请求未获接受。请核对当前仓库和权限后再试。',
  acknowledged: '已记录人工核对。可以提交新的创建请求。',
};

function requestOptions(signal: AbortSignal) {
  return { baseUrl: window.location.origin, redirect: 'error' as const, signal: AbortSignal.any([signal, AbortSignal.timeout(45000)]) };
}

export function RepositoryIssueCreation({ projectID, componentID, showForm, openIssue, refreshList }: {
  projectID: string;
  componentID: string;
  showForm: boolean;
  openIssue: (number: string) => void;
  refreshList: () => void;
}) {
  const [title, setTitle] = useState('');
  const [body, setBody] = useState('');
  const [receipt, setReceipt] = useState<IssueCreation>();
  const [error, setError] = useState<number>();
  const [busy, setBusy] = useState(true);
  const [uncertain, setUncertain] = useState<ProjectIssueDraft>();
  const [missing, setMissing] = useState(false);
  const [reviewing, setReviewing] = useState(false);
  const inFlight = useRef<AbortController | null>(null);
  const submitted = useRef<ProjectIssueDraft | null>(null);

  useEffect(() => {
    const controller = new AbortController();
    const path = { project_id: projectID, component_id: componentID };
    void getLatestProjectIssueCreation({ ...requestOptions(controller.signal), path })
      .then(({ data, response }) => {
        if (!controller.signal.aborted) {
          setReceipt(data);
          setError(data ? undefined : response?.status ?? 503);
        }
      }).catch(() => {
        if (!controller.signal.aborted) setError(503);
      }).finally(() => {
        if (!controller.signal.aborted) setBusy(false);
      });
    return () => {
      controller.abort();
      inFlight.current?.abort();
    };
  }, [componentID, projectID]);

  async function perform(action: 'refresh' | 'create' | 'acknowledge', draft?: ProjectIssueDraft) {
    if (inFlight.current || busy) return;
    const controller = new AbortController();
    inFlight.current = controller;
    if (action === 'create' && draft) submitted.current = draft;
    setBusy(true);
    setError(undefined);
    setMissing(false);
    setReviewing(false);
    const path = { project_id: projectID, component_id: componentID };
    const options = { ...requestOptions(controller.signal), path };
    try {
      const requestID = uncertain?.request_id;
      const result = action === 'create' && draft
        ? await createProjectIssue({ ...options, body: draft })
        : action === 'acknowledge' && receipt?.request_id
          ? await acknowledgeProjectIssueCreation({ ...options, body: { request_id: receipt.request_id } })
          : requestID
            ? await getProjectIssueCreation({ ...options, path: { ...path, request_id: requestID } })
            : await getLatestProjectIssueCreation(options);
      if (controller.signal.aborted) return;
      if (result.data) {
        setReceipt(result.data);
        setUncertain(undefined);
        const original = submitted.current;
        if (result.data.status === 'created' && original && result.data.request_id === original.request_id &&
            title.trim() === original.title && body === original.body) {
          setTitle('');
          setBody('');
        }
      } else {
        const status = result.response?.status ?? 503;
        if (action === 'refresh' && requestID && status === 404) {
          setMissing(true);
        } else {
          setError(status);
          if (action === 'create' && draft && status >= 500) setUncertain(draft);
        }
      }
    } catch {
      if (!controller.signal.aborted) {
        setError(503);
        if (action === 'create' && draft) setUncertain(draft);
      }
    } finally {
      inFlight.current = null;
      if (!controller.signal.aborted) setBusy(false);
    }
  }

  function submit(event: FormEvent<HTMLFormElement>) {
    event.preventDefault();
    const trimmed = title.trim();
    if (!trimmed || !receipt || frozen) return;
    void perform('create', { request_id: crypto.randomUUID(), title: trimmed, body });
  }

  if (!receipt && error === 404 && !uncertain) return null;
  const pending = receipt?.status === 'sending' || receipt?.status === 'unknown';
  const frozen = Boolean(busy || pending || uncertain || (error && error !== 400));
  return (
    <section className="issue-creation" aria-labelledby="issue-create">
      <h5 className="issue-title" id="issue-create">创建 Issue</h5>
      {showForm && receipt ? (
        <form className="issue-form" onSubmit={submit}>
          <label>标题<input value={title} onChange={(event) => setTitle(event.target.value)}
            readOnly={busy || Boolean(uncertain)} required maxLength={255} /></label>
          <label>正文<textarea value={body} onChange={(event) => setBody(event.target.value)}
            readOnly={busy || Boolean(uncertain)} maxLength={32768} rows={4} /></label>
          <div><button type="submit" disabled={frozen || !title.trim()}>提交 Issue</button></div>
        </form>
      ) : null}
      <p role="status">
        {busy ? '正在处理 Issue 创建请求。'
          : uncertain ? '暂时无法确认提交结果，草稿已保留。请核对本次请求。'
          : error === 401 ? '工作台会话已失效，请重新登录。'
          : error === 403 ? '当前 Gitea 账号无权对这个仓库创建 Issue。'
          : error === 400 ? '请检查标题和正文。'
          : error === 409 ? '需要有效的 Issue 写授权，或当前仓库还有一条请求待核对。'
          : error ? '暂时无法确认创建状态。'
          : receipt ? statuses[receipt.status] : ''}
      </p>
      <div className="workbench-controls">
        {error === 409 ? <a href="#gitea-issue-write">查看 Issue 写授权</a> : null}
        {pending || uncertain || error ? (
          <button type="button" disabled={busy} onClick={() => void perform('refresh')}>查询创建结果</button>
        ) : null}
        {missing && uncertain ? (
          <button type="button" disabled={busy} onClick={() => void perform('create', uncertain)}>以同一请求编号重新提交</button>
        ) : null}
        {receipt?.status === 'unknown' ? (
          <>
            <button type="button" onClick={refreshList}>刷新 Issue 列表核对</button>
            {!reviewing ? <button type="button" disabled={busy} onClick={() => setReviewing(true)}>结束本次核对</button> : null}
          </>
        ) : null}
        {receipt?.issue_number ? (
          <button type="button" onClick={() => openIssue(receipt.issue_number!)}>查看 Issue #{receipt.issue_number}</button>
        ) : null}
      </div>
      {reviewing ? (
        <>
          <p>请先核对 Gitea 中的 Issue。确认后可以发起新请求，若上次已成功，重新创建会产生重复 Issue。</p>
          <div className="workbench-controls">
            <button type="button" onClick={() => setReviewing(false)}>继续核对</button>
            <button type="button" onClick={() => void perform('acknowledge')}>确认已核对，允许新请求</button>
          </div>
        </>
      ) : null}
    </section>
  );
}
