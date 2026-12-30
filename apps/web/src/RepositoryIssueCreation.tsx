import { useId, useMemo, useState } from 'react';
import type { FormEvent } from 'react';
import { acknowledgeProjectIssueCreation, createProjectIssue, getLatestProjectIssueCreation, getProjectIssueCreation } from './api/generated';
import { hasUnavailablePreset, IssueCreationPresets, PresetOutcome } from './IssueCreationPresets';
import type { Presets } from './IssueCreationPresets';
import type { IssueCreation, IssueFilterOptions, ProjectIssueDraft } from './api/generated';
import { issueWriteOptions, useIssueWriteReceipt } from './useIssueWriteReceipt';

const statuses: Record<IssueCreation['status'], string> = {
  idle: '',
  sending: '请求正在处理，请稍后查询结果。',
  unknown: '结果待确认。请核对 Gitea 中的 Issue，勿重复创建。',
  created: '已在 Gitea 确认创建 Issue。',
  rejected: '创建请求未获接受。请核对当前仓库和权限后再试。',
  acknowledged: '已记录人工核对。可以提交新的创建请求。',
};

const presetErrors = {
  permission: '未创建 Issue。无法确认个人仓库分类权限，请核对权限或清空预设后再提交。',
  candidate: '未创建 Issue。预设项已变化或标签互斥。请重新读取 Issue 核对分类，同组互斥标签只保留一个。',
  unavailable: '未创建 Issue。暂时无法核对分类，请检查授权或稍后再试。',
};

export function RepositoryIssueCreation({ projectID, componentID, visible, showForm, options, openIssue, refreshList, onReadFailure }: {
  projectID: string;
  componentID: string;
  visible: boolean;
  showForm: boolean;
  onReadFailure: (status: number) => void;
  options?: IssueFilterOptions;
  openIssue: (number: string) => void;
  refreshList: () => void;
}) {
  const formID = useId();
  const [title, setTitle] = useState('');
  const [body, setBody] = useState('');
  const [presets, setPresets] = useState<Presets>({});
  const unavailable = hasUnavailablePreset(presets, options);
  const requests = useMemo(() => {
    const path = { project_id: projectID, component_id: componentID };
    return {
      latest: (signal: AbortSignal) => getLatestProjectIssueCreation({ ...issueWriteOptions(signal), path }),
      read: (request_id: string, signal: AbortSignal) => getProjectIssueCreation({ ...issueWriteOptions(signal), path: { ...path, request_id } }),
      create: (body: ProjectIssueDraft, signal: AbortSignal) => createProjectIssue({ ...issueWriteOptions(signal), path, body }),
      acknowledge: (request_id: string, signal: AbortSignal) => acknowledgeProjectIssueCreation({ ...issueWriteOptions(signal), path, body: { request_id } }),
    };
  }, [componentID, projectID]);
  const { receipt, error, busy, uncertain, missing, reviewing, setReviewing, perform, pending, frozen } =
    useIssueWriteReceipt(requests, onReadFailure, (result, original) => {
      if (original && result.request_id === original.request_id && title.trim() === original.title && body === original.body) {
        setTitle('');
        setBody('');
        setPresets({});
      }
    });

  function submit(event: FormEvent<HTMLFormElement>) {
    event.preventDefault();
    const trimmed = title.trim();
    if (!trimmed || !receipt || frozen || unavailable) return;
    void perform('create', { request_id: crypto.randomUUID(), title: trimmed, body, ...presets });
  }

  // A missing detail must not discard a pending creation for the repository.
  if (!visible || (!receipt && error === 404 && !uncertain)) return null;
  return (
    <section className="issue-creation" aria-labelledby="issue-create">
      <h5 className="issue-title" id="issue-create">创建 Issue</h5>
      {showForm && receipt ? (
        <div className="issue-form">
          <form id={formID} onSubmit={submit}>
            <label>标题<input value={title} onChange={(event) => setTitle(event.target.value)}
              readOnly={busy || pending || Boolean(uncertain)} required maxLength={255} /></label>
            <label>正文<textarea value={body} onChange={(event) => setBody(event.target.value)}
              readOnly={busy || pending || Boolean(uncertain)} maxLength={32768} rows={4} /></label>
          </form>
          {/* Keep native select keystrokes outside the form's implicit submission path. */}
          <IssueCreationPresets options={options} draft={presets} onChange={setPresets} disabled={busy || pending || Boolean(uncertain)} />
          <div><button type="submit" form={formID} disabled={frozen || unavailable || !title.trim()}>提交 Issue</button></div>
        </div>
      ) : null}
      <p role="status">
        {busy ? '正在处理 Issue 创建请求。'
          : uncertain ? '暂时无法确认提交结果，草稿已保留。请核对本次请求。'
          : error === 401 ? '工作台会话已失效，请重新登录。'
          : error === 403 ? '当前 Gitea 账号无权对这个仓库创建 Issue。'
          : error === 400 ? '请检查标题、正文和分类预设。'
          : error === 409 ? '需要有效的 Issue 写授权，或当前仓库还有一条请求待核对。'
          : error ? '暂时无法确认创建状态。'
          : receipt?.preset_error ? presetErrors[receipt.preset_error]
          : receipt ? statuses[receipt.status] : ''}
        {!busy && !uncertain && !error && receipt?.presets && <PresetOutcome result={receipt.presets} />}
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
            <button type="button" onClick={refreshList}>查看全部打开的 Issue 核对</button>
            {!reviewing ? <button type="button" disabled={busy} onClick={() => setReviewing(true)}>结束本次核对</button> : null}
          </>
        ) : null}
        {!busy && !uncertain && !error && receipt?.issue_number ? (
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
