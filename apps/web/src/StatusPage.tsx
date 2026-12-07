import { useEffect, useState } from 'react';
import { SessionControl, useSessionState } from './SessionControl';
import { GiteaBinding } from './GiteaBinding';
import { ProjectWorkbench } from './ProjectWorkbench';
import { checkAPI, checkDatabase } from './api/status';
import type { APIStatus, DatabaseStatus } from './api/status';

type StatusSnapshot = {
  api: APIStatus;
  database: DatabaseStatus;
  checkedAt: Date;
};

const apiText = {
  healthy: '正常接收请求。',
  unknown: '未收到有效的 API 响应。',
};

const databaseText = {
  healthy: '连接正常，迁移记录已核对。',
  unavailable: '请检查连接配置或迁移状态。',
  unknown: '未能确认数据库状态。',
};

const statusText = {
  checking: '检查中',
  healthy: '正常',
  unavailable: '未就绪',
  unknown: '无法确认',
};

const timeFormat = new Intl.DateTimeFormat('zh-CN', { timeStyle: 'medium' });

export function StatusPage() {
  const session = useSessionState();
  const [request, setRequest] = useState(0);
  const [snapshot, setSnapshot] = useState<StatusSnapshot | null>(null);

  useEffect(() => {
    const controller = new AbortController();
    const signal = AbortSignal.any([controller.signal, AbortSignal.timeout(5000)]);
    void Promise.all([checkAPI(signal), checkDatabase(signal)]).then(([api, database]) => {
      if (!controller.signal.aborted) setSnapshot({ api, database, checkedAt: new Date() });
    });
    return () => controller.abort();
  }, [request]);

  const checking = snapshot === null;
  const rows = [
    {
      name: 'API 服务',
      status: snapshot?.api ?? 'checking',
      description: snapshot ? apiText[snapshot.api] : '正在检查服务响应。',
    },
    {
      name: 'PostgreSQL 数据库',
      status: snapshot?.database ?? 'checking',
      description: snapshot ? databaseText[snapshot.database] : '正在检查连接和迁移记录。',
    },
  ] as const;

  function refresh() {
    if (checking) return;
    setSnapshot(null);
    setRequest((previous) => previous + 1);
  }

  return (
    <>
      <header className="topbar">
        <div className="layout brand">
          <span className="brand-mark" aria-hidden="true">RF</span>
          <span>RadishForge</span>
          <span className="brand-section">工作台</span>
          <SessionControl session={session} />
        </div>
      </header>
      <main className="layout content" aria-labelledby="status-title">
        <div className="page-heading">
          <div>
            <h1 id="status-title">运行状态</h1>
            <p>检查 RadishForge 的 API 和自有数据库。</p>
          </div>
          <button type="button" onClick={refresh} aria-disabled={checking}>
            重新检查
          </button>
        </div>

        <section className="status-panel" aria-label="服务检查" aria-live="polite" aria-busy={checking}>
          <ul className="status-list">
            {rows.map(({ name, status, description }) => (
              <li key={name} className="status-row">
                <div>
                  <h2>{name}</h2>
                  <p>{description}</p>
                </div>
                <span className="status-label" data-status={status}>{statusText[status]}</span>
              </li>
            ))}
          </ul>
          <div className="check-time">
            {snapshot ? (
              <>上次检查 <time dateTime={snapshot.checkedAt.toISOString()}>{timeFormat.format(snapshot.checkedAt)}</time></>
            ) : '正在检查'}
          </div>
        </section>
        {session === 'signed-in' ? <><GiteaBinding /><ProjectWorkbench /></> : null}
      </main>
    </>
  );
}
