#!/usr/bin/env python3
"""Read-only governance checks. Python standard library only; no Git writes."""
import argparse
from datetime import date
from graphlib import CycleError, TopologicalSorter
import json
import os
from pathlib import Path
import re
import subprocess
import sys
import unicodedata
from urllib.parse import unquote, urlsplit

REQUIRED = (
    'README.md', 'AGENTS.md', 'CLAUDE.md', 'CONTRIBUTING.md',
    'SECURITY.md', 'CODE_OF_CONDUCT.md', '.editorconfig', '.gitattributes',
    '.gitignore', '.github/PULL_REQUEST_TEMPLATE.md',
    '.github/ISSUE_TEMPLATE/bug-report.md',
    '.github/ISSUE_TEMPLATE/change-proposal.md',
    '.github/repository-settings.json', '.github/rulesets/README.md',
    '.github/rulesets/master-protection.json',
    '.github/rulesets/master-protection-ci.json',
    'docs/governance/repository-governance.md', 'docs/governance/rulesets.md',
    'docs/governance/collaboration.md', 'docs/governance/documentation.md',
    'docs/STANDARDS.md',
    'docs/adr/0002-repository-governance.md', 'docs/status/current.md',
    'docs/planning/tasks.md', 'docs/planning/acceptance.md',
    'docs/architecture/architecture-map.html', 'docs/planning/topics.md',
    'scripts/README.md', 'scripts/check-repo.py',
    'docs/records/README.md', 'docs/product-plan.md',
    '.githooks/commit-msg', '.githooks/pre-push',
    'scripts/tests/test_check_repo.py', 'scripts/tests/test_git_hooks.py',
)
SKIP_DIRS = {'.git', '.local', '.codex', '.claude', '.aws', '.idea', '.vscode',
             'node_modules', '__pycache__', '.vite', 'coverage',
             'playwright-report', 'test-results'}
ROOT_OUTPUTS = {'bin', 'dist', 'build', 'runtime', 'backups', 'tmp'}
TEXT_SUFFIXES = {'.md', '.json', '.py', '.go', '.ts', '.tsx', '.js', '.jsx',
                 '.yml', '.yaml', '.sh', '.css', '.html', '.toml', '.txt'}
COMMIT = re.compile(r'^(feat|fix|docs|refactor|test|chore|ci|build|perf|revert)'
                    r'(\([a-z0-9._/-]+\))?!?: \S.*$')
CLAUDE_POINTER = '# Claude Code Entry\n\nSee @AGENTS.md\n'
MAX_AGENT_LINES = 300
MAX_AGENT_BYTES = 20480
VALID_FRONTMATTER_MAINTENANCE = frozenset({'frozen', 'living', 'normative'})
VALID_FRONTMATTER_STATUS = frozenset({'open', 'partial', 'done', 'blocked', 'closed'})
FRONTMATTER_STATUS_REQUIRING_NOTE = frozenset({'partial', 'blocked'})
VALID_FRONTMATTER_AUTHORITY = frozenset({'reference'})
VALID_FRONTMATTER_PROJECT_LIFECYCLE = frozenset({'active', 'maintenance', 'paused', 'frozen'})
FRONTMATTER_LIFECYCLE_REQUIRING_NOTE = frozenset({'paused', 'frozen'})
FRONTMATTER_KEY_LINE = re.compile(r'^([A-Za-z][A-Za-z0-9_-]*):(.*)$')


def git(root, *args):
    return subprocess.run(['git', '-C', str(root), *args], capture_output=True)


def inventory(root):
    """Use Git's tracked + untracked set when this exact root is a repository."""
    root = root.resolve()
    try:
        probe = git(root, 'rev-parse', '--show-toplevel')
    except FileNotFoundError:
        probe = None
    if probe and probe.returncode == 0 and Path(os.fsdecode(probe.stdout).strip()).resolve() == root:
        result = git(root, 'ls-files', '--cached', '--others', '--exclude-standard', '-z')
        if result.returncode:
            raise ValueError('Git file inventory failed')
        return sorted({os.fsdecode(x) for x in result.stdout.split(b'\0') if x}), True
    if (root / '.git').exists():
        raise ValueError('A .git entry exists but Git cannot inspect this repository')
    files = []
    for current, dirs, names in os.walk(root, followlinks=False):
        base = Path(current)
        dirs[:] = [d for d in dirs if d not in SKIP_DIRS
                   and not (base == root and d in ROOT_OUTPUTS)
                   and not (base / d).is_symlink()]
        files.extend((base / name).relative_to(root).as_posix() for name in names)
    return sorted(files), False


