import type { IssueFilterOption, ProjectIssueLabel } from './api/generated';

export function issueLabelDisplay(label: IssueFilterOption | ProjectIssueLabel) {
  // Filter eligibility is independent of membership in the repository catalog.
  const scope = 'available' in label && !label.available ? '目录外，只读' : '仓库';
  return `${label.name} #${label.id}（${scope}）`;
}

// Keep the raw API values intact for ID-based filters and creation drafts.
export function labelOptions(labels?: IssueFilterOption[]) {
  return labels?.map(label => ({ ...label, name: issueLabelDisplay(label) }));
}
