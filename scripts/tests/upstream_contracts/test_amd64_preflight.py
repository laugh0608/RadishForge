"""First-run preflight tests with captured command shapes and simulated Docker responses."""
import json
from pathlib import Path
import sys
import tempfile
from types import SimpleNamespace
import unittest
from unittest.mock import patch

sys.path.insert(0, str(Path(__file__).resolve().parents[2] / 'upstream-contracts'))
import amd64_preflight as amd64


class FirstRunPreflight(unittest.TestCase):
    def setUp(self):
        fixtures = json.loads((amd64.FIXTURES / 'amd64-toolchain.json').read_bytes())
        self.pins = fixtures['images']
        self.images = []
        for i, pin in enumerate(self.pins):
            repo = pin['repository'].removeprefix('library/')
            self.images.append({
                'Os': 'linux', 'Architecture': 'amd64',
                'Id': pin['config' if i % 2 else 'manifest'],
                'RepoDigests': [f"{repo}@{pin['manifest']}"],
            })

    def test_both_image_stores_and_docker_hub_short_names(self):
        responses = [
            {'Host': 'unix:///run/docker.sock'},
            {'Os': 'linux', 'Arch': 'amd64', 'Version': '29.test'},
            {'ID': 'fixture-daemon', 'NCPU': 2, 'MemTotal': 8_000_000_000, 'DockerRootDir': '/var/lib/docker'},
            *self.images,
        ]
        results = [SimpleNamespace(stdout=json.dumps(row)) for row in responses]
        with patch.object(amd64.platform, 'system', return_value='Linux'), \
                patch.object(amd64.platform, 'machine', return_value='x86_64'), \
                patch.object(amd64, 'command', side_effect=results) as command:
            evidence = amd64.preflight('m0', 'fixture-daemon', True)

        self.assertEqual(evidence['daemon_id'], 'fixture-daemon')
        self.assertEqual(evidence['cpus'], 2)
        self.assertEqual([image['image_id'] for image in evidence['images']], [image['Id'] for image in self.images])
        invocations = [call.args[0] for call in command.call_args_list]
        self.assertTrue(all(call[:3] == ['docker', '--context', 'm0'] for call in invocations))
        self.assertEqual([call[3] for call in invocations], ['context', 'version', 'info', *['image'] * 4])
        self.assertEqual([call[-1] for call in invocations[-4:]], [
            f"docker.io/{pin['repository']}@{pin['manifest']}" for pin in self.pins
        ])

    def test_wrong_host_or_workflow_cannot_reach_docker(self):
        with patch.object(amd64.platform, 'system', return_value='Darwin'), \
                patch.object(amd64.platform, 'machine', return_value='arm64'), \
                patch.object(amd64, 'command') as command:
            with self.assertRaisesRegex(ValueError, 'Linux x86_64'):
                amd64.preflight('m0', 'fixture-daemon', True)
            command.assert_not_called()

        with tempfile.TemporaryDirectory() as directory, patch.object(amd64, 'command') as command:
            fixture = Path(directory)
            (fixture / 'toolchain.yml').write_bytes(b'changed workflow\n')
            (fixture / 'amd64-toolchain.json').write_bytes((amd64.FIXTURES / 'amd64-toolchain.json').read_bytes())
            with patch.object(amd64, 'FIXTURES', fixture):
                with self.assertRaisesRegex(ValueError, 'recorded SHA-256'):
                    amd64.preflight('m0', 'fixture-daemon', False)
            command.assert_not_called()

    def test_wrong_docker_target_stops_before_image_inspection(self):
        cases = (
            ([{'Host': 'ssh://other.example.test'}], 'local Unix socket'),
            ([{'Host': 'unix:///run/docker.sock'}, {'Os': 'linux', 'Arch': 'arm64'}], 'linux/amd64'),
            ([{'Host': 'unix:///run/docker.sock'}, {'Os': 'linux', 'Arch': 'amd64'}, {'ID': 'different'}], 'daemon ID'),
        )
        for responses, error in cases:
            with self.subTest(error=error), patch.object(amd64.platform, 'system', return_value='Linux'), \
                    patch.object(amd64.platform, 'machine', return_value='x86_64'), \
                    patch.object(amd64, 'docker_json', side_effect=responses) as docker:
                with self.assertRaisesRegex(ValueError, error):
                    amd64.preflight('m0', 'fixture-daemon', True)
                self.assertEqual(docker.call_count, len(responses))

    def test_image_drift_stops_even_if_other_fields_match(self):
        for field, value, error in (
            ('Id', 'sha256:' + '0' * 64, 'Image ID differs'),
            ('RepoDigests', ['other/repository@' + self.pins[0]['manifest']], 'Pinned repository digest missing'),
            ('Architecture', 'arm64', 'Image platform differs'),
        ):
            with self.subTest(field=field), patch.object(amd64, 'docker_json', return_value={**self.images[0], field: value}):
                with self.assertRaisesRegex(ValueError, error):
                    amd64.inspect_images('m0', self.pins)