def policy_errors(root):
    errors = []
    try:
        settings = json.loads((root / '.github/repository-settings.json').read_text())
        expected = dict(default_branch='master', allow_merge_commit=True,
                        allow_rebase_merge=True, allow_squash_merge=False,
                        allow_auto_merge=False, delete_branch_on_merge=False)
        if settings != expected:
            errors.append('repository settings differ from the agreed branch/merge policy')
        stages = []
        for name in ('master-protection.json', 'master-protection-ci.json'):
            data = json.loads((root / '.github/rulesets' / name).read_text())
            stages.append(data)
            if (data['target'] != 'branch' or data['enforcement'] != 'disabled'
                    or data['bypass_actors'] != []
                    or data['conditions'] != {'ref_name': {'include': ['refs/heads/master'], 'exclude': []}}):
                errors.append(name + ': target, disabled staging, or bypass policy drift')
            rules = {r['type']: r for r in data['rules']}
            expected_types = {'deletion', 'non_fast_forward', 'pull_request'}
            if name.endswith('-ci.json'):
                expected_types.add('required_status_checks')
            if set(rules) != expected_types or len(rules) != len(data['rules']):
                errors.append(name + ': missing, duplicate, or unexpected rule')
            pr = rules['pull_request']['parameters']
            if pr != dict(allowed_merge_methods=['merge', 'rebase'],
                          dismiss_stale_reviews_on_push=True, require_code_owner_review=False,
                          require_last_push_approval=False, required_approving_review_count=0,
                          required_review_thread_resolution=True):
                errors.append(name + ': PR policy drift')
            if name.endswith('-ci.json'):
                if rules['required_status_checks']['parameters'] != dict(
                        do_not_enforce_on_create=False,
                        required_status_checks=[{'context': 'Candidate Quality'}],
                        strict_required_status_checks_policy=True):
                    errors.append(name + ': CI gate policy drift')
        base, ci = stages
        reduced = dict(ci, rules=[r for r in ci['rules'] if r['type'] != 'required_status_checks'])
        if base != reduced:
            errors.append('CI template must extend the same base ruleset')
    except (OSError, ValueError, KeyError, TypeError) as exc:
        errors.append('Cannot validate policy: ' + str(exc))
    return errors


TASKS = 'docs/planning/tasks.md'
ACCEPTANCE = 'docs/planning/acceptance.md'
TOPICS = 'docs/planning/topics.md'
PRODUCT = 'docs/product-plan.md'
RECORDS = 'docs/records/README.md'
TASK_STATES = {'待开始', '进行中', '待验收', '已完成', '阻塞', '暂停', '取消'}
# These public links must survive even a simultaneous rename in every referring file.
STABLE_ANCHORS = {
    ACCEPTANCE: {'m0-exit'},
    TOPICS: {'workbench-slices'},
    'docs/planning/m0-s01-baseline.md': {'runner-resumption'},
    'docs/planning/m0-validation.md': {'closeout-batches', 'closeout-blockers'},
    'docs/status/current.md': {'m3-01-entry'},
    'docs/architecture/workbench-and-issues.md': {'pr-summary'},
    'docs/architecture/github-compatibility.md': {'closeout-disposition'},
    'docs/adr/0006-oci-authorization-and-digest-retention.md': {'first-release-oci-decisions'},
}


def markdown_body(content):
    """Use the project's fenced-block and HTML comment conventions."""
    body = re.sub(r'^(\x60{3,}|~{3,}).*?^\1[^\n]*$', '', content, flags=re.M | re.S)
    return re.sub(r'<!--.*?-->', '', body, flags=re.S)


def without_inline_code(body):
    # Preserve the text of inline code when deriving heading IDs, never for links.
    return re.sub(r'(\x60+)[^\x60\n]*\1', ' ', body)


