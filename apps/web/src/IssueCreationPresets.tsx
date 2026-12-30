import type { IssueFilterOptions, IssuePresetResult, ProjectIssueDraft } from './api/generated';
import { labelOptions } from './issueLabelDisplay';

export type Presets = Pick<ProjectIssueDraft, 'label_ids' | 'assignee_ids' | 'milestone_id'>;

export function hasUnavailablePreset(draft: Presets, options?: IssueFilterOptions) {
  return draft.label_ids?.some(id => !options?.labels.some(item => item.id === id)) ||
    draft.assignee_ids?.some(id => !options?.assignees.some(item => item.id === id)) ||
    Boolean(draft.milestone_id && !options?.milestones.some(item => item.id === draft.milestone_id));
}

export function IssueCreationPresets({ draft, options, disabled, onChange }: {
  draft: Presets;
  options?: IssueFilterOptions;
  disabled: boolean;
  onChange: (draft: Presets) => void;
}) {
  const fields = [
    { key: 'label_ids', title: '标签', items: labelOptions(options?.labels) },
    { key: 'assignee_ids', title: '负责人', items: options?.assignees },
  ] as const;
  const count = (draft.label_ids?.length ?? 0) + (draft.assignee_ids?.length ?? 0) + Number(Boolean(draft.milestone_id));
  const missingMilestone = draft.milestone_id && !options?.milestones.some(item => item.id === draft.milestone_id);

  return (
    <div className="issue-presets">
      <details>
        <summary>预设分类（可选{count ? '，已选 ' + count + ' 项' : ''}）</summary>
        <p>{options ? '仅支持可核实写入权限的个人仓库。标签和负责人可多选，各限 50 项。同组互斥标签只能选一个。'
          : '暂时无法读取分类目录。可重新读取 Issue，或只提交标题和正文。'}</p>
        <fieldset className="issue-selection" disabled={disabled} aria-label="创建分类">
          {fields.map(({ key, title, items }) => {
            const ids = draft[key] ?? [];
            return (
              <div key={key}>
                <label>添加{title}
                  <select value="" disabled={!items?.length || ids.length >= 50}
                    onChange={event => {
                      const id = event.target.value;
                      if (id) onChange({ ...draft, [key]: [...ids, id] });
                    }}>
                    <option value="">{items?.length ? '请选择' : '暂无可选项'}</option>
                    {items?.map(item => (
                      <option key={item.id} value={item.id} disabled={ids.includes(item.id)}>{item.name}</option>
                    ))}
                  </select>
                </label>
                {ids.length > 0 && (
                  <ul aria-label={'已选' + title}>
                    {ids.map(id => {
                      const name = items?.find(item => item.id === id)?.name ?? '待核对 #' + id;
                      return (
                        <li key={id}>
                          <button type="button" aria-label={'移除' + title + ' ' + name}
                            onClick={() => onChange({ ...draft, [key]: ids.length === 1 ? undefined : ids.filter(item => item !== id) })}>
                            {name} ×
                          </button>
                        </li>
                      );
                    })}
                  </ul>
                )}
              </div>
            );
          })}
          <label>预设里程碑
            <select value={draft.milestone_id ?? ''} disabled={!draft.milestone_id && !options?.milestones.length}
              onChange={event => onChange({ ...draft, milestone_id: event.target.value || undefined })}>
              <option value="">不设置</option>
              {missingMilestone && <option disabled value={draft.milestone_id}>待核对 #{draft.milestone_id}</option>}
              {options?.milestones.map(item => (
                <option key={item.id} value={item.id}>{item.title}{item.state === 'closed' ? '（已关闭）' : ''}</option>
              ))}
            </select>
          </label>
          {count > 0 && <button type="button" onClick={() => onChange({})}>清空预设</button>}
        </fieldset>
      </details>
      {hasUnavailablePreset(draft, options) && <p role="alert">部分预设已不可用，请重新读取 Issue 或移除失效项。</p>}
    </div>
  );
}

const names = { labels: '标签', assignees: '负责人', milestone: '里程碑' } as const;
const outcomes = { applied: '已生效', different: '与预设不符', unconfirmed: '未能确认' } as const;

export function PresetOutcome({ result }: { result: IssuePresetResult }) {
  const observed = (Object.keys(names) as (keyof IssuePresetResult)[]).flatMap(key => {
    const status = result[key];
    return status ? [names[key] + outcomes[status]] : [];
  });
  return (
    <span className="preset-outcome">
      创建回读时，{observed.join('，')}。
      {Object.values(result).some(status => status !== 'applied') && '请在已有 Issue 详情核对并调整分类，勿重复创建。'}
    </span>
  );
}
