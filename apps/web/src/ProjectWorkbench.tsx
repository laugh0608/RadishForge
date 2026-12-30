import { useEffect, useRef, useState } from 'react';
import type { FormEvent } from 'react';
import { addProjectComponent, createProject, getProject, listProjects } from './api/generated';
import type { ProjectDetail, ProjectItem, ProjectPage } from './api/generated';
import { RepositoryBrowser } from './RepositoryBrowser';
import { RepositoryIssues } from './RepositoryIssues';
import { RepositoryPulls } from './RepositoryPulls';

type Result<T> = { data: T } | { error: number } | null;

function apiOptions(signal: AbortSignal) {
  return { baseUrl: window.location.origin, redirect: 'error' as const, signal };
}

function projectError(code: number, conflict: string) {
  if (code === 400) return '请检查表单中的名称和仓库地址。';
  if (code === 401) return '工作台会话已失效，请重新登录。';
  if (code === 403) return '当前 Gitea 账号无权访问该仓库。';
  if (code === 404) return '项目已不可用。';
  if (code === 409) return conflict;
  return '暂时无法核实操作结果。请重新检查当前列表。';
}

export function ProjectWorkbench() {
  const [listing, setListing] = useState<Result<ProjectPage>>(null);
  const [after, setAfter] = useState<string>();
  const [listRevision, setListRevision] = useState(0);
  const [selected, setSelected] = useState<string>();
  const [creating, setCreating] = useState(false);
  const [createError, setCreateError] = useState('');
  const pendingCreate = useRef<AbortController | null>(null);

  useEffect(() => {
    const controller = new AbortController();
    const signal = AbortSignal.any([controller.signal, AbortSignal.timeout(10000)]);
    void listProjects({ ...apiOptions(signal), query: { after } })
      .then(({ data, response }) => {
        if (!controller.signal.aborted) setListing(data ? { data } : { error: response?.status ?? 503 });
      })
      .catch(() => {
        if (!controller.signal.aborted) setListing({ error: 503 });
      });
    return () => controller.abort();
  }, [after, listRevision]);

  useEffect(() => () => pendingCreate.current?.abort(), []);

  async function submitProject(event: FormEvent<HTMLFormElement>) {
    event.preventDefault();
    if (pendingCreate.current) return;
    const form = event.currentTarget;
    const name = String(new FormData(form).get('name')).trim();
    const controller = new AbortController();
    pendingCreate.current = controller;
    setCreating(true);
    setCreateError('');
    try {
      const signal = AbortSignal.any([controller.signal, AbortSignal.timeout(10000)]);
      const { data, response } = await createProject({ ...apiOptions(signal), body: { name } });
      if (controller.signal.aborted) return;
      if (data) {
        form.reset();
        setListing(null);
        setSelected(data.id);
        setAfter(undefined);
        setListRevision((value) => value + 1);
      } else {
        setCreateError(projectError(response?.status ?? 503, '项目名称已存在，或账号绑定已变化。'));
      }
    } catch {
      if (!controller.signal.aborted) setCreateError(projectError(503, ''));
    } finally {
      pendingCreate.current = null;
      if (!controller.signal.aborted) setCreating(false);
    }
  }

  if (listing && 'error' in listing && listing.error === 404) return null;
  const content = listing && 'data' in listing ? listing.data : null;
  return (
    <section className="project-panel" aria-labelledby="projects">
      <h2 id="projects">项目</h2>
      {!listing ? <p role="status">正在读取项目。</p> : null}
      {listing && 'error' in listing ? (
        <>
          <p role="status">{projectError(listing.error, '请先确认 Gitea 账号绑定。')}</p>
          <button type="button" onClick={() => setListRevision((value) => value + 1)}>重新读取项目</button>
        </>
      ) : null}
      {content ? (
        <>
          <form className="workbench-form" onSubmit={submitProject}>
            <label>项目名称<input name="name" required maxLength={100} /></label>
            <button type="submit" aria-disabled={creating}>{creating ? '正在创建' : '创建项目'}</button>
          </form>
          {createError ? <p role="alert">{createError}</p> : null}
          {content.items.length === 0 ? <p role="status">当前页没有项目。</p> : (
            <ul className="workbench-list">
              {content.items.map((project) => (
                <li key={project.id}>
                  <button type="button" aria-pressed={selected === project.id} onClick={() => setSelected(project.id)}>{project.name}</button>
                </li>
              ))}
            </ul>
          )}
          {after || content.next_after ? (
            <div className="workbench-controls">
              {after ? <button type="button" onClick={() => { setListing(null); setAfter(undefined); }}>项目首页</button> : null}
              {content.next_after ? <button type="button" onClick={() => { setListing(null); setAfter(content.next_after); }}>更多项目</button> : null}
            </div>
          ) : null}
          {selected ? <SelectedProject key={selected} projectID={selected} /> : null}
        </>
      ) : null}
    </section>
  );
}

