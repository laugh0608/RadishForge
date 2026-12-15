import { useEffect, useRef, useState } from 'react';
import { listProjectIssues, readProjectIssue } from './api/generated';
import type { IssueState, ProjectIssueDetail, ProjectIssuePage, ProjectItem } from './api/generated';
import { RepositoryIssueCreation } from './RepositoryIssueCreation';
import { RepositoryIssueEditor } from './RepositoryIssueEditor';
import { RepositoryIssueComments } from './RepositoryIssueComments';

type Query = { state: IssueState; page: number; number?: string };
type Result = { query: Query } & ({ data: ProjectIssuePage | ProjectIssueDetail } | { error: number });

const states = { open: '打开', closed: '已关闭' } as const;

function issueError(status: number, detail: boolean) {
  if (status === 401) return '工作台会话已失效，请重新登录。';
  if (status === 403) return '仓库已失联，或当前 Gitea 账号无权查看 Issue。';
  if (status === 404) return detail ? '此 Issue 已不可用。' : '此项目组件已不可用。';
  if (status === 409) return 'Gitea 授权或仓库位置已变化，请核对后重新读取。';
  return '暂时无法读取 Issue，请检查网络后重试。';
}

export function RepositoryIssues({ projectID, component }: { projectID: string; component: ProjectItem }) {
  const [query, setQuery] = useState<Query>({ state: 'open', page: 1 });
  const [response, setResponse] = useState<Result>();
  const heading = useRef<HTMLHeadingElement>(null);
  const { state, page, number } = query;

  useEffect(() => {
    const controller = new AbortController();
    const { state, page, number } = query;
    const options = {
      baseUrl: window.location.origin,
      redirect: 'error' as const,
      signal: AbortSignal.any([controller.signal, AbortSignal.timeout(45000)]),
    };
    const path = { project_id: projectID, component_id: component.id };
    const request = number
      ? readProjectIssue({ ...options, path: { ...path, number } })
      : listProjectIssues({ ...options, path, query: { state, page } });
    void request.then(({ data, response }) => {
      if (!controller.signal.aborted) setResponse(data ? { query, data } : { query, error: response?.status ?? 503 });
    }).catch(() => {
      if (!controller.signal.aborted) setResponse({ query, error: 503 });
    });
    return () => controller.abort();
  }, [component.id, projectID, query]);

  function navigate(next: Query, moveFocus = false) {
    if (moveFocus) heading.current?.focus();
    setQuery(next);
  }

  const result = response?.query === query ? response : null;
  const data = result && 'data' in result ? result.data : null;
  const listing = data && 'items' in data ? data : null;
  const issue = data && 'body' in data ? data : null;
  return (
    <section className="repository-browser" aria-labelledby="component-issues">
      <h4 id="component-issues" tabIndex={-1} ref={heading}>
        {number ? `Issue #${number}` : `${component.name}的 Issue`}
      </h4>
      {data ? <p className="repository-name">{data.repository.full_name} · {data.repository.private ? '私有仓库' : '公开仓库'}</p> : null}
      <div className="workbench-controls" role="group" aria-label="Issue 操作">
        {number ? (
          <button type="button" onClick={() => navigate({ state, page }, true)}>返回 Issue 列表</button>
        ) : (Object.keys(states) as IssueState[]).map((value) => (
          <button key={value} type="button" aria-pressed={state === value}
            onClick={() => navigate({ state: value, page: 1 })}>{states[value]}</button>
        ))}
        <button type="button" onClick={() => navigate({ ...query })}>重新读取 Issue</button>
      </div>
      <p role="status">
        {!result ? '正在核实权限并读取 Issue。'
          : 'error' in result ? issueError(result.error, Boolean(number))
          : listing ? (listing.items.length ? `第 ${page} 页` : `第 ${page} 页没有${states[state]}的 Issue。`)
          : '已读取 Issue 详情。'}
      </p>
      {listing ? (
        <>
          {listing.items.length ? (
            <ul className="workbench-list">
              {listing.items.map((item) => (
                <li key={item.number}>
                  <button type="button" onClick={() => navigate({ state, page, number: item.number }, true)}>
                    #{item.number} {item.title}
                  </button>
                </li>
              ))}
            </ul>
          ) : null}
          {page > 1 || listing.has_more ? (
            <div className="workbench-controls" role="group" aria-label="Issue 分页">
              {page > 1 ? <button type="button" onClick={() => navigate({ state, page: page - 1 }, true)}>上一页</button> : null}
              {listing.has_more ? <button type="button" onClick={() => navigate({ state, page: page + 1 }, true)}>下一页</button> : null}
            </div>
          ) : null}
        </>
      ) : null}
      {issue ? (
        <article aria-labelledby="issue-title">
          <h5 id="issue-title" className="issue-title">{issue.title}</h5>
          <p>{states[issue.state]}</p>
          {issue.body ? <div className="issue-body">{issue.body}</div> : <p>此 Issue 没有正文。</p>}
        </article>
      ) : null}
      {number ? <RepositoryIssueEditor key={`edit-${number}`} projectID={projectID} componentID={component.id} number={number}
        issue={issue} onCurrent={(current) => setResponse({ query, data: current })} /> : null}
      {number ? <RepositoryIssueComments key={`comments-${number}`} projectID={projectID} componentID={component.id} number={number} issue={issue} /> : null}
      <RepositoryIssueCreation projectID={projectID} componentID={component.id} showForm={Boolean(listing)}
        openIssue={(number) => navigate({ state: 'open', page: 1, number }, true)}
        refreshList={() => navigate({ state: 'open', page: 1 }, true)} />
    </section>
  );
}
