import { useEffect, useRef, useState } from 'react';
import type { IssueCreation } from './api/generated';

type Receipt = Pick<IssueCreation, 'request_id' | 'status'>;
type ResponseData<R> = { data?: R; response?: Response };

type ReceiptRequests<Draft, R> = {
  latest: (signal: AbortSignal) => Promise<ResponseData<R>>;
  read: (id: string, signal: AbortSignal) => Promise<ResponseData<R>>;
  create: (draft: Draft, signal: AbortSignal) => Promise<ResponseData<R>>;
  acknowledge: (id: string, signal: AbortSignal) => Promise<ResponseData<R>>;
};

export function issueWriteOptions(signal: AbortSignal) {
  return { baseUrl: window.location.origin, redirect: 'error' as const, signal: AbortSignal.any([signal, AbortSignal.timeout(45000)]) };
}

export function useIssueWriteReceipt<Draft extends { request_id: string }, R extends Receipt>(
  requests: ReceiptRequests<Draft, R>,
  onReadFailure: (status: number) => void,
  onCreated: (receipt: R, original: Draft | undefined) => void,
) {
  const [receipt, setReceipt] = useState<R>();
  const [error, setError] = useState<number>();
  const [busy, setBusy] = useState(true);
  const [uncertain, setUncertain] = useState<Draft>();
  const [missing, setMissing] = useState(false);
  const [reviewing, setReviewing] = useState(false);
  const inFlight = useRef<AbortController | null>(null);
  const submitted = useRef<Draft | undefined>(undefined);

  useEffect(() => {
    const controller = new AbortController();
    void requests.latest(controller.signal).then(({ data, response }) => {
      if (!controller.signal.aborted) {
        setReceipt(data);
        setError(data ? undefined : response?.status ?? 503);
      }
    }).catch(() => {
      if (!controller.signal.aborted) setError(503);
    }).finally(() => {
      if (!controller.signal.aborted) setBusy(false);
    });
    return () => {
      controller.abort();
      inFlight.current?.abort();
    };
  }, [requests]);

  useEffect(() => {
    if (error === 401) onReadFailure(401);
  }, [error, onReadFailure]);

  async function perform(action: 'refresh' | 'create' | 'acknowledge', draft?: Draft) {
    if (inFlight.current || busy) return;
    const controller = new AbortController();
    const { signal } = controller;
    inFlight.current = controller;
    if (action === 'create' && draft) submitted.current = draft;
    setBusy(true);
    setError(undefined);
    setMissing(false);
    setReviewing(false);
    // Keep following the same write if another tab has already moved on to a new request.
    const requestID = uncertain?.request_id ?? (pending ? receipt?.request_id : undefined);
    try {
      const result = action === 'create' && draft ? await requests.create(draft, signal)
        : action === 'acknowledge' && receipt?.request_id ? await requests.acknowledge(receipt.request_id, signal)
        : requestID ? await requests.read(requestID, signal)
        : await requests.latest(signal);
      if (signal.aborted) return;
      if (result.data) {
        setReceipt(result.data);
        setUncertain(undefined);
        if (result.data.status === 'created') onCreated(result.data, submitted.current);
      } else {
        const status = result.response?.status ?? 503;
        if (action === 'refresh' && uncertain && status === 404) {
          setMissing(true);
        } else {
          setError(status);
          if (action === 'create' && draft && status >= 500) setUncertain(draft);
        }
      }
    } catch {
      if (!signal.aborted) {
        setError(503);
        if (action === 'create' && draft) setUncertain(draft);
      }
    } finally {
      inFlight.current = null;
      if (!signal.aborted) setBusy(false);
    }
  }

  const pending = receipt?.status === 'sending' || receipt?.status === 'unknown';
  const frozen = Boolean(busy || pending || uncertain || (error && error !== 400));
  return { receipt, error, busy, uncertain, missing, reviewing, setReviewing, perform, pending, frozen };
}
