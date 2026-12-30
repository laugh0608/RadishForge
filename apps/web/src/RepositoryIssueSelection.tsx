import { useCallback, useEffect, useRef, useState } from 'react';
import {
  changeProjectIssueAssignee, changeProjectIssueLabel, changeProjectIssueMilestone,
  readProjectIssueAssignees, readProjectIssueLabels, readProjectIssueMilestones,
} from './api/generated';
import type {
  IssueAssigneeResult, IssueLabelResult, IssueMilestoneResult, ProjectIssueAssignees, ProjectIssueLabels, ProjectIssueMilestones,
} from './api/generated';
import { issueWriteOptions } from './useIssueWriteReceipt';
import { issueLabelDisplay } from './issueLabelDisplay';

type View = ProjectIssueLabels | ProjectIssueAssignees | ProjectIssueMilestones;
type ChangeResult = IssueLabelResult | IssueAssigneeResult | IssueMilestoneResult;

const directories = {
  labels: {
    read: readProjectIssueLabels, title: '标签', field: '仓库标签', prompt: '选择一个标签',
    current: '已选标签', unset: '尚未添加标签。', empty: '当前仓库没有可用标签。',
  },
  assignees: {
    read: readProjectIssueAssignees, title: '负责人', field: '可分配用户', prompt: '选择一名用户',
    current: '当前负责人', unset: '尚未指定负责人。', empty: '当前仓库没有可分配用户。',
  },
  milestones: {
    read: readProjectIssueMilestones, title: '里程碑', field: '仓库里程碑', prompt: '选择一个里程碑',
    current: '当前里程碑', unset: '尚未设置里程碑。', empty: '当前仓库没有里程碑。',
  },
};

function choices(view: View) {
  if ('milestones' in view) {
    const items = view.milestones.map(item => ({
      id: item.id, name: item.title + (item.state === 'closed' ? '（已关闭）' : ''),
      selected: view.milestone_id === item.id, available: true,
    }));
    if (view.milestone_id !== null) items.push({ id: 'clear', name: '清空里程碑', selected: false, available: true });
    return items;
  }
  if ('labels' in view) return view.labels;
  return view.assignees.map(user => ({
    id: user.id, name: user.login, selected: user.assigned, available: user.available,
  }));
}

type Props = {
  kind: keyof typeof directories;
  projectID: string;
  componentID: string;
  number: string;
  issueID: string;
  repositoryID: string;
  mayEdit: boolean;
  onReadFailure: (status: number) => void;
};

function milestoneRemoved(data: View, previous: string | null) {
  return 'milestones' in data && previous !== null && !data.milestones.some(item => item.id === previous);
}

