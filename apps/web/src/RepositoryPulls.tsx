import { useEffect, useRef, useState } from 'react';
import { listProjectPulls } from './api/generated';
import type { ProjectItem } from './api/generated';
import { finishPullRead } from './pullReadState';
import type { PullRead, PullResult } from './pullReadState';

const states = { open: '打开', closed: '已关闭', merged: '已合并' };

function pullError(status: number) {
  if (status === 401) return '工作台会话已失效，请重新登录。';
  if (status === 403) return '仓库不可用、未启用 PR，或当前 Gitea 账号无权读取 PR。';
  if (status === 404) return '此项目组件已不可用。';
  if (status === 409) return '授权不可用，或仓库位置、PR 列表发生变化，请重新检查。';
  return '暂时无法读取 PR，请稍后重试。';
}

export function RepositoryPulls({ projectID, component }: { projectID: string; component: ProjectItem }) {
  const [read, setRead] = useState<PullRead>({ page: 1 });
  const heading = useRef<HTMLHeadingElement>(null);

  useEffect(() => {
    if (read.result) return;
    const controller = new AbortController();
    function finish(result: PullResult) {
      if (!controller.signal.aborted) setRead(current => finishPullRead(current, read, result));
    }
    void listProjectPulls({
      baseUrl: window.location.origin, redirect: 'error',
      signal: AbortSignal.any([controller.signal, AbortSignal.timeout(45000)]),
      path: { project_id: projectID, component_id: component.id },
      query: { page: read.page },
    }).then(({ data, response }) => {
      finish(data ? { data } : { error: response?.status ?? 503 });
    }).catch(() => finish({ error: 503 }));
    return () => controller.abort();
  }, [component.id, projectID, read]);

  function changePage(page: number) {
    heading.current?.focus();
    setRead({ page });
  }

  const { page, result } = read;
  const data = result && 'data' in result ? result.data : null;
  return (
    <section className="repository-browser repository-pulls" aria-labelledby="component-pulls">
      <h4 id="component-pulls" tabIndex={-1} ref={heading}>{component.name}的 PR</h4>
      <div className="workbench-controls">
        <button type="button" onClick={() => setRead({ page })}>重新检查 PR</button>
      </div>
      <p role="status">
        {!result ? '正在核实权限并读取 PR。' : 'error' in result ? pullError(result.error) : (
          <>
            <span className="repository-name">{result.data.repository.full_name} · 第 {page} 页</span>
            {' · '}<span>{result.data.items.length ? '选择标题，在新窗口查看 Gitea 原文。' : '当前页没有 PR。'}</span>
          </>
        )}
      </p>
      {data && data.items.length > 0 && (
        <ul className="workbench-list pull-list">
          {data.items.map(item => (
            <li key={item.number}>
              <span className="status-label" data-state={item.state}>{states[item.state]}</span>
              <a href={item.url} target="_blank" rel="noreferrer">#{item.number} <bdi>{item.title}</bdi></a>
            </li>
          ))}
        </ul>
      )}
      {data && (page > 1 || data.has_more) && (
        <div className="workbench-controls" role="group" aria-label="PR 分页">
          {page > 1 && <button type="button" onClick={() => changePage(page - 1)}>上一页</button>}
          {data.has_more && <button type="button" onClick={() => changePage(page + 1)}>下一页</button>}
        </div>
      )}
    </section>
  );
}
