import { useEffect, useMemo, useState } from 'react';
import type { FormEvent } from 'react';
import {
  acknowledgeProjectIssueCommentCreation, createProjectIssueComment, getLatestProjectIssueCommentCreation,
  getProjectIssueCommentCreation, listProjectIssueComments,
} from './api/generated';
import type { IssueCommentCreation, ProjectIssueCommentDraft, ProjectIssueDetail, ProjectIssueDiscussion } from './api/generated';
import { issueWriteOptions, useIssueWriteReceipt } from './useIssueWriteReceipt';

type DiscussionResult = { issue: ProjectIssueDetail; revision: number } &
  ({ data: ProjectIssueDiscussion } | { error: number });

const statusText: Record<IssueCommentCreation['status'], string> = {
  idle: '',
  sending: '正在提交评论，请稍后查询结果。',
  unknown: '评论结果待确认。请刷新评论核对，草稿已保留。',
  created: '评论已在 Gitea 确认发布。',
  rejected: 'Gitea 拒绝了评论。请核对当前 Issue 的权限和状态。',
  acknowledged: '已记录人工核对，可以提交新的评论。',
};

const commentDate = new Intl.DateTimeFormat('zh-CN', { dateStyle: 'medium', timeStyle: 'short' });

function readMessage(status: number) {
  if (status === 401) return '工作台会话已失效，请重新登录。';
  if (status === 403 || status === 404) return '此 Issue 已不可用，或当前账号无权读取评论。';
  if (status === 409) return 'Gitea 授权或 Issue 已变化，请重新读取。';
  return '暂时无法读取评论。可以前往 Gitea 查看讨论。';
}

