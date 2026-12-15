import { getHealth, getReadiness } from './generated';

export type APIStatus = 'healthy' | 'unknown';
export type DatabaseStatus = 'healthy' | 'unavailable' | 'unknown';

export async function checkAPI(signal: AbortSignal): Promise<APIStatus> {
  try {
    const result = await getHealth({ baseUrl: window.location.origin, redirect: 'error', signal });
    return result.response?.status === 200 && result.data?.status === 'ok' ? 'healthy' : 'unknown';
  } catch {
    return 'unknown';
  }
}

export async function checkDatabase(signal: AbortSignal): Promise<DatabaseStatus> {
  try {
    const result = await getReadiness({ baseUrl: window.location.origin, redirect: 'error', signal });
    if (result.response?.status === 200 && result.data?.status === 'ok') return 'healthy';
    if (result.response?.status === 503 && result.error?.status === 'unavailable') return 'unavailable';
    return 'unknown';
  } catch {
    return 'unknown';
  }
}
