import { useCallback, useEffect, useRef, useState } from 'react';
import { changeProjectIssueAssignee, changeProjectIssueLabel, readProjectIssueAssignees, readProjectIssueLabels } from './api/generated';
import type { IssueAssigneeResult, IssueLabelResult, ProjectIssueAssignees, ProjectIssueLabels } from './api/generated';
import { issueWriteOptions } from './useIssueWriteReceipt';

type View = ProjectIssueLabels | ProjectIssueAssignees;
type ChangeResult = IssueLabelResult | IssueAssigneeResult;

function choices(view: View) {
  if ('labels' in view) return view.labels;
  return view.assignees.map(user => ({
    id: user.id, name: user.login, selected: user.assigned, available: user.available,
  }));
}

type Props = {
  kind: 'labels' | 'assignees';
  projectID: string;
  componentID: string;
  number: string;
  issueID: string;
  repositoryID: string;
  mayEdit: boolean;
};

function outcome(result: ChangeResult, adding: boolean, title: string) {
  switch (result.status) {
    case 'saved': return (adding ? '已添加' : '已移除') + title + '，与 Gitea 核对一致。';
    case 'unchanged': return title + '已处于目标状态，未重复提交。';
    case 'observed': return '当前' + title + '与目标一致，无法确定是否由本次操作更改。';
    case 'conflict':
      if (result.reason === 'edit_in_progress') return '另一笔修改正在处理，请稍后重新核对。';
      if (result.reason === 'label_unavailable') return '标签已失效或不属于当前仓库，未提交。';
      if (result.reason === 'assignee_unavailable') return '该用户已不在可分配名单中，未提交。';
      return title + '与预期不一致，请重新核对后再操作。';
    case 'rejected': return 'Gitea 拒绝了本次操作，请核对仓库权限。';
    case 'unconfirmed': return '操作结果待确认，请重新核对' + title + '。';
  }
}

function isResult(value: unknown): value is ChangeResult {
  return typeof value === 'object' && value !== null && 'status' in value &&
    ['saved', 'unchanged', 'observed', 'conflict', 'rejected', 'unconfirmed'].includes(String(value.status));
}

