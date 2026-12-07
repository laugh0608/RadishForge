import { useEffect, useRef, useState } from 'react';
import type { FormEvent } from 'react';
import { getGiteaResourceAuthorization, readGiteaResourceRepository } from './api/generated';
import type { GetGiteaResourceAuthorizationResponse, ReadGiteaResourceRepositoryResponse } from './api/generated';

type GrantStatus = GetGiteaResourceAuthorizationResponse['status'];
type RepositoryResult = ReadGiteaResourceRepositoryResponse | { message: string };

const statusText: Record<GrantStatus, string> = {
  not_authorized: '尚未授权。',
  authorizing: '等待在 Gitea 完成授权。',
  verifying: '正在核对 Gitea 账号与权限。',
  active: '已启用。本次读取将向 Gitea 核实仓库权限。',
  refreshing: '正在刷新授权。请稍后重新检查。',
  stopped: '已在工作台停用。Gitea 端的撤销状态未知。',
  reauthorize: '现有授权不可用。请重新授权。',
  unknown: '暂时无法确认授权。可先在工作台停用，再重新授权。',
};

export function GiteaResource() {
  const [status, setStatus] = useState<GrantStatus | 'loading' | 'unavailable' | 'disabled'>('loading');
  const [check, setCheck] = useState(0);
  const [reading, setReading] = useState(false);
  const [result, setResult] = useState<RepositoryResult | null>(null);
  const heading = useRef<HTMLHeadingElement>(null);
  const runningRead = useRef<AbortController | null>(null);

  useEffect(() => {
    const controller = new AbortController();
    const signal = AbortSignal.any([controller.signal, AbortSignal.timeout(5000)]);
    void getGiteaResourceAuthorization({ baseUrl: window.location.origin, redirect: 'error', signal })
      .then(({ data, response }) => {
        if (controller.signal.aborted) return;
        setStatus(response?.status === 404 ? 'disabled' : data?.status ?? 'unavailable');
      })
      .catch(() => {
        if (!controller.signal.aborted) setStatus('unavailable');
      });
    return () => controller.abort();
  }, [check]);

  useEffect(() => () => runningRead.current?.abort(), []);

  useEffect(() => {
    if (status !== 'loading' && window.location.hash === '#gitea-resource' && document.activeElement === document.body) {
      heading.current?.focus();
    }
  }, [status]);

  async function readRepository(event: FormEvent<HTMLFormElement>) {
    event.preventDefault();
    if (runningRead.current) return;
    const form = new FormData(event.currentTarget);
    const owner = String(form.get('owner')).trim();
    const repo = String(form.get('repo')).trim();
    const controller = new AbortController();
    const signal = AbortSignal.any([controller.signal, AbortSignal.timeout(35000)]);
    runningRead.current = controller;
    setReading(true);
    setResult(null);
    try {
      const { data, response } = await readGiteaResourceRepository({
        baseUrl: window.location.origin, redirect: 'error', signal, query: { owner, repo },
      });
      if (controller.signal.aborted) return;
      if (data) {
        setResult(data);
        return;
      }
      const code = response?.status;
      setResult({ message: code === 400 ? '请输入有效的仓库所有者和名称。'
        : code === 403 ? 'Gitea 当前未允许读取该仓库或使用此凭据。'
        : code === 409 ? '当前授权不可用。请查看授权状态。'
        : '暂时无法核实仓库权限。' });
      setCheck((previous) => previous + 1);
    } catch {
      if (!controller.signal.aborted) {
        setResult({ message: '暂时无法核实仓库权限。' });
        setCheck((previous) => previous + 1);
      }
    } finally {
      runningRead.current = null;
      if (!controller.signal.aborted) setReading(false);
    }
  }

  if (status === 'disabled') return null;
  const canStart = status === 'not_authorized' || status === 'stopped' || status === 'reauthorize' || status === 'authorizing';
  const canStop = status === 'active' || status === 'authorizing' || status === 'verifying' || status === 'refreshing' ||
    status === 'unknown' || status === 'reauthorize';
  const canRecheck = status === 'authorizing' || status === 'verifying' || status === 'refreshing' || status === 'unavailable';

  return (
    <div className="resource-grant">
      <h3 id="gitea-resource" ref={heading} tabIndex={-1}>仓库只读授权</h3>
      <p role="status">{status === 'loading' ? '正在检查授权状态。'
        : status === 'unavailable' ? '暂时无法读取授权状态。' : statusText[status]}</p>
      {canStart ? (
        <form action="/api/v1/auth/gitea/resource/start" method="post">
          <button type="submit">{status === 'not_authorized' ? '前往 Gitea 授权' : '重新授权'}</button>
        </form>
      ) : null}
      {canStop ? (
        <form action="/api/v1/auth/gitea/resource/stop" method="post">
          <button type="submit">在工作台停用授权</button>
        </form>
      ) : null}
      {canRecheck ? (
        <button type="button" onClick={() => setCheck((previous) => previous + 1)}>重新检查授权</button>
      ) : null}
      {status === 'active' ? (
        <form className="repository-read" onSubmit={readRepository}>
          <label>仓库所有者<input name="owner" required maxLength={100} autoComplete="off" /></label>
          <label>仓库名称<input name="repo" required maxLength={100} autoComplete="off" /></label>
          <button type="submit" aria-disabled={reading}>读取仓库</button>
        </form>
      ) : null}
      <div role="status" aria-live="polite">
        {reading ? '正在读取仓库。' : null}
        {result && 'message' in result ? result.message : null}
        {status === 'active' && result && 'full_name' in result ? (
          <p>{result.full_name} · {result.private ? '私有仓库' : '公开仓库'}</p>
        ) : null}
      </div>
    </div>
  );
}