def markdown_anchors(body, headings):
    """Project subset: explicit HTML anchors and ATX headings outside code fences."""
    anchors = set(re.findall(r'<a\s+(?:id|name)="([^"]+)"', body))
    for heading in re.findall(r'^#{1,6}[ \t]+(.+)$', headings, re.M):
        heading = re.sub(r'<[^>]*>', '', heading).strip().lower()
        slug = ''.join(c for c in heading if c in '-_ ' or unicodedata.category(c)[0] in 'LMN')
        slug = slug.replace(' ', '-')
        key, suffix = slug, 0
        while key in anchors:
            suffix += 1
            key = f'{slug}-{suffix}'
        anchors.add(key)
    return anchors


def planning_table(texts, name, first, width, id_pattern=None):
    """Read a single, flat planning table. A malformed row must never disappear silently."""
    lines = markdown_body(texts[name]).splitlines()
    headers = [i for i, line in enumerate(lines) if line.startswith(f'| {first} |')]
    if len(headers) != 1:
        raise ValueError(f'{name}: expected one {first} table')
    start = headers[0]
    rows = {}
    for index in range(start, len(lines)):
        line = lines[index]
        if not line.strip():
            break
        cells = [c.strip() for c in line[1:-1].split('|')]
        if not line.startswith('|') or not line.endswith('|') or len(cells) != width or not all(cells):
            raise ValueError(f'{name}:{index + 1}: invalid planning table row')
        if index == start:
            continue
        if index == start + 1:
            if not all(re.fullmatch(r':?-{3,}:?', cell) for cell in cells):
                raise ValueError(f'{name}: invalid table separator')
            continue
        key = cells[0].split()[0] if first == '专题' else cells[0]
        if id_pattern and not re.fullmatch(id_pattern, key):
            raise ValueError(f'{name}:{index + 1}: invalid ID {key}')
        if key in rows:
            raise ValueError(f'{name}:{index + 1}: duplicate ID {key}')
        rows[key] = cells
    if not rows:
        raise ValueError(f'{name}: empty planning table')
    return rows


def ids(cell):
    values = [value.strip() for value in cell.split('、')]
    if len(set(values)) != len(values) or '' in values:
        raise ValueError(f'invalid or duplicate ID in list: {cell}')
    return set(values)


def subtopic_errors(texts, tasks, required):
    errors = []
    for heading, stages in (('M0 任务', ('M0-',)), ('M1–M2 任务', ('M1-', 'M2-'))):
        rows = planning_table(texts, TOPICS, heading, 5, r'M\d+-\d{2}')
        expected = {key for key in tasks if key.startswith(stages)}
        if expected != rows.keys():
            errors.append(f'{TOPICS}: subtopic tasks differ: {sorted(expected ^ rows.keys())}')
        for key in expected & rows.keys():
            _, design, leads, tests, _ = rows[key]
            owner, _, subtopic = tasks[key][1].partition(' / ')
            refs = set(re.findall(r'\b[A-Z][A-Z0-9]*-\d{2}\b', tests))
            if (owner != leads.partition(' / ')[0] or refs != required[key]
                    or (subtopic and subtopic not in design)):
                errors.append(f'{TOPICS}: {key} subtopic differs from {TASKS}')
    return errors