function outcome(result: ChangeResult, action: string, title: string, targetID: string) {
  switch (result.status) {
    case 'saved': return '已' + action + title + '，与 Gitea 核对一致。';
    case 'unchanged': return title + '已处于目标状态，未重复提交。';
    case 'observed': return '当前' + title + '与目标一致，无法确定是否由本次操作更改。';
    case 'conflict':
      if (result.reason === 'edit_in_progress') return '另一笔修改正在处理，请稍后重新核对。';
      if (result.reason === 'milestone_unavailable') return '里程碑已删除或不属于当前仓库，未提交。';
      if (result.reason === 'label_unavailable') {
        const current = result.current;
        return current && 'labels' in current && current.labels.some(item => item.id === targetID && item.available)
          ? '添加此互斥标签会移除已选标签，未提交。请在 Gitea 核对。'
          : '标签已失效或不属于当前仓库，未提交。';
      }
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

export function RepositoryIssueSelection({ kind, projectID, componentID, number, repositoryID, issueID, mayEdit, onReadFailure }: Props) {
  const { read, title, field, prompt, current, unset, empty } = directories[kind];
  const single = kind === 'milestones';
  const previousMilestone = useRef<string | null>(null);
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
      const { data, response } = await read({
        ...issueWriteOptions(controller.signal), path: { project_id: projectID, component_id: componentID, number },
      });
      if (controller.signal.aborted) return;
      if (!data || data.issue_id !== issueID || data.repository_id !== repositoryID) {
        onReadFailure(data ? 409 : response?.status ?? 503);
        setMessage('暂时无法核对完整' + title + '，请稍后重新读取。');
        return;
      }
      setView(data);
      setChoice(previous => !('milestones' in data) && choices(data).some(item => item.available && item.id === previous) ? previous : '');
      setReview(false);
      const removed = milestoneRemoved(data, previousMilestone.current);
      if ('milestones' in data) previousMilestone.current = data.milestone_id;
      setMessage(removed ? '原里程碑已不在仓库目录中，可能已删除。' : manual ? '已重新读取 Gitea ' + title + '，未提交修改。' : '');
    } catch {
      if (!controller.signal.aborted) setMessage('暂时无法读取' + title + '，请检查网络。');
    } finally {
      if (pending.current === controller) pending.current = null;
      if (!controller.signal.aborted) setBusy(false);
    }
  }, [projectID, componentID, number, issueID, repositoryID, read, title, onReadFailure]);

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

  function display(item: (typeof items)[number], option = false) {
    if (kind === 'labels') return issueLabelDisplay(item) + (option && item.selected ? ' · 已选' : '');
    if (option && item.selected) return '已选 · ' + item.name;
    return item.name + (item.available ? '' : '（目录外，只读）');
  }

  const action = single
    ? target?.id === 'clear' ? '清空' : selected.length ? '更换' : '分配'
    : target?.selected ? '移除' : '添加';

  async function submit() {
    if (!view || !target || (single && target.selected) || review || !mayEdit || pending.current) return;
    const controller = new AbortController();
    pending.current = controller;
    setBusy(true);
    try {
      const options = issueWriteOptions(controller.signal);
      const path = { project_id: projectID, component_id: componentID, number };
      const snapshot = { issue_id: issueID, revision: view.revision };
      const change = () => {
        switch (kind) {
          case 'milestones': return changeProjectIssueMilestone({
            ...options, path, body: { ...snapshot, milestone_id: target.id === 'clear' ? null : target.id },
          });
          case 'assignees': return changeProjectIssueAssignee({
            ...options, path: { ...path, user_id: target.id }, body: { ...snapshot, assigned: !target.selected },
          });
          case 'labels': return changeProjectIssueLabel({
            ...options, path: { ...path, label_id: target.id }, body: { ...snapshot, selected: !target.selected },
          });
        }
      };
      const { data, response, error } = await change();
      if (controller.signal.aborted) return;
      if (response?.status === 401) {
        onReadFailure(401);
        return;
      }
      const result = data ?? (isResult(error) ? error : undefined);
      const current = result?.current;
      const verified = current?.issue_id === issueID && current.repository_id === repositoryID;
      setView(verified ? current : undefined);
      if (result && (!current || verified)) {
        const removed = verified && milestoneRemoved(current, previousMilestone.current);
        setMessage((removed ? '原里程碑已不在仓库目录中，可能已删除。' : '') + outcome(result, action, title, target.id));
      } else {
        setMessage([403, 404, 409].includes(response?.status ?? 0)
          ? 'Issue 或授权已变化，请重新核对。' : '操作结果待确认，请重新核对' + title + '。');
      }
      if (verified && 'milestones' in current) {
        previousMilestone.current = current.milestone_id;
        setChoice('');
      }
      const mustRead = !verified || result?.status === 'unconfirmed' || result?.status === 'conflict';
      setReview(mustRead);
      if (mustRead || single) refresh.current?.focus();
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
        <ul aria-label={current}>
          {selected.map(item => <li key={item.id}>{display(item)}</li>)}
        </ul>
      ) : <p>{unset}</p>)}
      {view && !available.length && <p>{empty}</p>}
      <div className="workbench-controls">
        {available.length > 0 ? (
          <>
            <label>{field}
              <select value={target?.id ?? ''} disabled={busy || review} onChange={event => {
                setChoice(event.target.value);
                setMessage('');
              }}>
                <option value="">{prompt}</option>
                {available.map(item => <option key={item.id} value={item.id}>{display(item, true)}</option>)}
              </select>
            </label>
            {mayEdit ? (
              <button type="button" disabled={!target || (single && target.selected) || review} aria-disabled={busy} onClick={() => void submit()}>
                {action}{title}
              </button>
            ) : null}
          </>
        ) : null}
        <button type="button" ref={refresh} aria-disabled={busy} onClick={() => void load(true)}>
          {review ? '重新核对' : '刷新'}{title}
        </button>
      </div>
      {view && !mayEdit && <p>当前为只读。更改{title}需要独立的 Issue 写授权。</p>}
      {target && <p>当前选择 · {display(target)}</p>}
      <p role="status">{busy ? '正在与 Gitea 核对' + title + '。' : message}</p>
    </section>
  );
}
