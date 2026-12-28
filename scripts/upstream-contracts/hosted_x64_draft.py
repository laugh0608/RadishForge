#!/usr/bin/env python3
"""Prepare an offline hosted x64 workflow draft from the pinned M0 archive."""

import argparse
import base64
import hashlib
from pathlib import Path
import re
import subprocess
from tempfile import TemporaryDirectory
import textwrap


ROOT = Path(__file__).resolve().parents[2]
INPUTS = ROOT / 'tests/contracts/gitea-upstream/compat'
ARCHIVE_SHA = '3a3f23ea4fb7f20ecc1c59263c608099e02ff5fe5f0a67758a3362ce8085642f'
ARCHIVE_BRANCH = 'codex/m0-x64-20261207-e8523f36'
FIXTURE_BLOCK = re.compile(
    r"base64 -d > fixture\.py <<'M0_DATA'\n([A-Za-z0-9+/=\n]+)\nM0_DATA\n"
    r"printf '%s  %s\\n' '[a-f0-9]{64}' 'fixture\.py' \| sha256sum -c -\n"
)


def pack_file(name, data):
    encoded = '\n'.join(textwrap.wrap(base64.b64encode(data).decode('ascii'), 100))
    digest = hashlib.sha256(data).hexdigest()
    return (f"base64 -d > {name} <<'M0_DATA'\n{encoded}\nM0_DATA\n"
            f"printf '%s  %s\\n' '{digest}' '{name}' | sha256sum -c -\n")


def render(archive, branch):
    if hashlib.sha256(archive).hexdigest() != ARCHIVE_SHA:
        raise ValueError('Hosted workflow bytes do not match the archived SHA-256')
    if branch == ARCHIVE_BRANCH or not re.fullmatch(r'codex/m0-x64-[0-9]{8}-[a-f0-9]{8}', branch):
        raise ValueError('Expected a new codex/m0-x64-YYYYMMDD-xxxxxxxx branch')

    head, separator, embedded = archive.decode('utf-8').partition('        run: |\n')
    shell = ''.join(line[10:] for line in embedded.splitlines(keepends=True))
    matches = list(FIXTURE_BLOCK.finditer(shell))
    if len(matches) != 1:
        raise ValueError('Expected exactly one archived fixture.py block')
    match = matches[0]
    fixture = base64.b64decode(match[1].replace('\n', ''), validate=True)
    with TemporaryDirectory(prefix='rf-m0-draft-') as temp:
        source = Path(temp) / 'fixture.py'
        source.write_bytes(fixture)
        patch = INPUTS / 'hosted-x64-readback.patch'
        result = subprocess.run(['git', 'apply', '--whitespace=error', str(patch)], cwd=temp, capture_output=True,
                                timeout=10, check=False)
        if result.returncode:
            raise ValueError('The readback patch did not apply to the archived fixture')
        patched = source.read_bytes()
        compile(patched, 'fixture.py', 'exec')

    helper = (ROOT / 'scripts/upstream-contracts/runner_log_readback.py').read_bytes()
    body = shell[:match.start()] + pack_file('fixture.py', patched)
    body += pack_file('runner_log_readback.py', helper) + shell[match.end():]
    return head.replace(f'      - {ARCHIVE_BRANCH}\n', f'      - {branch}\n') + separator + textwrap.indent(body, ' ' * 10)


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument('archive', type=Path, help='previous hosted workflow file at the recorded full SHA')
    parser.add_argument('--branch', required=True, help='new exact push filter for the draft')
    args = parser.parse_args()
    try:
        draft = render(args.archive.read_bytes(), args.branch)
    except (ValueError, OSError, subprocess.SubprocessError, SyntaxError) as error:
        parser.exit(1, f'Draft generation failed: {error}\n')
    print(draft, end='')


if __name__ == '__main__':
    main()
