import { useCallback, useEffect, useRef, useState } from 'react';
import { listProjectIssues, readProjectIssue, readProjectIssueFilters } from './api/generated';
import type { IssueState, ProjectIssueDetail, ProjectItem } from './api/generated';
import { RepositoryIssueFilters } from './RepositoryIssueFilters';
import type { IssueFilters } from './RepositoryIssueFilters';
import { RepositoryIssueCreation } from './RepositoryIssueCreation';
import { RepositoryIssueEditor } from './RepositoryIssueEditor';
import { RepositoryIssueComments } from './RepositoryIssueComments';
import { accessInvalid, failRead, finishRead, restricted, sessionExpired, startRead, updateDetail } from './issueReadState';
import type { Query, Result } from './issueReadState';

const states = { open: '打开', closed: '已关闭' } as const;

function issueError(status: number, detail: boolean) {
  if (status === 400) return '查询条件无效，请检查关键词和筛选项。';
  if (status === 422) return '筛选条件已失效或分页结果不一致。请重新读取或调整筛选。';
  if (status === 401) return '工作台会话已失效，请重新登录。';
  if (status === 403) return '仓库已失联，或当前 Gitea 账号无权查看 Issue。';
  if (status === 404) return detail ? '此 Issue 已不可用。' : '此项目组件已不可用。';
  if (status === 409) return 'Gitea 授权或仓库位置已变化，请核对后重新读取。';
  return '暂时无法读取 Issue，请检查网络后重试。';
}

export function RepositoryIssues({ projectID, component }: { projectID: string; component: ProjectItem }) {
  const [response, setResponse] = useState(() => startRead(undefined, { state: 'open', page: 1, filters: {} }));
  const [draft, setDraft] = useState<IssueFilters>({});
  const [editorBusy, setEditorBusy] = useState(false);
  const heading = useRef<HTMLHeadingElement>(null);
  const { query } = response;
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
    async function load(): Promise<Result> {
      if (number) {
        const { data, response } = await readProjectIssue({ ...options, path: { ...path, number } });
        return data ? { query, data } : { query, error: response?.status ?? 503 };
      }
      const list = await listProjectIssues({ ...options, path, query: { state, page, ...query.filters } });
      const status = list.response?.status ?? 503;
      if (!list.data && status !== 422 && status !== 400) return { query, error: status };
      const { data: directory, response } = await readProjectIssueFilters({ ...options, path });
      const catalogStatus = response?.status ?? 503;
      if (!directory && accessInvalid(catalogStatus)) {
        return { query, error: catalogStatus };
      }
      if (!list.data) return { query, error: status, options: directory };
      if (directory && directory.repository_id !== list.data.repository.id) return { query, error: 409 };
      const { label_id, assignee_id, milestone_id } = query.filters;
      if ((label_id && !directory?.labels.some(item => item.id === label_id && !item.unavailable)) ||
          (assignee_id && !directory?.assignees.some(item => item.id === assignee_id)) ||
          (milestone_id && !directory?.milestones.some(item => item.id === milestone_id))) {
        return { query, error: directory ? 422 : catalogStatus, options: directory };
      }
      return { query, data: list.data, options: directory };
    }
    void load().catch((): Result => ({ query, error: 503 })).then(result => {
      if (!controller.signal.aborted) setResponse(previous => finishRead(previous, result));
    });
    return () => controller.abort();
  }, [component.id, projectID, query]);

  // A denied detail read invalidates every panel for this query. Write conflicts
  // and missing write receipts have different semantics and stay local.
  const onReadFailure = useCallback((status: number) => {
    setResponse(previous => failRead(previous, query, status) ?? previous);
  }, [query]);

  function onCurrent(current: ProjectIssueDetail) {
    setResponse(previous => updateDetail(previous, query, current));
  }

  function navigate(next: Query, moveFocus = false) {
    if (moveFocus) heading.current?.focus();
    setResponse(previous => startRead(previous, next));
  }

  function applyFilters(filters: IssueFilters, nextState = state) {
    setDraft(filters);
    navigate({ state: nextState, filters, page: 1 }, true);
  }

  const result = 'loading' in response ? null : response;
  const data = result && 'data' in result ? result.data : null;
  const listing = data && 'items' in data ? data : null;
  const issue = data && 'body' in data ? data : null;
  const unavailable = restricted(response);

  useEffect(() => {
    if (unavailable) heading.current?.focus();
  }, [unavailable]);

  if (sessionExpired(response)) {
    return (
      <section className="repository-browser" aria-labelledby="component-issues">
        <h4 id="component-issues" tabIndex={-1} ref={heading}>Issue</h4>
        <p role="alert">{issueError(401, Boolean(number))}</p>
        <a href="/">重新加载工作台</a>
      </section>
    );
  }

  return (
    <section className="repository-browser" aria-labelledby="component-issues">
      <h4 id="component-issues" tabIndex={-1} ref={heading}>
        {number && !unavailable ? `Issue #${number}` : `${component.name}的 Issue`}
      </h4>
      {data ? <p className="repository-name">{data.repository.full_name} · {data.repository.private ? '私有仓库' : '公开仓库'}</p> : null}
      <div className="workbench-controls" role="group" aria-label="Issue 操作">
        {number ? (
          <button type="button" onClick={() => navigate({ ...query, number: undefined }, true)}>返回 Issue 列表</button>
        ) : (Object.keys(states) as IssueState[]).map((value) => (
          <button key={value} type="button" aria-pressed={state === value}
            onClick={() => navigate({ ...query, state: value, page: 1 })}>{states[value]}</button>
        ))}
        <button type="button" disabled={editorBusy} onClick={() => navigate({ ...query })}>重新读取 Issue</button>
      </div>
      {!number && !unavailable && <RepositoryIssueFilters applied={query.filters} draft={draft} setDraft={setDraft}
        options={result?.options} loading={!result} onApply={applyFilters} />}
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
                  <button type="button" onClick={() => navigate({ ...query, number: item.number }, true)}>
                    #{item.number} {item.title}
                  </button>
                </li>
              ))}
            </ul>
          ) : null}
          {page > 1 || listing.has_more ? (
            <div className="workbench-controls" role="group" aria-label="Issue 分页">
              {page > 1 ? <button type="button" onClick={() => navigate({ ...query, page: page - 1 }, true)}>上一页</button> : null}
              {listing.has_more ? <button type="button" onClick={() => navigate({ ...query, page: page + 1 }, true)}>下一页</button> : null}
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
      {number && !unavailable ? <RepositoryIssueEditor key={`edit-${number}`} projectID={projectID} componentID={component.id} number={number}
        issue={issue} onCurrent={onCurrent} onReadFailure={onReadFailure} busy={editorBusy} setBusy={setEditorBusy} /> : null}
      {number && !unavailable ? <RepositoryIssueComments key={`comments-${number}`} projectID={projectID} componentID={component.id}
        number={number} issue={issue} onReadFailure={onReadFailure} /> : null}
      <RepositoryIssueCreation projectID={projectID} componentID={component.id} visible={Boolean(data)}
        showForm={Boolean(listing)} options={result?.options} onReadFailure={onReadFailure}
        openIssue={(number) => navigate({ ...query, number }, true)}
        refreshList={() => applyFilters({}, 'open')} />
    </section>
  );
}
