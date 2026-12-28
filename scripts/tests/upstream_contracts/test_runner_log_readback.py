"""Regressions for the two ambiguous HTTP 200 readback outcomes."""

import hashlib
from http.client import IncompleteRead
from pathlib import Path
import sys
from types import SimpleNamespace
import unittest
from unittest.mock import Mock

sys.path.insert(0, str(Path(__file__).resolve().parents[2] / 'upstream-contracts'))
from runner_log_readback import LOG_LIMIT, inspect_log_response, save_log_readback


class RunnerLogReadback(unittest.TestCase):
    def test_reader_at_size_limit_keeps_digest_and_body(self):
        body = b'x' * LOG_LIMIT
        response = SimpleNamespace(status=200, read=Mock(return_value=body))
        observed, kept = inspect_log_response(response, role='reader', expected_status=200)
        self.assertEqual(observed, {'role': 'reader', 'expected_http': 200, 'http_status': 200,
                                    'result': 'read', 'bytes': LOG_LIMIT, 'sha256': hashlib.sha256(body).hexdigest()})
        self.assertIs(kept, body)
        response.read.assert_called_once_with(LOG_LIMIT + 1)

    def test_oversize_reader_and_unexpected_outsider_200_keep_distinct_evidence(self):
        reader = SimpleNamespace(status=200, read=Mock(return_value=b'x' * (LOG_LIMIT + 1)))
        outsider = SimpleNamespace(status=200, read=Mock())
        too_large, body = inspect_log_response(reader, role='reader', expected_status=200)
        self.assertEqual(too_large, {'role': 'reader', 'expected_http': 200, 'http_status': 200,
                                     'result': 'body_too_large', 'limit_bytes': LOG_LIMIT, 'bytes_read': LOG_LIMIT + 1})
        self.assertIsNone(body)
        unexpected, body = inspect_log_response(outsider, role='outsider', expected_status=404)
        self.assertEqual(unexpected, {'role': 'outsider', 'expected_http': 404, 'http_status': 200,
                                      'result': 'unexpected_status'})
        self.assertIsNone(body)
        outsider.read.assert_not_called()

    def test_expected_denial_does_not_read_a_body(self):
        response = SimpleNamespace(status=404, read=Mock())
        observed, body = inspect_log_response(response, role='outsider', expected_status=404)
        self.assertEqual(observed, {'role': 'outsider', 'expected_http': 404, 'http_status': 404,
                                    'result': 'expected_denial'})
        self.assertIsNone(body)
        response.read.assert_not_called()

    def test_partial_response_retains_http_status_without_raw_bytes(self):
        response = SimpleNamespace(status=200, read=Mock(side_effect=IncompleteRead(b'fixture log bytes')))
        observed, body = inspect_log_response(response, role='reader', expected_status=200)
        self.assertEqual(observed, {'role': 'reader', 'expected_http': 200, 'http_status': 200,
                                    'result': 'body_read_failed', 'error_type': 'IncompleteRead'})
        self.assertIsNone(body)

    def test_transport_failure_leaves_previous_and_later_observations_available(self):
        observations = {'previous': {'result': 'read'}}
        body = save_log_readback(observations, 'reader_log', role='reader', expected_status=200,
                                 fetch=Mock(side_effect=TimeoutError('fixture transport details')))
        self.assertIsNone(body)
        self.assertEqual(observations['reader_log'], {'role': 'reader', 'expected_http': 200, 'http_status': None,
                                                      'result': 'transport_error', 'error_type': 'TimeoutError'})
        denial = SimpleNamespace(status=404, read=Mock())
        save_log_readback(observations, 'later', role='outsider', expected_status=404,
                          fetch=lambda: inspect_log_response(denial, role='outsider', expected_status=404))
        self.assertEqual(observations['later']['result'], 'expected_denial')
        self.assertEqual(observations['previous'], {'result': 'read'})
