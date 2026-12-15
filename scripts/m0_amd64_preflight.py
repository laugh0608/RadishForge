#!/usr/bin/env python3
"""Read-only preflight for the first M0 native amd64 toolchain run."""
import argparse
import hashlib
import json
import platform
from pathlib import Path
import subprocess

from m0_local import ROOT, command


FIXTURES = ROOT / 'tests/contracts/m0/compat'


def docker_json(context, *args):
    try:
        result = command(['docker', '--context', context, *args], timeout=10)
        data = json.loads(result.stdout)
    except (OSError, RuntimeError, ValueError, subprocess.TimeoutExpired) as exc:
        raise ValueError(f'Docker {args[0]} read failed') from exc
    if not isinstance(data, dict):
        raise ValueError(f'Docker {args[0]} did not return an object')
    return data


def inspect_images(context, pins):
    images = []
    for pin in pins:
        repo, manifest, config = pin['repository'], pin['manifest'], pin['config']
        reference = f'docker.io/{repo}@{manifest}'
        try:
            image = docker_json(context, 'image', 'inspect', '--format', '{{json .}}', reference)
        except ValueError as exc:
            raise ValueError(f'Cannot inspect local image {reference}') from exc
        if (image.get('Os'), image.get('Architecture')) != ('linux', 'amd64'):
            raise ValueError(f'Image platform differs for {reference}')
        digests = image.get('RepoDigests')
        aliases = {reference, f'{repo}@{manifest}', f"{repo.removeprefix('library/')}@{manifest}"}
        if not isinstance(digests, list) or not any(alias in digests for alias in aliases):
            raise ValueError(f'Pinned repository digest missing for {reference}')
        image_id = image.get('Id')
        # The classic store uses the config ID. The containerd store uses the manifest ID for a child digest.
        if image_id not in (config, manifest):
            raise ValueError(f'Image ID differs for {reference}')
        images.append({'reference': reference, 'image_id': image_id})
    return images


def preflight(context, expected_daemon, verify_images):
    inputs = json.loads((FIXTURES / 'm0-amd64-toolchain.json').read_bytes())
    workflow_sha = hashlib.sha256((FIXTURES / 'm0-toolchain.yml').read_bytes()).hexdigest()
    if workflow_sha != inputs['workflow_sha256']:
        raise ValueError('m0-toolchain.yml differs from the recorded SHA-256')
    host = (platform.system(), platform.machine())
    if host != ('Linux', 'x86_64'):
        raise ValueError(f'First amd64 run requires a Linux x86_64 host (found {" ".join(host)})')

    endpoint = docker_json(context, 'context', 'inspect', '--format', '{{json .Endpoints.docker}}', '--', context)
    socket = endpoint.get('Host')
    if not isinstance(socket, str) or not socket.startswith('unix:///'):
        raise ValueError('Docker context must use the task daemon on a local Unix socket')
    server = docker_json(context, 'version', '--format', '{{json .Server}}')
    if (server.get('Os'), server.get('Arch')) != ('linux', 'amd64'):
        raise ValueError('Docker server must report linux/amd64')
    info = docker_json(context, 'info', '--format', '{{json .}}')
    if not expected_daemon or info.get('ID') != expected_daemon:
        raise ValueError('Docker daemon ID differs from the approved target')

    evidence = {
        'host': 'Linux x86_64',
        'context': context,
        'daemon_id': info['ID'],
        'server_platform': 'linux/amd64',
        'engine_version': server['Version'],
        'cpus': info['NCPU'],
        'memory_bytes': info['MemTotal'],
        'data_root': info['DockerRootDir'],
        'workflow_sha256': workflow_sha,
    }
    if verify_images:
        evidence['images'] = inspect_images(context, inputs['images'])
    return evidence


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument('--context', required=True, help='approved dedicated local Docker context')
    parser.add_argument('--daemon-id', required=True, help='Docker daemon ID recorded for that target')
    parser.add_argument('--verify-images', action='store_true', help='inspect the four pinned images already in the daemon')
    args = parser.parse_args()
    try:
        result = preflight(args.context, args.daemon_id, args.verify_images)
    except (OSError, ValueError, KeyError, TypeError) as exc:
        parser.exit(1, f'Preflight failed: {exc}\n')
    print(json.dumps(result, indent=2))


if __name__ == '__main__':
    main()