export function RepositoryIssueComments({ projectID, componentID, number, issue, onReadFailure }: {
  projectID: string;
  componentID: string;
  number: string;
  issue: ProjectIssueDetail | null;
  onReadFailure: (status: number) => void;
}) {
  const [body, setBody] = useState('');
  const [revision, setRevision] = useState(0);
  const [discussion, setDiscussion] = useState<DiscussionResult>();
  const path = useMemo(() => ({ project_id: projectID, component_id: componentID, number }), [componentID, number, projectID]);
  const requests = useMemo(() => ({
    latest: (signal: AbortSignal) => getLatestProjectIssueCommentCreation({ ...issueWriteOptions(signal), path }),
    read: (request_id: string, signal: AbortSignal) =>
      getProjectIssueCommentCreation({ ...issueWriteOptions(signal), path: { ...path, request_id } }),
    create: (body: ProjectIssueCommentDraft, signal: AbortSignal) => createProjectIssueComment({ ...issueWriteOptions(signal), path, body }),
    acknowledge: (request_id: string, signal: AbortSignal) =>
      acknowledgeProjectIssueCommentCreation({ ...issueWriteOptions(signal), path, body: { request_id } }),
  }), [path]);
  const { receipt, error, busy, uncertain, missing, reviewing, setReviewing, perform, pending, frozen } =
    useIssueWriteReceipt(requests, onReadFailure, (result, original) => {
      if (original && result.request_id === original.request_id && body === original.body) setBody('');
      setRevision((value) => value + 1);
    });

  useEffect(() => {
    if (!issue) return;
    const controller = new AbortController();
    void listProjectIssueComments({ ...issueWriteOptions(controller.signal), path }).then(({ data, response }) => {
      if (controller.signal.aborted) return;
      if (!data || data.issue_id !== issue.issue_id) {
        const error = data ? 409 : response?.status ?? 503;
        onReadFailure(error);
        setDiscussion({ issue, revision, error });
        return;
      }
      setDiscussion({ issue, revision, data });
    }).catch(() => {
      if (!controller.signal.aborted) setDiscussion({ issue, revision, error: 503 });
    });
    return () => controller.abort();
  }, [issue, path, revision, onReadFailure]);

  if (!issue) return null;
  const read = discussion?.issue === issue && discussion.revision === revision ? discussion : undefined;
  const data = read && 'data' in read ? read.data : undefined;
  const bodyValid = body.trim().length > 0 && Array.from(body).length <= 32768 && !body.includes('\0');

  function submit(event: FormEvent<HTMLFormElement>) {
    event.preventDefault();
    if (!data || frozen || !receipt || !bodyValid) return;
    void perform('create', { request_id: crypto.randomUUID(), issue_id: data.issue_id, body });
  }

  return (
    <section className="issue-creation" aria-labelledby="issue-comments">
      <h5 className="issue-title" id="issue-comments">评论</h5>
      <div className="workbench-controls">
        <button type="button" onClick={() => setRevision((value) => value + 1)}>刷新评论</button>
        <a href={issue.url} target="_blank" rel="noreferrer">在 Gitea 查看 Issue</a>
      </div>
      <p role="status">{!read ? '正在读取评论。' : 'error' in read ? readMessage(read.error)
        : read.data.comments.length ? `${read.data.comments.length} 条评论` : '暂无评论。'}</p>
      {data?.comments.length ? (
        <ul className="workbench-list issue-comments">
          {data.comments.map((comment) => (
            <li key={comment.id} id={`issue-comment-${comment.id}`} tabIndex={-1}>
              <p><strong>{comment.author || '作者不可用'}</strong> ·{' '}
                <time dateTime={comment.created_at}>{commentDate.format(new Date(comment.created_at))}</time></p>
              <div className="issue-body">{comment.body || '此评论没有正文。'}</div>
            </li>
          ))}
        </ul>
      ) : null}
      {receipt ? (
        <form className="issue-form" onSubmit={submit}>
          <label><span id="issue-comment-text-label">评论正文</span>
            <textarea aria-labelledby="issue-comment-text-label" value={body} readOnly={busy || Boolean(uncertain)}
              onChange={(event) => setBody(event.target.value)} rows={4} maxLength={65536} required /></label>
          <div><button type="submit" disabled={!data || !bodyValid || frozen}>发表评论</button></div>
        </form>
      ) : null}
      {error !== 404 || receipt || uncertain ? (
        <p role="status">
          {busy ? '正在核对评论请求。'
            : uncertain ? '评论结果暂时无法确认。草稿已保留，请查询本次请求。'
            : error === 401 ? '工作台会话已失效，请重新登录。'
            : error === 403 ? '当前 Gitea 账号无权评论此 Issue。'
            : error === 409 ? '需要有效的 Issue 写授权，或当前 Issue 有请求待核对。'
            : error === 400 ? '请检查评论正文。草稿已保留。'
            : error ? '暂时无法确认评论状态。'
            : receipt ? statusText[receipt.status] : ''}
        </p>
      ) : null}
      <div className="workbench-controls">
        {error === 409 ? <a href="#gitea-issue-write">查看 Issue 写授权</a> : null}
        {pending || uncertain || (error && error !== 404) ? (
          <button type="button" disabled={busy} onClick={() => void perform('refresh')}>查询评论结果</button>
        ) : null}
        {missing && uncertain ? (
          <button type="button" disabled={busy} onClick={() => void perform('create', uncertain)}>以同一请求编号重新提交评论</button>
        ) : null}
        {receipt?.status === 'unknown' && !reviewing ? (
          <button type="button" disabled={busy} onClick={() => setReviewing(true)}>结束本次评论核对</button>
        ) : null}
        {receipt?.comment_id && data?.comments.some((comment) => comment.id === receipt.comment_id) ? (
          <a href={`#issue-comment-${receipt.comment_id}`}>查看已确认的评论</a>
        ) : null}
      </div>
      {reviewing ? (
        <>
          <p>请先查看 Gitea 中的评论。如果此前已发表，再提交可能产生重复评论。</p>
          <div className="workbench-controls">
            <button type="button" onClick={() => setReviewing(false)}>继续核对</button>
            <button type="button" onClick={() => void perform('acknowledge')}>确认已核对，允许新评论</button>
          </div>
        </>
      ) : null}
    </section>
  );
}