function SelectedProject({ projectID }: { projectID: string }) {
  const [detail, setDetail] = useState<Result<ProjectDetail>>(null);
  const [after, setAfter] = useState<string>();
  const [revision, setRevision] = useState(0);
  const [component, setComponent] = useState<ProjectItem>();
  const [adding, setAdding] = useState(false);
  const [addError, setAddError] = useState('');
  const pendingAdd = useRef<AbortController | null>(null);
  const heading = useRef<HTMLHeadingElement>(null);
  const hasFocused = useRef(false);

  useEffect(() => {
    const controller = new AbortController();
    const signal = AbortSignal.any([controller.signal, AbortSignal.timeout(10000)]);
    void getProject({ ...apiOptions(signal), path: { project_id: projectID }, query: { after } })
      .then(({ data, response }) => {
        if (!controller.signal.aborted) setDetail(data ? { data } : { error: response?.status ?? 503 });
      })
      .catch(() => {
        if (!controller.signal.aborted) setDetail({ error: 503 });
      });
    return () => controller.abort();
  }, [after, projectID, revision]);

  useEffect(() => () => pendingAdd.current?.abort(), []);
  useEffect(() => {
    if (!hasFocused.current && heading.current) {
      hasFocused.current = true;
      heading.current.focus();
    }
  }, [detail]);

  async function submitComponent(event: FormEvent<HTMLFormElement>) {
    event.preventDefault();
    if (pendingAdd.current) return;
    const form = event.currentTarget;
    const values = new FormData(form);
    const body = {
      name: String(values.get('name')).trim(),
      owner: String(values.get('owner')).trim(),
      repo: String(values.get('repo')).trim(),
    };
    const controller = new AbortController();
    pendingAdd.current = controller;
    setAdding(true);
    setAddError('');
    try {
      const signal = AbortSignal.any([controller.signal, AbortSignal.timeout(45000)]);
      const { data, response } = await addProjectComponent({
        ...apiOptions(signal), path: { project_id: projectID }, body,
      });
      if (controller.signal.aborted) return;
      if (data) {
        form.reset();
        setComponent(data);
        setAfter(undefined);
        setRevision((value) => value + 1);
      } else {
        setAddError(projectError(response?.status ?? 503, '组件名已存在或只读授权不可用。'));
      }
    } catch {
      if (!controller.signal.aborted) setAddError(projectError(503, ''));
    } finally {
      pendingAdd.current = null;
      if (!controller.signal.aborted) setAdding(false);
    }
  }

  if (!detail) return <p role="status">正在读取项目详情。</p>;
  if ('error' in detail) {
    return (
      <div className="project-detail">
        <p role="status">{projectError(detail.error, '当前账号绑定不可用。')}</p>
        <button type="button" onClick={() => { setDetail(null); setRevision((value) => value + 1); }}>重新读取项目详情</button>
      </div>
    );
  }

  const { project, components } = detail.data;
  return (
    <div className="project-detail">
      <h3 ref={heading} tabIndex={-1}>{project.name}</h3>
      <form className="workbench-form" onSubmit={submitComponent}>
        <label>组件名称<input name="name" required maxLength={100} /></label>
        <label>Gitea 所有者<input name="owner" required maxLength={100} /></label>
        <label>Gitea 仓库名<input name="repo" required maxLength={100} /></label>
        <button type="submit" aria-disabled={adding}>{adding ? '正在核对仓库' : '添加组件'}</button>
      </form>
      {addError ? <p role="alert">{addError}</p> : null}
      {components.items.length === 0 ? <p role="status">当前页没有组件。</p> : (
        <ul className="workbench-list">
          {components.items.map((item) => (
            <li key={item.id}>
              <button type="button" aria-pressed={component?.id === item.id} onClick={() => setComponent(item)}>{item.name}</button>
            </li>
          ))}
        </ul>
      )}
      {after || components.next_after ? (
        <div className="workbench-controls">
          {after ? <button type="button" onClick={() => setAfter(undefined)}>组件首页</button> : null}
          {components.next_after ? <button type="button" onClick={() => setAfter(components.next_after)}>更多组件</button> : null}
        </div>
      ) : null}
      {component ? <ComponentWorkspace key={component.id} projectID={projectID} component={component} /> : null}
    </div>
  );
}

function ComponentWorkspace({ projectID, component }: { projectID: string; component: ProjectItem }) {
  const [view, setView] = useState<'code' | 'issues' | 'pulls'>('code');
  return (
    <>
      <div className="workbench-controls" role="group" aria-label="组件视图">
        <button type="button" aria-pressed={view === 'code'} onClick={() => setView('code')}>代码</button>
        <button type="button" aria-pressed={view === 'issues'} onClick={() => setView('issues')}>Issue</button>
        <button type="button" aria-pressed={view === 'pulls'} onClick={() => setView('pulls')}>PR</button>
      </div>
      {view === 'code' && <RepositoryBrowser projectID={projectID} component={component} />}
      {view === 'issues' && <RepositoryIssues projectID={projectID} component={component} />}
      {view === 'pulls' && <RepositoryPulls projectID={projectID} component={component} />}
    </>
  );
}
