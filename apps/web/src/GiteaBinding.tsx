import { useEffect, useRef, useState } from 'react';
import { getGiteaBinding } from './api/generated';
import type { GetGiteaBindingResponse } from './api/generated';
import { GiteaResource } from './GiteaResource';
import { GiteaIssueWrite } from './GiteaIssueWrite';

type BindingState = GetGiteaBindingResponse | 'unavailable' | null;

export function GiteaBinding() {
  const [state, setState] = useState<BindingState>(null);
  const [reviewingUnbind, setReviewingUnbind] = useState(false);
  const heading = useRef<HTMLHeadingElement>(null);
  const unbindButton = useRef<HTMLButtonElement>(null);
  const cancelUnbind = useRef<HTMLButtonElement>(null);
  const hasAccount = state !== null && state !== 'unavailable' && Boolean(state.binding ?? state.candidate);
  const justUnbound = state !== null && state !== 'unavailable' && !hasAccount && window.location.hash === '#gitea-unbound';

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
    if (justUnbound || (hasAccount && window.location.hash === '#gitea-binding')) heading.current?.focus();
  }, [hasAccount, justUnbound]);

  useEffect(() => {
    if (reviewingUnbind) cancelUnbind.current?.focus();
  }, [reviewingUnbind]);

  if (!state) return null;
  if (state === 'unavailable') return <p className="binding-panel" role="status">暂时无法读取 Gitea 绑定状态。</p>;

  const account = state.binding ?? state.candidate;
  return (
    <section className="binding-panel" aria-labelledby="gitea-binding">
      <h2 id="gitea-binding" ref={heading} tabIndex={-1}>Gitea 账号</h2>
      {justUnbound ? <p role="status">已解除 Gitea 绑定并清除工作台的资源授权。</p> : null}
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
      {state.binding ? <><GiteaResource /><GiteaIssueWrite /></> : null}
      {state.binding && state.binding_id ? (
        <>
          <button ref={unbindButton} type="button" aria-expanded={reviewingUnbind} aria-controls="gitea-unbind-review"
            hidden={reviewingUnbind} onClick={() => setReviewingUnbind(true)}>解除 Gitea 绑定</button>
          <section id="gitea-unbind-review" aria-label="解除 Gitea 绑定" hidden={!reviewingUnbind}>
            <p>解绑后，工作台会清除该账号的本地资源授权和凭据。项目及组件关联会保留。Gitea 上的授权状态仍未知。</p>
            <form method="post" action="/api/v1/auth/gitea/unbind">
              <input type="hidden" name="binding_id" value={state.binding_id} />
              <button ref={cancelUnbind} type="button" onClick={() => {
                setReviewingUnbind(false);
                requestAnimationFrame(() => unbindButton.current?.focus());
              }}>取消</button>
              <button type="submit">确认解除绑定</button>
            </form>
          </section>
        </>
      ) : null}
    </section>
  );
}