def planning_errors(texts):
    try:
        tasks = planning_table(texts, TASKS, 'ID', 7, r'[A-Z]+\d+-\d{2}')
        criteria = planning_table(texts, ACCEPTANCE, 'ID', 4, r'[A-Z][A-Z0-9]*-\d{2}')
        topics = planning_table(texts, TOPICS, '专题', 4, r'TOP-[A-Z]+')
        product = planning_table(texts, PRODUCT, '领域', 4)
        owned = {key: set() for key in topics}
        required = {}
        errors = []
        records = {name for name in texts if name.startswith('docs/records/')
                   and name.endswith('.md') and name != RECORDS}
        indexed = {'docs/records/' + ref for ref in re.findall(
            r'\[[^\]\n]+\]\(([^)#\n]+\.md)(?:#[^)\n]+)?\)', without_inline_code(markdown_body(texts[RECORDS])))}
        for name in sorted(records - indexed):
            errors.append(f'{RECORDS}: missing record link to {name}')

        for task, (_, topic, _, _, tests, state, evidence) in tasks.items():
            owner, _, subtopic = topic.partition(' / ')
            if (owner not in topics or (task.startswith('M0-') and not subtopic)
                    or (subtopic and not re.fullmatch(r'M\d+-S\d{2}', subtopic))):
                errors.append(f'{TASKS}: {task} unknown owner {owner}')
            else:
                owned[owner].add(task)
            required[task] = ids(tests)
            if state not in TASK_STATES:
                errors.append(f'{TASKS}: {task} invalid task state {state}')
            if state in {'进行中', '待验收', '已完成'}:
                refs = re.findall(r'\[[^\]]+\]\(\.\./(records/[^)#]+\.md)(?:#[^)]+)?\)', without_inline_code(evidence))
                if not any('docs/' + ref in records and markdown_body(texts['docs/' + ref]).strip() for ref in refs):
                    errors.append(f'{TASKS}: {task} missing record for {state}')
            if state in {'暂停', '取消', '阻塞'} and evidence in {'—', '-'}:
                errors.append(f'{TASKS}: {task} missing reason and next step')
        errors.extend(subtopic_errors(texts, tasks, required))
        used = set().union(*required.values())
        if used - criteria.keys():
            errors.append(f'{TASKS}: unknown acceptance IDs {sorted(used - criteria.keys())}')
        if criteria.keys() - used:
            errors.append(f'{ACCEPTANCE}: unused acceptance IDs {sorted(criteria.keys() - used)}')

        for key, (_, _, members, tests) in topics.items():
            task_diff = ids(members) ^ owned[key]
            test_diff = ids(tests) ^ set().union(*(required[t] for t in owned[key]))
            if task_diff:
                errors.append(f'{TOPICS}: {key} topic tasks differ: {sorted(task_diff)}')
            if test_diff:
                errors.append(f'{TOPICS}: {key} topic acceptance differs: {sorted(test_diff)}')
        mapped = set()
        for area, (_, _, _, route) in product.items():
            parts = [part.strip() for part in route.split('·')]
            if len(parts) != 3:
                errors.append(f'{PRODUCT}: {area} expected owner, tasks and acceptance IDs')
                continue
            owner, members, tests = parts
            selected = ids(members)
            mapped.update(selected)
            if (not selected <= owned.get(owner, set())
                    or ids(tests) != set().union(*(required[t] for t in selected))):
                errors.append(f'{PRODUCT}: {area} product mapping differs from {TASKS}')
        # Engineering foundations and repository governance apply across product areas.
        expected = set(tasks) - owned.get('TOP-BASE', set()) - owned.get('TOP-GOV', set())
        if expected != mapped:
            errors.append(f'{PRODUCT}: product coverage differs: {sorted(expected ^ mapped)}')
        return errors
    except (KeyError, ValueError) as exc:
        return [f'Cannot validate planning: {exc}']


