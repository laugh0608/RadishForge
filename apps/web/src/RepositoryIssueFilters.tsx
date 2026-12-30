import type { IssueFilterOption, IssueFilterOptions, ListProjectIssuesData } from './api/generated';
import { labelOptions } from './issueLabelDisplay';

export type IssueFilters = Omit<NonNullable<ListProjectIssuesData['query']>, 'state' | 'page'>;

type Props = {
  draft: IssueFilters;
  setDraft: (filters: IssueFilters) => void;
  applied: IssueFilters;
  options?: IssueFilterOptions;
  loading: boolean;
  onApply: (filters: IssueFilters) => void;
};

export function RepositoryIssueFilters({ applied, draft, setDraft, options, loading, onApply }: Props) {
  const fields: { key: Exclude<keyof IssueFilters, 'q'>; title: string; items?: IssueFilterOption[] }[] = [
    { key: 'label_id', title: '标签', items: labelOptions(options?.labels) },
    { key: 'assignee_id', title: '负责人', items: options?.assignees },
    { key: 'milestone_id', title: '里程碑', items: options?.milestones.map(item => ({
      id: item.id, name: item.title + (item.state === 'closed' ? '（已关闭）' : ''),
    })) },
  ];
  const changed = draft.q !== applied.q || fields.some(({ key }) => draft[key] !== applied[key]);
  const unavailable = fields.some(({ key, items }) => draft[key] && !items?.some(item => item.id === draft[key] && !item.unavailable));
  const keyword = draft.q?.trim();
  const invalidKeyword = Boolean(draft.q && !keyword);
  const active = fields.flatMap(({ key, title, items }) => {
    const id = applied[key];
    if (!id) return [];
    const name = items?.find(item => item.id === id)?.name;
    return [title + ' ' + (name ?? '#' + id)];
  });
  if (applied.q) active.unshift('关键词 “' + applied.q + '”');

  return (
    <form className="issue-filters issue-selection workbench-form" role="search" aria-label="筛选 Issue"
      onSubmit={event => {
        event.preventDefault();
        if (!loading && !unavailable && !invalidKeyword) onApply({ ...draft, q: keyword || undefined });
      }}>
      <label>关键词
        <input type="search" value={draft.q ?? ''} maxLength={128} placeholder="搜索当前仓库"
          onChange={event => setDraft({ ...draft, q: event.target.value || undefined })} />
      </label>
      {fields.map(({ key, title, items }) => {
        const id = draft[key];
        const missing = id && !items?.some(item => item.id === id);
        return (
          <label key={key}>{title}
            <select value={id ?? ''} disabled={loading || (!id && !items?.length)}
              onChange={event => setDraft({ ...draft, [key]: event.target.value || undefined })}>
              <option value="">{items?.length === 0 ? '暂无' : '全部'}{title}</option>
              {missing && <option disabled value={id}>{items ? '选项已失效' : '尚未核实'} #{id}</option>}
              {items?.map(item => <option key={item.id} value={item.id} disabled={item.unavailable}>
                {item.name}{item.unavailable && '（无法单独筛选）'}
              </option>)}
            </select>
          </label>
        );
      })}
      <div className="filter-actions">
        <button type="submit" disabled={loading || unavailable || invalidKeyword}>应用筛选</button>
        <button type="button" disabled={loading || (!changed && !active.length)} onClick={() => onApply({})}>清空筛选</button>
      </div>
      <p>仅可按仓库标签筛选，不含组织继承标签。</p>
      {active.length > 0 && <p>当前条件 · {active.join(' · ')}</p>}
      <p role="status">
        {loading ? '' : invalidKeyword ? '关键词不能只包含空白。'
          : !options ? '暂时无法读取分类目录，请重新读取 Issue。'
          : unavailable ? '筛选项已失效，请重新选择或清空筛选。'
          : changed ? '筛选已修改，应用后从第一页开始。' : ''}
      </p>
    </form>
  );
}
