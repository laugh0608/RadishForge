import type { IssueFilterOptions, IssueState, ProjectIssueDetail, ProjectIssuePage } from './api/generated';
import type { IssueFilters } from './RepositoryIssueFilters';

export type Query = { filters: IssueFilters; state: IssueState; page: number; number?: string };
export type Result = { query: Query; options?: IssueFilterOptions } &
  ({ data: ProjectIssuePage | ProjectIssueDetail } | { error: number; restricted?: boolean });
export type ReadState = Result | { query: Query; loading: true; restricted: boolean };

export function accessInvalid(status: number) {
  return [401, 403, 404, 409].includes(status);
}

export function restricted(result?: ReadState) {
  if (result && 'loading' in result) return result.restricted;
  return Boolean(result && 'error' in result && (result.restricted || accessInvalid(result.error)));
}

export function sessionExpired(result?: ReadState) {
  return Boolean(result && 'error' in result && result.error === 401);
}

export function startRead(previous: ReadState | undefined, query: Query): ReadState {
  if (previous && sessionExpired(previous)) return previous;
  return { query, loading: true, restricted: restricted(previous) };
}

export function finishRead(previous: ReadState, result: Result): ReadState {
  if (sessionExpired(previous)) return previous;
  if (sessionExpired(result)) return { query: previous.query, error: 401 };
  // A panel can deny access while the main request is still in flight.
  if (previous.query !== result.query || !('loading' in previous)) return previous;
  // A failed retry has no new proof of access. A verified directory allows
  // the user to repair an invalid filter even when the list returned 422.
  if (restricted(previous) && 'error' in result && !result.options) return { ...result, restricted: true };
  return result;
}

export function failRead(previous: ReadState | undefined, query: Query, status: number): ReadState | undefined {
  if (status === 401) return { query: previous?.query ?? query, error: status };
  if (previous?.query !== query || !accessInvalid(status) || sessionExpired(previous)) return previous;
  return { query, error: status };
}

export function updateDetail(previous: ReadState, query: Query, current: ProjectIssueDetail): ReadState {
  if (previous.query !== query || !('data' in previous) || !('body' in previous.data)) return previous;
  const original = previous.data;
  if (original.issue_id !== current.issue_id || original.repository.id !== current.repository.id ||
      original.number !== current.number) return { query, error: 409 };
  return { query, data: current };
}