def architecture_map_errors(root, texts, anchors):
    name = 'docs/architecture/architecture-map.html'
    if name not in texts:
        return []  # The required-file and encoding checks report this.

    def nonempty(value):
        return isinstance(value, str) and bool(value.strip())

    def strings(value):
        return isinstance(value, list) and all(nonempty(item) for item in value)

    try:
        blocks = re.findall(r'<script type="application/json" id="map-data">\s*(.*?)</script>',
                            texts[name], flags=re.S)
        if len(blocks) != 1:
            raise ValueError('expected one embedded map-data block')
        model = json.loads(blocks[0])
        date.fromisoformat(model['reviewed'])
        sources, states, nodes = model['sources'], model['states'], model['nodes']
        if not isinstance(states, dict) or not states or not all(nonempty(s) for s in states.values()):
            raise ValueError('missing status definitions')
        for ref, source in sources.items():
            target = urlsplit(source['href'])
            if not target.path or target.scheme or target.netloc or target.path.startswith('/'):
                raise ValueError(f'{ref}: expected a relative source file')
            dest = ((root / name).parent / unquote(target.path)).resolve()
            if not nonempty(source['label']) or not dest.is_relative_to(root) or not dest.is_file():
                raise ValueError(f'{ref}: invalid source label or missing source file: {source["href"]}')
            if (target.fragment and dest.suffix == '.md'
                    and unquote(target.fragment) not in anchors.get(dest.relative_to(root).as_posix(), set())):
                raise ValueError(f'{ref}: missing anchor: {source["href"]}')
        if not isinstance(nodes, list) or not nodes:
            raise ValueError('expected a nonempty list of nodes')
        parents = {n['id']: n['parent'] for n in nodes}
        roots = [key for key, parent in parents.items() if parent is None]
        if len(parents) != len(nodes) or len(roots) != 1:
            raise ValueError('expected unique IDs and exactly one root')
        if (model['focus'] not in parents or not strings(model['route']) or not model['route']
                or set(model['route']) - parents.keys()):
            raise ValueError('invalid focus or delivery path')
        topics = set(re.findall(r'^\| (TOP-[A-Z]+)\s+[^|]+\|', texts['docs/planning/topics.md'], re.M))
        branches = {key for key, parent in parents.items() if parent == roots[0]}
        if not topics or topics != branches:
            raise ValueError(f'topic coverage differs: {sorted(topics ^ branches)}')
        tasks = set(re.findall(r'^\| ([A-Z]+\d+-\d+) \|', texts['docs/planning/tasks.md'], re.M))
        covered = set()
        for node in nodes:
            key = node['id']
            if (not nonempty(key) or not nonempty(node['title']) or not nonempty(node['note'])
                    or node['status'] not in states or not strings(node['stages']) or not node['stages']
                    or not strings(node['sources']) or not node['sources'] or set(node['sources']) - sources.keys()
                    or not strings(node['tasks'])):
                raise ValueError(f'{key}: invalid title, scope, status, stages, sources or tasks')
            covered.update(node['tasks'])
            inputs = node['upstream']
            if (not isinstance(inputs, dict) or key in inputs or inputs.keys() - parents.keys()
                    or not all(nonempty(reason) for reason in inputs.values())):
                raise ValueError(f'{key}: invalid upstream reference or relationship')
            ancestor = key
            seen = set()
            while ancestor is not None:
                if ancestor not in parents or ancestor in seen:
                    raise ValueError(f'{key}: unknown or cyclic parent {ancestor}')
                seen.add(ancestor)
                ancestor = parents[ancestor]
        try:
            TopologicalSorter({n['id']: n['upstream'] for n in nodes}).prepare()
        except CycleError as exc:
            raise ValueError(f'cyclic upstream references: {exc.args[1]}') from exc
        if not tasks or covered != tasks:
            raise ValueError(f'task coverage differs: {sorted(tasks ^ covered)}')
    except (AttributeError, KeyError, OSError, TypeError, ValueError) as exc:
        return [f'{name}: {exc}']
    return []


def parse_doc_frontmatter(content):
    if not content.startswith('---\n'):
        return None
    lines = content.split('\n')
    closing_index = None
    for index in range(1, len(lines)):
        if lines[index] == '---':
            closing_index = index
            break
    if closing_index is None:
        return None
    fields = {}
    for line in lines[1:closing_index]:
        match = FRONTMATTER_KEY_LINE.match(line)
        if not match:
            continue
        key = match.group(1)
        raw_value = match.group(2).strip()
        is_quoted = len(raw_value) >= 2 and (
            (raw_value[0] == '"' and raw_value[-1] == '"')
            or (raw_value[0] == "'" and raw_value[-1] == "'")
        )
        if is_quoted:
            value = raw_value[1:-1].strip()
        elif raw_value == '~' or raw_value.lower() == 'null':
            value = ''
        else:
            value = raw_value
        fields[key] = value
    return fields


