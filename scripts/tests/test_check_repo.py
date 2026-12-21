"""Mutation tests for governance failures; fixtures never initialize Git."""
import importlib.util
import json
from pathlib import Path
import shutil
import tempfile
import unittest

SOURCE = Path(__file__).resolve().parents[2]
SPEC = importlib.util.spec_from_file_location('check_repo', SOURCE / 'scripts/check-repo.py')
CHECK = importlib.util.module_from_spec(SPEC)
SPEC.loader.exec_module(CHECK)


class GovernanceFailures(unittest.TestCase):
    def setUp(self):
        self.temp = tempfile.TemporaryDirectory(prefix='radishforge-governance-test-')
        self.addCleanup(self.temp.cleanup)
        self.root = Path(self.temp.name)
        files, _ = CHECK.inventory(SOURCE)
        for name in files:
            source = SOURCE / name
            if source.is_file() and not source.is_symlink():
                dest = self.root / name
                dest.parent.mkdir(parents=True, exist_ok=True)
                shutil.copyfile(source, dest)

    def errors(self):
        return CHECK.check(self.root)[0]

    def test_valid_repository_without_git(self):
        errors, summary = CHECK.check(self.root)
        self.assertEqual(errors, [])
        self.assertIn('NOT RUN', summary)

    def test_missing_required_file(self):
        (self.root / 'SECURITY.md').unlink()
        self.assertTrue(any('Missing required file: SECURITY.md' in e for e in self.errors()))

    def test_collaboration_drift(self):
        p = self.root / 'CLAUDE.md'
        original = p.read_text()
        for content in ('# 不同标题\n' + original.partition('\n')[2], original + '\n未同步约束。\n',
                        (self.root / 'AGENTS.md').read_text(encoding='utf-8')):
            with self.subTest(content=content.splitlines()[0]):
                p.write_text(content)
                self.assertIn('CLAUDE.md must match the standard 3-line pointer to AGENTS.md', self.errors())

    def test_agents_budget_limits(self):
        p = self.root / 'AGENTS.md'
        p.write_text('line\n' * CHECK.MAX_AGENT_LINES, encoding='utf-8')
        self.assertFalse(any('Root collaboration instructions exceed' in e for e in self.errors()))
        p.write_text('line\n' * (CHECK.MAX_AGENT_LINES + 1), encoding='utf-8')
        self.assertIn(f'Root collaboration instructions exceed {CHECK.MAX_AGENT_LINES} lines', self.errors())
        p.write_text(('a' * 2049 + '\n') * 10, encoding='utf-8')
        self.assertIn(f'Root collaboration instructions exceed {CHECK.MAX_AGENT_BYTES} bytes', self.errors())

    def test_text_and_broken_link(self):
        (self.root / 'invalid.md').write_bytes(b'\xef\xbb\xbf[missing](no-such-file.md)\r\n')
        errors = self.errors()
        self.assertTrue(any('BOM, CR' in e for e in errors))
        self.assertTrue(any('no-such-file.md' in e for e in errors))

    def test_architecture_map_drift(self):
        path = self.root / 'docs/architecture/architecture-map.html'
        original = path.read_text()
        head, marker, tail = original.partition('<script type="application/json" id="map-data">')
        raw, end, rest = tail.partition('</script>')
        for expected in ('cyclic parent', 'upstream reference', 'missing source file', 'missing anchor',
                         'cyclic upstream', 'task coverage'):
            with self.subTest(expected=expected):
                model = json.loads(raw)
                node = next(n for n in model['nodes'] if n['id'] == model['focus'])
                if expected == 'cyclic parent':
                    leaf = next(n for n in model['nodes'] if n['parent'] and not n['id'].startswith('TOP-'))
                    leaf['parent'] = leaf['id']
                elif expected == 'upstream reference':
                    node['upstream']['missing-node'] = 'input'
                elif expected == 'missing source file':
                    next(iter(model['sources'].values()))['href'] = 'missing.md'
                elif expected == 'missing anchor':
                    next(iter(model['sources'].values()))['href'] = '../status/current.md#unknown'
                elif expected == 'cyclic upstream':
                    other = next(n for n in model['nodes'] if n['id'] != node['id'])
                    other['upstream'][node['id']] = 'loop'
                    node['upstream'][other['id']] = 'loop'
                else:
                    node['tasks'].append('M999-99')
                path.write_text(head + marker + json.dumps(model, ensure_ascii=False) + end + rest)
                self.assertTrue(any(expected in error for error in self.errors()))

    def test_planning_tables(self):
        # Exercise the tables directly, independent of the map coverage checks.
        cases = (
            ('planning/tasks.md', 'M1-03', 0, 'M1-02', 'duplicate ID M1-02'),
            ('planning/acceptance.md', 'UI-01', 0, 'IAM-02', 'duplicate ID IAM-02'),
            ('planning/topics.md', 'TOP-IAM', 0, 'TOP-BASE 测试', 'duplicate ID TOP-BASE'),
            ('planning/tasks.md', 'M1-03', 1, 'TOP-IAM', 'topic tasks differ'),
            ('planning/tasks.md', 'M1-03', 1, 'TOP-UNKNOWN', 'unknown owner'),
            ('planning/tasks.md', 'M1-03', 4, 'OTHER-99', 'unknown acceptance'),
            ('planning/tasks.md', 'M1-03', 4, 'UI-01', 'unused acceptance'),
            ('planning/tasks.md', 'M2-02', 5, '已完成，待验收', 'invalid task state'),
            ('planning/tasks.md', 'M2-02', 6, '待定', 'missing record'),
            ('planning/tasks.md', 'M2-01', 6, '[索引](../records/README.md)', 'missing record'),
            ('planning/tasks.md', 'M1-02', 6, '[未存档](../records/missing.md)', 'missing record'),
            ('planning/tasks.md', 'M3-02', 5, '已完成', 'missing record'),
            ('planning/topics.md', 'TOP-IAM', 3, 'IAM-01', 'topic acceptance differs'),
            ('product-plan.md', 'Issue', 3, 'TOP-IAM · M2-02 · UI-01', 'product mapping differs'),
        )
        texts = {p.relative_to(self.root).as_posix(): p.read_text(encoding='utf-8')
                 for p in (self.root / 'docs').rglob('*.md')}
        for name, key, column, value, message in cases:
            with self.subTest(name=name, key=key, value=value):
                path = 'docs/' + name
                original = texts[path]
                line = next(r for r in original.splitlines() if r.startswith('| ' + key + ' '))
                cells = line.split('|')
                cells[column + 1] = ' ' + value + ' '
                changed = original.replace(line, '|'.join(cells), 1)
                errors = CHECK.planning_errors({**texts, path: changed})
                self.assertTrue(any(message in e for e in errors), errors)

    def test_near_term_topic_drift(self):
        path = self.root / 'docs/planning/topics.md'
        original = path.read_text(encoding='utf-8')
        for key, col, value in (('M2-02', 2, 'TOP-BASE / IAM'), ('M1-01', 3, 'BASE-01'),
                                ('M0-02', 0, 'M0-05')):
            with self.subTest(task=key):
                line = next(r for r in original.splitlines() if r.startswith('| ' + key + ' '))
                cells = line.split('|')
                cells[col + 1] = ' ' + value + ' '
                path.write_text(original.replace(line, '|'.join(cells)), encoding='utf-8')
                self.assertTrue(any('subtopic' in e for e in self.errors()))

    def test_missing_product_coverage(self):
        path = self.root / 'docs/product-plan.md'
        original = path.read_text(encoding='utf-8')
        row = next(r for r in original.splitlines() if r.startswith('| Issue |'))
        for replacement in ('', '\n' + row, row.replace('M2-01、', '')):
            with self.subTest(replacement=replacement):
                path.write_text(original.replace(row, replacement), encoding='utf-8')
                self.assertTrue(any('product coverage' in e for e in self.errors()))

    def test_hidden_evidence_and_anchors(self):
        tasks = self.root / 'docs/planning/tasks.md'
        original = tasks.read_text(encoding='utf-8')
        evidence = next(r for r in original.splitlines() if r.startswith('| M2-01 |')).split('|')[-2].strip()
        for hidden in ('<!-- ' + evidence + ' -->', '`' + evidence + '`'):
            with self.subTest(hidden=hidden):
                tasks.write_text(original.replace(evidence, hidden + ' 无记录'), encoding='utf-8')
                self.assertTrue(any('missing record' in e for e in self.errors()))
        tasks.write_text(original, encoding='utf-8')
        path = self.root / 'docs/planning/topics.md'
        anchor = '<a id="workbench-slices"></a>'
        original = path.read_text(encoding='utf-8')
        for hidden in ('<!-- ' + anchor + ' -->', '`' + anchor + '`'):
            with self.subTest(hidden=hidden):
                path.write_text(original.replace(anchor, hidden), encoding='utf-8')
                self.assertTrue(any('workbench-slices' in e for e in self.errors()))

    def test_missing_record_navigation(self):
        new_record = self.root / 'docs/records/unlisted.md'
        new_record.write_text('# Preserved evidence\n', encoding='utf-8')
        self.assertTrue(any('unlisted.md' in e for e in self.errors()))

    def test_markdown_fragments(self):
        sample = self.root / 'sample.md'
        sample.write_text('# 标题 ONE\n[本页](#标题-one)\n[编码](#%E6%A0%87%E9%A2%98-one)\n'
                          '[显式](docs/planning/topics.md#workbench-slices)\n'
                          '~~~\n# Code\n[忽略](#unknown)\n~~~\n<!--\n# Hidden\n-->\n', encoding='utf-8')
        self.assertEqual(self.errors(), [])
        sample.write_text(sample.read_text(encoding='utf-8') +
                          '[本页](#code)\n[注释](#hidden)\n[跨页](docs/status/current.md#not-a-heading)\n', encoding='utf-8')
        errors = self.errors()
        for fragment in ('#code', '#hidden', '#not-a-heading'):
            self.assertTrue(any(fragment in e for e in errors), errors)

    def test_stable_anchor_rename(self):
        # A simultaneous rename must not silently break previously shared links.
        for path in (self.root / 'docs').rglob('*'):
            if path.suffix in ('.md', '.html'):
                body = path.read_text(encoding='utf-8')
                if 'workbench-slices' in body:
                    path.write_text(body.replace('workbench-slices', 'renamed'), encoding='utf-8')
        self.assertTrue(any('workbench-slices' in e for e in self.errors()))

    def test_policy_weakening(self):
        p = self.root / '.github/rulesets/master-protection-ci.json'
        p.write_text(p.read_text().replace('Candidate Quality', 'Unrelated Check'))
        self.assertTrue(any('CI gate policy drift' in e for e in self.errors()))

    def test_unexpected_active_template(self):
        p = self.root / '.github/rulesets/master-protection.json'
        p.write_text(p.read_text().replace('"disabled"', '"active"'))
        self.assertTrue(any('disabled staging' in e for e in self.errors()))

    def test_invalid_json(self):
        (self.root / 'bad.json').write_text('{broken}\n')
        self.assertTrue(any('invalid JSON' in e for e in self.errors()))

    def test_doc_frontmatter_and_standards_required(self):
        sample = self.root / 'docs/frontmatter-sample.md'
        for content in (
            '---\nmaintenance: living\nstatus: partial\nstatusNote: waiting upstream\nauthority: reference\n---\n\n# Sample\n',
            '---\nlayout: home\ntitle: Demo\n---\n\n# VitePress style\n',
            '# Plain doc\n',
        ):
            with self.subTest(valid=content.splitlines()[0]):
                sample.write_text(content, encoding='utf-8')
                self.assertEqual(self.errors(), [])

        for content, expected in (
            ('---\nmaintenance: draft\n---\n', 'invalid frontmatter maintenance'),
            ('---\nstatus: wip\n---\n', 'invalid frontmatter status'),
            ('---\nstatus: partial\n---\n', 'requires a non-empty statusNote'),
            ('---\nstatus: blocked\nstatusNote: ""\n---\n', 'requires a non-empty statusNote'),
            ('---\nstatusNote: orphan note\n---\n', 'statusNote requires status'),
            ('---\nauthority: canonical\n---\n', 'invalid frontmatter authority'),
        ):
            with self.subTest(expected=expected):
                sample.write_text(content, encoding='utf-8')
                self.assertTrue(any(expected in error for error in self.errors()))

        sample.unlink()
        (self.root / 'docs/STANDARDS.md').unlink()
        self.assertTrue(any('Missing required file: docs/STANDARDS.md' in e for e in self.errors()))

    def test_git_range_without_git_is_failure(self):
        errors, _ = CHECK.check(self.root, 'HEAD~1')
        self.assertTrue(any('--base-ref requires' in e for e in errors))


if __name__ == '__main__':
    unittest.main()
