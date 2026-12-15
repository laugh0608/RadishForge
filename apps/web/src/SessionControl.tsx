import { useEffect, useState } from 'react';
import { getSession } from './api/generated';

type SessionState = 'hidden' | 'sign-in' | 'signed-in' | 'unknown';

export function useSessionState() {
  const [session, setSession] = useState<SessionState>('hidden');

  useEffect(() => {
    const controller = new AbortController();
    const signal = AbortSignal.any([controller.signal, AbortSignal.timeout(5000)]);
    void getSession({ baseUrl: window.location.origin, redirect: 'error', signal })
      .then(({ data, response }) => {
        if (controller.signal.aborted) return;
        if (response?.status !== 200 || typeof data?.login_enabled !== 'boolean' || typeof data.authenticated !== 'boolean') {
          setSession('unknown');
        } else if (data.login_enabled) {
          setSession(data.authenticated ? 'signed-in' : 'sign-in');
        }
      })
      .catch(() => {
        if (!controller.signal.aborted) setSession('unknown');
      });
    return () => controller.abort();
  }, []);

  return session;
}

export function SessionControl({ session }: { session: SessionState }) {
  if (session === 'hidden') return null;
  if (session === 'unknown') return <span className="session-control" role="status">登录状态无法确认</span>;

  const signedIn = session === 'signed-in';
  return (
    <form className="session-control" method="post" action={signedIn ? '/api/v1/auth/logout' : '/api/v1/auth/login'}>
      <button type="submit">{signedIn ? '退出工作台' : '登录工作台'}</button>
    </form>
  );
}
