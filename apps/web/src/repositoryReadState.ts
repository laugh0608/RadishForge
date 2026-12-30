import type { ProjectRepositoryCode, ReadProjectRepositoryData } from './api/generated';

export type CodeQuery = Required<NonNullable<ReadProjectRepositoryData['query']>>;
export type CodeResult = { data: ProjectRepositoryCode } | { error: number };
export type CodeRead = { query: CodeQuery; result?: CodeResult };

export const initialQuery: CodeQuery = { view: 'files', path: '', ref: '', page: 1 };

export function startCodeRead(query: CodeQuery): CodeRead {
  // Even a retry of the same location must own a distinct request.
  return { query: { ...query } };
}

export function finishCodeRead(current: CodeRead, request: CodeQuery, result: CodeResult): CodeRead {
  if (current.query !== request || current.result) return current;
  // A 404 can also mean the component or revision is no longer accessible.
  // Drop its location without issuing a fallback request.
  if ('error' in result && [401, 403, 404, 409].includes(result.error)) {
    return { query: { ...initialQuery, view: request.view }, result };
  }
  return { query: request, result };
}
