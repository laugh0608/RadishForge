import type { IssueFilterOptions, IssueState, ProjectIssueDetail, ProjectIssuePage } from './api/generated';
import type { IssueFilters } from './RepositoryIssueFilters';

export type Query = { filters: IssueFilters; state: IssueState; page: number; number?: string };
export type Result = { query: Query; options?: IssueFilterOptions } &
  ({ data: ProjectIssuePage | ProjectIssueDetail } | { error: number; restricted?: boolean });

export function accessInvalid(status: number) {
  return [401, 403, 404, 409].includes(status);
}

export function restricted(result?: Result) {
  return Boolean(result && 'error' in result && (result.restricted || accessInvalid(result.error)));
}

export function sessionExpired(result?: Result) {
  return Boolean(result && 'error' in result && result.error === 401);
}

export function finishRead(previous: Result | undefined, result: Result): Result {
  if (previous && sessionExpired(previous)) return previous;
  // A failed retry has no new proof of access. A verified directory allows
  // the user to repair an invalid filter even when the list returned 422.
  if (restricted(previous) && 'error' in result && !result.options) return { ...result, restricted: true };
  return result;
}

export function failRead(previous: Result | undefined, query: Query, status: number): Result | undefined {
  if (status === 401) return { query, error: status };
  if (previous?.query !== query || !accessInvalid(status) || restricted(previous)) return previous;
  return { query, error: status };
}

export function updateDetail(previous: Result | undefined, query: Query, current: ProjectIssueDetail): Result | undefined {
  if (previous?.query !== query || !('data' in previous) || !('body' in previous.data)) return previous;
  const original = previous.data;
  if (original.issue_id !== current.issue_id || original.repository.id !== current.repository.id ||
      original.number !== current.number) return { query, error: 409 };
  return { query, data: current };
}