export function RepositoryIssueSelection({ kind, projectID, componentID, number, repositoryID, issueID, mayEdit }: Props) {
  const people = kind === 'assignees';
  const title = people ? '负责人' : '标签';
  const [view, setView] = useState<View>();
  const [choice, setChoice] = useState('');
  const [message, setMessage] = useState('');
  const [busy, setBusy] = useState(true);
  const [review, setReview] = useState(false);
  const pending = useRef<AbortController | null>(null);
  const refresh = useRef<HTMLButtonElement>(null);

  const load = useCallback(async (manual: boolean) => {
    if (pending.current) return;
    const controller = new AbortController();
    pending.current = controller;
    setBusy(true);
    setView(undefined);
    try {
      const read = people ? readProjectIssueAssignees : readProjectIssueLabels;
      const { data, response } = await read({
        ...issueWriteOptions(controller.signal), path: { project_id: projectID, component_id: componentID, number },
      });
      if (controller.signal.aborted) return;
      if (!data || data.issue_id !== issueID || data.repository_id !== repositoryID) {
        setMessage(data || [401, 403, 404, 409].includes(response?.status ?? 0)
          ? 'Issue 已变化或当前账号没有读取权限。' : '暂时无法核对完整' + title + '，请稍后重新读取。');
        return;
      }
      setView(data);
      setChoice(previous => choices(data).some(item => item.available && item.id === previous) ? previous : '');
      setReview(false);
      setMessage(manual ? '已重新读取 Gitea ' + title + '，未提交修改。' : '');
    } catch {
      if (!controller.signal.aborted) setMessage('暂时无法读取' + title + '，请检查网络。');
    } finally {
      if (pending.current === controller) pending.current = null;
      if (!controller.signal.aborted) setBusy(false);
    }
  }, [projectID, componentID, number, issueID, repositoryID, people, title]);

  useEffect(() => {
    void load(false);
    return () => {
      pending.current?.abort();
      pending.current = null;
    };
  }, [load]);

  const items = view ? choices(view) : [];
  const selected = items.filter(item => item.selected);
  const available = items.filter(item => item.available);
  const target = available.find(item => item.id === choice);

  async function submit() {
    if (!view || !target || review || !mayEdit || pending.current) return;
    const controller = new AbortController();
    pending.current = controller;
    setBusy(true);
    try {
      const options = issueWriteOptions(controller.signal);
      const path = { project_id: projectID, component_id: componentID, number };
      const snapshot = { issue_id: issueID, revision: view.revision };
      const { data, response, error } = people
        ? await changeProjectIssueAssignee({
            ...options, path: { ...path, user_id: target.id }, body: { ...snapshot, assigned: !target.selected },
          })
        : await changeProjectIssueLabel({
            ...options, path: { ...path, label_id: target.id }, body: { ...snapshot, selected: !target.selected },
          });
      if (controller.signal.aborted) return;
      const result = data ?? (isResult(error) ? error : undefined);
      const current = result?.current;
      const verified = current?.issue_id === issueID && current.repository_id === repositoryID;
      setView(verified ? current : undefined);
      if (result && (!current || verified)) {
        setMessage(outcome(result, !target.selected, title));
      } else {
        setMessage([401, 403, 404, 409].includes(response?.status ?? 0)
          ? 'Issue 或授权已变化，请重新核对。' : '操作结果待确认，请重新核对' + title + '。');
      }
      const mustRead = !verified || result?.status === 'unconfirmed' || result?.status === 'conflict';
      setReview(mustRead);
      if (mustRead) refresh.current?.focus();
    } catch {
      if (!controller.signal.aborted) {
        setView(undefined);
        setReview(true);
        setMessage('操作结果待确认，请重新核对' + title + '。');
        refresh.current?.focus();
      }
    } finally {
      if (pending.current === controller) pending.current = null;
      if (!controller.signal.aborted) setBusy(false);
    }
  }

  return (
    <section className="issue-selection" aria-label={'Issue ' + title}>
      <h5 className="issue-title">{title}</h5>
      {view && (selected.length ? (
        <ul aria-label={people ? '当前负责人' : '已选标签'}>
          {selected.map(item => <li key={item.id}>{item.name}{!item.available && '（目录外，只读）'}</li>)}
        </ul>
      ) : <p>{people ? '尚未指定负责人。' : '尚未添加标签。'}</p>)}
      {view && !available.length && <p>{people ? '当前仓库没有可分配用户。' : '当前仓库没有可用标签。'}</p>}
      <div className="workbench-controls">
        {available.length > 0 ? (
          <>
            <label>{people ? '可分配用户' : '仓库标签'}
              <select value={target?.id ?? ''} disabled={busy || review} onChange={event => {
                setChoice(event.target.value);
                setMessage('');
              }}>
                <option value="">{people ? '选择一名用户' : '选择一个标签'}</option>
                {available.map(item => <option key={item.id} value={item.id}>{item.selected ? '已选 · ' : ''}{item.name}</option>)}
              </select>
            </label>
            {mayEdit ? (
              <button type="button" disabled={!target || review} aria-disabled={busy} onClick={() => void submit()}>
                {target?.selected ? '移除' : '添加'}{title}
              </button>
            ) : null}
          </>
        ) : null}
        <button type="button" ref={refresh} aria-disabled={busy} onClick={() => void load(true)}>
          {review ? '重新核对' : '刷新'}{title}
        </button>
      </div>
      {view && !mayEdit && <p>当前为只读。更改{title}需要独立的 Issue 写授权。</p>}
      {target && <p>当前选择 · {target.name}</p>}
      <p role="status">{busy ? '正在与 Gitea 核对' + title + '。' : message}</p>
    </section>
  );
}
