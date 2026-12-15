import { useEffect, useState } from 'react';
import { readProjectRepository } from './api/generated';
import type { ProjectItem, ProjectRepositoryCode } from './api/generated';

const views = {
  files: '文件',
  branches: '分支',
  tags: 'Tag',
  commits: '提交',
} as const;

type View = keyof typeof views;
type Query = { view: View; path: string; ref: string; page: number };
type Result = { data: ProjectRepositoryCode } | { error: number };

const initialQuery: Query = { view: 'files', path: '', ref: '', page: 1 };

function codeError(code: number) {
  if (code === 401) return '工作台会话已失效，请重新登录。';
  if (code === 403) return '仓库已失联，或当前 Gitea 账号无权读取。';
  if (code === 404) return '当前路径、修订或组件不可用。';
  if (code === 409) return '授权或仓库位置发生变化，请重新检查。';
  return '暂时无法确认仓库状态。';
}

export function RepositoryBrowser({ projectID, component }: { projectID: string; component: ProjectItem }) {
  const [query, setQuery] = useState<Query>(initialQuery);
  const [result, setResult] = useState<Result | null>(null);
  const [recheck, setRecheck] = useState(0);

  useEffect(() => {
    const controller = new AbortController();
    const signal = AbortSignal.any([controller.signal, AbortSignal.timeout(45000)]);
    const ref = query.view === 'files' || query.view === 'commits' ? query.ref || undefined : undefined;
    void readProjectRepository({
      baseUrl: window.location.origin, redirect: 'error', signal,
      path: { project_id: projectID, component_id: component.id },
      query: { view: query.view, path: query.path || undefined, ref, page: query.page },
    }).then(({ data, response }) => {
      if (!controller.signal.aborted) setResult(data ? { data } : { error: response?.status ?? 503 });
    }).catch(() => {
      if (!controller.signal.aborted) setResult({ error: 503 });
    });
    return () => controller.abort();
  }, [component.id, projectID, query, recheck]);

  function navigate(next: Query) {
    setResult(null);
    setQuery(next);
  }

  const data = result && 'data' in result ? result.data : null;
  const parent = query.path.split('/').slice(0, -1).join('/');
  return (
    <section className="repository-browser" aria-labelledby="component-repository">
      <h4 id="component-repository">{component.name}的仓库</h4>
      {data ? (
        <p className="repository-name">
          {data.repository.full_name} · {data.repository.private ? '私有仓库' : '公开仓库'}
          {data.repository.default_branch ? <> · 默认分支 {data.repository.default_branch}</> : null}
          {data.repository.pulls_url ? <> · <a href={data.repository.pulls_url} target="_blank" rel="noreferrer">在 Gitea 查看 PR</a></> : null}
        </p>
      ) : null}
      <div className="workbench-controls" role="group" aria-label="仓库视图">
        {(Object.keys(views) as View[]).map((view) => (
          <button key={view} type="button" aria-pressed={view === query.view}
            onClick={() => navigate({ ...query, view, path: '', page: 1 })}>{views[view]}</button>
        ))}
        <button type="button" onClick={() => { setResult(null); setRecheck((value) => value + 1); }}>重新检查仓库</button>
      </div>
      {query.ref ? (
        <div className="revision-selection">
          <span>修订 <code>{query.ref}</code></span>
          <button type="button" onClick={() => navigate({ ...initialQuery, view: query.view })}>回到默认分支</button>
        </div>
      ) : null}
      {query.path ? (
        <div className="revision-selection">
          <span>{query.path}</span>
          <button type="button" onClick={() => navigate({ ...query, path: parent })}>返回上级</button>
        </div>
      ) : null}
      {!result ? <p role="status">正在核实权限并读取仓库。</p> : null}
      {result && 'error' in result ? <p role="status">{codeError(result.error)}</p> : null}
      {data && query.view === 'files' ? (
        <>
          {data.file ? (
            data.file.preview === 'text' ? <pre className="source-preview" tabIndex={0} aria-label={data.file.path}>{data.file.text}</pre>
              : <p role="status">{data.file.preview === 'too_large' ? '文件超过文本预览上限。' : '此文件类型无法在工作台预览。'}</p>
          ) : data.entries?.length ? (
            <ul className="workbench-list">
              {data.entries.map((entry) => (
                <li key={entry.path}>
                  {entry.type === 'dir' || entry.type === 'file' ? (
                    <button type="button" onClick={() => navigate({ ...query, path: entry.path })}>
                      {entry.path.split('/').at(-1)}{entry.type === 'dir' ? '/' : ''}
                    </button>
                  ) : <span>{entry.path.split('/').at(-1)}</span>}
                </li>
              ))}
            </ul>
          ) : <p role="status">此目录没有文件。</p>}
        </>
      ) : null}
      {data && query.view !== 'files' ? (
        <>
          {data.revisions?.length ? (
            <ul className="workbench-list">
              {data.revisions.map(({ sha, label }) => (
                <li key={query.view === 'commits' ? sha : label}>
                  <button type="button" onClick={() => navigate({ ...initialQuery, ref: sha })}>
                    {label || '查看修订'} <code>{sha.slice(0, 12)}</code>
                  </button>
                </li>
              ))}
            </ul>
          ) : <p role="status">本页没有{views[query.view]}。</p>}
          {query.page > 1 || data.has_more ? (
            <div className="workbench-controls">
              {query.page > 1 ? <button type="button" onClick={() => navigate({ ...query, page: query.page - 1 })}>上一页</button> : null}
              {data.has_more ? <button type="button" onClick={() => navigate({ ...query, page: query.page + 1 })}>下一页</button> : null}
            </div>
          ) : null}
        </>
      ) : null}
    </section>
  );
}
