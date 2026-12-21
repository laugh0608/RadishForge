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
        for content in ('# 不同标题\n' + original.partition('\n')[2], original + '\n未同步约束。\n'):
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
        for expected in ('cyclic parent', 'upstream reference', 'missing source file', 'task coverage'):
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
                else:
                    node['tasks'].append('M999-99')
                path.write_text(head + marker + json.dumps(model, ensure_ascii=False) + end + rest)
                self.assertTrue(any(expected in error for error in self.errors()))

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
