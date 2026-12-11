import { useEffect, useRef, useState } from 'react';
import { getGiteaIssueWriteAuthorization } from './api/generated';
import type { GiteaIssueWriteGrant } from './api/generated';

const messages: Record<GiteaIssueWriteGrant['status'], string> = {
  not_authorized: '尚未授权。',
  authorizing: '等待在 Gitea 完成授权。',
  verifying: '正在核对 Gitea 账号与权限。',
  active: '已启用 Issue 写授权。操作仍由 Gitea 核对当前仓库权限。',
  refreshing: '正在刷新写授权。',
  stopped: '已在工作台停用。Gitea 端的撤销状态未知。',
  reauthorize: '现有写授权不可用，请重新授权。',
  unknown: '暂时无法确认授权状态。',
};

export function GiteaIssueWrite() {
  const [status, setStatus] = useState<GiteaIssueWriteGrant['status'] | 'disabled' | 'unavailable'>();
  const heading = useRef<HTMLHeadingElement>(null);

  useEffect(() => {
    const controller = new AbortController();
    const signal = AbortSignal.any([controller.signal, AbortSignal.timeout(5000)]);
    void getGiteaIssueWriteAuthorization({ baseUrl: window.location.origin, redirect: 'error', signal })
      .then(({ data, response }) => {
        if (!controller.signal.aborted) setStatus(data?.status ?? (response?.status === 404 ? 'disabled' : 'unavailable'));
      })
      .catch(() => {
        if (!controller.signal.aborted) setStatus('unavailable');
      });
    return () => controller.abort();
  }, []);

  useEffect(() => {
    if (status && window.location.hash === '#gitea-issue-write') heading.current?.focus();
  }, [status]);

  if (!status || status === 'disabled') return null;
  const mayStart = ['not_authorized', 'stopped', 'reauthorize', 'authorizing', 'verifying', 'unknown'].includes(status);
  return (
    <section className="resource-grant" aria-labelledby="gitea-issue-write">
      <h3 id="gitea-issue-write" tabIndex={-1} ref={heading}>Issue 写授权</h3>
      <p role="status">{status === 'unavailable' ? '暂时无法读取 Issue 写授权状态。' : messages[status]}</p>
      {mayStart ? (
        <form method="post" action="/api/v1/auth/gitea/issue-write/start">
          <button type="submit">前往 Gitea 授权 Issue 写入</button>
        </form>
      ) : null}
      {status !== 'not_authorized' && status !== 'stopped' && status !== 'unavailable' ? (
        <form method="post" action="/api/v1/auth/gitea/issue-write/stop">
          <button type="submit">在工作台停用 Issue 写授权</button>
        </form>
      ) : null}
    </section>
  );
}