def doc_frontmatter_errors(texts):
    errors = []
    for name, content in sorted(texts.items()):
        path = Path(name)
        if path.parts[:1] != ('docs',) or path.suffix.lower() != '.md':
            continue
        fields = parse_doc_frontmatter(content)
        if fields is None:
            continue
        if 'maintenance' in fields and fields['maintenance'] not in VALID_FRONTMATTER_MAINTENANCE:
            errors.append(f"{name}: invalid frontmatter maintenance: {fields['maintenance']!r}")
        if 'status' in fields:
            status = fields['status']
            if status not in VALID_FRONTMATTER_STATUS:
                errors.append(f'{name}: invalid frontmatter status: {status!r}')
            elif status in FRONTMATTER_STATUS_REQUIRING_NOTE and not fields.get('statusNote'):
                errors.append(f'{name}: frontmatter status {status!r} requires a non-empty statusNote')
        if 'statusNote' in fields:
            if 'status' not in fields:
                errors.append(f'{name}: frontmatter statusNote requires status')
            if not fields['statusNote']:
                errors.append(f'{name}: frontmatter statusNote must be non-empty')
        if 'authority' in fields and fields['authority'] not in VALID_FRONTMATTER_AUTHORITY:
            errors.append(f"{name}: invalid frontmatter authority: {fields['authority']!r}")
        if 'projectLifecycle' in fields:
            lifecycle = fields['projectLifecycle']
            if lifecycle not in VALID_FRONTMATTER_PROJECT_LIFECYCLE:
                errors.append(f'{name}: invalid frontmatter projectLifecycle: {lifecycle!r}')
            elif lifecycle in FRONTMATTER_LIFECYCLE_REQUIRING_NOTE and not fields.get('lifecycleNote'):
                errors.append(f'{name}: frontmatter projectLifecycle {lifecycle!r} requires a non-empty lifecycleNote')
        if 'lifecycleNote' in fields:
            if 'projectLifecycle' not in fields:
                errors.append(f'{name}: frontmatter lifecycleNote requires projectLifecycle')
            if not fields['lifecycleNote']:
                errors.append(f'{name}: frontmatter lifecycleNote must be non-empty')
    return errors


