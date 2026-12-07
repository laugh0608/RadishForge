import { useEffect, useRef, useState } from 'react';
import { getGiteaBinding } from './api/generated';
import type { GetGiteaBindingResponse } from './api/generated';
import { GiteaResource } from './GiteaResource';

type BindingState = GetGiteaBindingResponse | 'unavailable' | null;

export function GiteaBinding() {
  const [state, setState] = useState<BindingState>(null);
  const heading = useRef<HTMLHeadingElement>(null);
  const hasAccount = state !== null && state !== 'unavailable' && Boolean(state.binding ?? state.candidate);

  useEffect(() => {
    const controller = new AbortController();
    const signal = AbortSignal.any([controller.signal, AbortSignal.timeout(5000)]);
    void getGiteaBinding({ baseUrl: window.location.origin, redirect: 'error', signal })
      .then(({ data, response }) => {
        if (controller.signal.aborted || response?.status === 404 || response?.status === 401) return;
        setState(response?.status === 200 && data ? data : 'unavailable');
      })
      .catch(() => {
        if (!controller.signal.aborted) setState('unavailable');
      });
    return () => controller.abort();
  }, []);

  useEffect(() => {
    if (hasAccount && window.location.hash === '#gitea-binding') heading.current?.focus();
  }, [hasAccount]);

  if (!state) return null;
  if (state === 'unavailable') return <p className="binding-panel" role="status">暂时无法读取 Gitea 绑定状态。</p>;

  const account = state.binding ?? state.candidate;
  return (
    <section className="binding-panel" aria-labelledby="gitea-binding">
      <h2 id="gitea-binding" ref={heading} tabIndex={-1}>Gitea 账号</h2>
      <p>{state.instance_id}</p>
      {account ? (
        <>
          <p className="binding-account">{account.login} <span>用户 ID {account.user_id}</span></p>
          {state.binding ? <p>已绑定。仓库访问需单独授权。</p> : <p>请确认这是要绑定的账号。</p>}
        </>
      ) : <p>前往 Gitea 验证要绑定的账号。</p>}
      {state.candidate && !state.binding ? (
        <form method="post" action="/api/v1/auth/gitea/confirm">
          <input type="hidden" name="confirmation" value={state.candidate.confirmation} />
          <button type="submit">确认绑定</button>
        </form>
      ) : null}
      {state.binding ? null : (
        <form method="post" action="/api/v1/auth/gitea/start">
          <button type="submit">{state.candidate ? '重新选择账号' : '绑定 Gitea 账号'}</button>
        </form>
      )}
      {state.binding ? <GiteaResource /> : null}
    </section>
  );
}
