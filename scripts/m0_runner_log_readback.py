"""Classify bounded M0 log readbacks without keeping unexpected response bodies."""

import hashlib
from http.client import HTTPException


LOG_LIMIT = 1_000_000


def inspect_log_response(response, *, role, expected_status):
    observed = {'role': role, 'expected_http': expected_status, 'http_status': response.status}
    if response.status != expected_status:
        return {**observed, 'result': 'unexpected_status'}, None
    if expected_status != 200:
        return {**observed, 'result': 'expected_denial'}, None

    try:
        body = response.read(LOG_LIMIT + 1)
    except (OSError, HTTPException) as error:
        return {**observed, 'result': 'body_read_failed', 'error_type': type(error).__name__}, None
    if len(body) > LOG_LIMIT:
        return {**observed, 'result': 'body_too_large', 'limit_bytes': LOG_LIMIT, 'bytes_read': len(body)}, None
    return {**observed, 'result': 'read', 'bytes': len(body), 'sha256': hashlib.sha256(body).hexdigest()}, body


def save_log_readback(observations, label, *, role, expected_status, fetch):
    try:
        observed, body = fetch()
    except (OSError, HTTPException) as error:
        observed = {'role': role, 'expected_http': expected_status, 'http_status': None,
                    'result': 'transport_error', 'error_type': type(error).__name__}
        body = None
    observations[label] = observed
    return body