def check(root, base_ref=None):
    root = root.resolve()
    errors = [f'Missing required file: {name}' for name in REQUIRED if not (root / name).is_file()]
    files, has_git = inventory(root)
    texts = {}
    anchors = {}
    fragments = []
    links = 0
    for name in files:
        path = root / name
        if path.is_symlink():
            errors.append(f'{name}: symlink requires explicit governance support')
            continue
        if not path.is_file():  # A tracked file may be intentionally deleted locally.
            continue
        if (path.suffix not in TEXT_SUFFIXES and path.name not in {'.editorconfig', '.gitattributes', '.gitignore'}
                and path.parent != root / '.githooks'):
            continue
        raw = path.read_bytes()
        try:
            content = raw.decode('utf-8')
        except UnicodeDecodeError:
            errors.append(f'{name}: invalid UTF-8')
            continue
        texts[name] = content
        if raw.startswith(b'\xef\xbb\xbf') or b'\r' in raw or (raw and not raw.endswith(b'\n')):
            errors.append(f'{name}: BOM, CR, or missing final newline')
        for number, line in enumerate(content.splitlines(), 1):
            # Exactly two trailing spaces are Markdown hard line breaks.
            trimmed = line.rstrip(' \t')
            if line != trimmed and not (path.suffix == '.md' and trimmed and line[len(trimmed):] == '  '):
                errors.append(f'{name}:{number}: trailing whitespace')
        if path.suffix == '.json':
            try:
                json.loads(content)
            except ValueError as exc:
                errors.append(f'{name}: invalid JSON: {exc}')
        if path.suffix == '.md':
            outside_fences = markdown_body(content)
            prose = without_inline_code(outside_fences)
            anchors[name] = markdown_anchors(prose, outside_fences)
            for match in re.finditer(r'!?\[[^\]\n]*\]\(([^)\n]+)\)', prose):
                target = match.group(1).strip().split(' "', 1)[0].strip('<>')
                parsed = urlsplit(target)
                if parsed.scheme or parsed.netloc:
                    continue
                dest = path
                if parsed.path:
                    links += 1
                    dest = (path.parent / unquote(parsed.path)).resolve()
                    if not dest.is_relative_to(root) or not dest.exists():
                        errors.append(f'{name}: missing or outside-root link: {target}')
                        continue
                if parsed.fragment and dest.suffix == '.md':
                    fragments.append((name, target, dest.relative_to(root).as_posix(), unquote(parsed.fragment)))
    for name, target, dest, fragment in fragments:
        if fragment not in anchors.get(dest, set()):
            errors.append(f'{name}: missing anchor: {target}')
    for name, stable in STABLE_ANCHORS.items():
        for key in sorted(stable - anchors.get(name, set())):
            errors.append(f'{name}: missing stable anchor #{key}')

    if 'AGENTS.md' in texts:
        if len(texts['AGENTS.md'].splitlines()) > MAX_AGENT_LINES:
            errors.append(f'Root collaboration instructions exceed {MAX_AGENT_LINES} lines')
        if len(texts['AGENTS.md'].encode('utf-8')) > MAX_AGENT_BYTES:
            errors.append(f'Root collaboration instructions exceed {MAX_AGENT_BYTES} bytes')
    if 'CLAUDE.md' in texts and texts['CLAUDE.md'] != CLAUDE_POINTER:
        errors.append('CLAUDE.md must match the standard 3-line pointer to AGENTS.md')
    errors.extend(policy_errors(root))
    errors.extend(planning_errors(texts))
    errors.extend(architecture_map_errors(root, texts, anchors))
    errors.extend(doc_frontmatter_errors(texts))
    if has_git:
        for args in (('diff', '--check'), ('diff', '--cached', '--check')):
            result = git(root, *args)
            if result.returncode:
                errors.append('Git whitespace check failed: ' + os.fsdecode(result.stdout + result.stderr).strip())
    if base_ref:
        if not has_git:
            errors.append('--base-ref requires an initialized repository with commits')
        else:
            resolved = git(root, 'rev-parse', '--verify', '--end-of-options', base_ref + '^{commit}')
            if resolved.returncode:
                errors.append('Cannot resolve base ref; fetch sufficient history first')
            else:
                base = resolved.stdout.decode().strip()
                if git(root, 'merge-base', '--is-ancestor', base, 'HEAD').returncode:
                    errors.append('Base must be an ancestor of HEAD; choose the actual PR merge base')
                else:
                    diff = git(root, 'diff', '--check', base, 'HEAD')
                    if diff.returncode:
                        errors.append('PR range whitespace check failed: ' + os.fsdecode(diff.stdout + diff.stderr).strip())
                    commits = git(root, 'log', '--format=%h%x09%p%x09%s', base + '..HEAD')
                    if commits.returncode:
                        errors.append('Cannot inspect PR commit range')
                    else:
                        for line in commits.stdout.decode('utf-8', errors='replace').splitlines():
                            sha, parents, title = line.split('\t', 2)
                            if not valid_title(title, len(parents.split()) > 1):
                                errors.append(f'{sha}: commit title is not Conventional Commits')
    return errors, f'{len(texts)} text files, {links} local file links; Git checks: ' + ('enabled' if has_git else 'NOT RUN (no repository)')


def valid_title(title, merge):
    return bool(COMMIT.fullmatch(title) or (merge and title.startswith('Merge ')))


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    mode = parser.add_mutually_exclusive_group()
    mode.add_argument('--base-ref', help='ancestor commit for PR range whitespace and commit-title checks')
    mode.add_argument('--check-title', action='store_true', help='validate one commit title from stdin')
    parser.add_argument('--merge-pending', action='store_true', help='allow a pending merge in the local title check')
    args = parser.parse_args()
    if args.merge_pending and not args.check_title:
        parser.error('--merge-pending requires --check-title')
    if args.check_title:
        title = sys.stdin.read().removesuffix('\n')
        return 0 if '\n' not in title and valid_title(title, args.merge_pending) else 1
    root = Path(__file__).resolve().parent.parent
    try:
        errors, summary = check(root, args.base_ref)
    except (OSError, ValueError) as exc:
        print('ERROR: ' + str(exc), file=sys.stderr)
        return 1
    print(summary)
    for error in errors:
        print('ERROR: ' + error, file=sys.stderr)
    print('FAIL' if errors else 'PASS (local governance only)')
    return 1 if errors else 0


if __name__ == '__main__':
    sys.exit(main())
