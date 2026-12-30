import type { ProjectPullPage } from './api/generated';

export type PullResult = { data: ProjectPullPage } | { error: number };
export type PullRead = { page: number; result?: PullResult };

export function finishPullRead(current: PullRead, request: PullRead, result: PullResult): PullRead {
  // A retry of the same page still belongs to a different request.
  if (current !== request || current.result) return current;
  const denied = 'error' in result && [401, 403, 404, 409].includes(result.error);
  return { page: denied ? 1 : request.page, result };
}
