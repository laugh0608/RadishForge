"""Exercise hook scripts with synthetic messages, refs, Git and asset checks."""
import os
import shutil
from pathlib import Path
import subprocess
import tempfile
import unittest

ROOT = Path(__file__).resolve().parents[2]
HOOKS = ROOT / '.githooks'
ZERO = '0' * 40
OLD = '1' * 40
NEW = '2' * 40


def update(branch, sha=NEW):
    source = '(delete)' if sha == ZERO else 'refs/heads/topic'
    return f'{source} {sha} refs/heads/{branch} {OLD}\n'


@unittest.skipUnless(os.name == 'posix' and shutil.which('sh') and shutil.which('bash'),
                     'Hook integration requires a POSIX shell and bash')
class GitHooks(unittest.TestCase):
    def setUp(self):
        temp = tempfile.TemporaryDirectory(prefix='radishforge-hooks-')
        self.addCleanup(temp.cleanup)
        self.work = Path(temp.name)
        self.env = dict(os.environ, PATH=f'{self.work}{os.pathsep}{os.environ["PATH"]}',
                        MOCK_MERGE_HEAD=str(self.work / 'MERGE_HEAD'))
        git = self.work / 'git'
        git.write_text("""#!/bin/sh
case "$*" in
  "rev-parse --git-path MERGE_HEAD") echo "$MOCK_MERGE_HEAD" ;;
  "cat-file -e "*) exit "${MOCK_MISSING_REMOTE:-0}" ;;
  "show-ref --verify --quiet refs/remotes/origin/master") exit 0 ;;
  "merge-base --is-ancestor refs/remotes/origin/master "*) exit 1 ;;
  "merge-base --is-ancestor "*) exit "${MOCK_NON_FF:-0}" ;;
  *) echo "unexpected mock git command: $*" >&2; exit 2 ;;
esac
""")
        git.chmod(0o755)
        assets = self.work / '.radish-assets/check.sh'
        assets.parent.mkdir()
        assets.write_text('test "$1" = --pre-push || exit 2\ncat\nexit "${MOCK_ASSET_RC:-0}"\n')
        sizes = self.work / '.radish-size/check.sh'
        sizes.parent.mkdir()
        sizes.write_text('test "$1" = --pre-push || exit 2\ncat\nexit "${MOCK_SIZE_RC:-0}"\n')
        layouts = self.work / '.radish-layout/check.sh'
        layouts.parent.mkdir()
        layouts.write_text('test "$1" = --pre-push || exit 2\ncat\nexit "${MOCK_LAYOUT_RC:-0}"\n')

    def commit_message(self, content):
        message = self.work / 'message'
        message.write_text(content, encoding='utf-8')
        # Use the real title checker in the repository, with Git mocked.
        return subprocess.run(['sh', HOOKS / 'commit-msg', message], cwd=ROOT,
                              env=self.env, capture_output=True, text=True, encoding='utf-8')

    def pre_push(self, refs, **options):
        return subprocess.run(['sh', HOOKS / 'pre-push'], cwd=self.work, input=refs,
                              env={**self.env, **options}, capture_output=True, text=True, encoding='utf-8')

    def test_conventional_titles(self):
        for title in ('docs: 更新文档', 'feat(web/ui-2.v_1)!: 新增入口', 'revert: 恢复设置'):
            with self.subTest(title=title):
                result = self.commit_message(f'\r\n{title}\r\n\r\n正文\r\n# comment\r\n')
                self.assertEqual(result.returncode, 0, result.stderr)
        for title in ('# hidden title\n\ndocs: valid', 'style: color', 'Revert "fix: bug"', 'fix(API): test', 'fi\rx: bug',
                      'docs:  leading space', 'docs: \tindent', 'docs: \u3000缩进', 'docs: '):
            with self.subTest(title=title):
                result = self.commit_message(title)
                self.assertNotEqual(result.returncode, 0)
                self.assertIn('Conventional Commits', result.stderr)

    def test_merge_requires_pending_merge(self):
        title = "Merge branch 'topic'"
        self.assertNotEqual(self.commit_message(title).returncode, 0)
        marker = self.work / 'MERGE_HEAD'
        marker.touch()
        self.assertNotEqual(self.commit_message(title).returncode, 0)
        marker.write_text(OLD + '\n')
        self.assertEqual(self.commit_message(title).returncode, 0)
        self.assertEqual(self.commit_message('fix: resolve conflict').returncode, 0)
        self.assertNotEqual(self.commit_message('style: color').returncode, 0)

    def test_empty_message_and_ai_markers(self):
        self.assertNotEqual(self.commit_message('# comment\n\n').returncode, 0)
        for marker in ('Co-Authored-By: Codex', 'Generated with ChatGPT', '🤖'):
            with self.subTest(marker=marker):
                result = self.commit_message(f'docs: title\n\n{marker}\n')
                self.assertNotEqual(result.returncode, 0)
                self.assertIn('AI', result.stderr)

    def test_stable_branch_never_accepts_direct_push(self):
        for branch in ('main', 'master'):
            for sha in (NEW, ZERO):
                with self.subTest(branch=branch, sha=sha):
                    result = self.pre_push(update('topic') + update(branch, sha),
                                           RADISH_ALLOW_DIRECT_MAIN_PUSH='1')
                    self.assertNotEqual(result.returncode, 0)
                    self.assertIn('稳定主线', result.stderr)
                    self.assertEqual(result.stdout, '')

    def test_dev_guard_and_assets(self):
        for sha, expected in ((ZERO, '禁止删除'), (NEW, '非快进')):
            result = self.pre_push(update('dev', sha), MOCK_NON_FF='1')
            self.assertNotEqual(result.returncode, 0)
            self.assertIn(expected, result.stderr)
            self.assertEqual(result.stdout, '')
        unverified = self.pre_push(update('dev'), MOCK_MISSING_REMOTE='1')
        self.assertNotEqual(unverified.returncode, 0)
        self.assertIn('无法核对', unverified.stderr)
        self.assertEqual(unverified.stdout, '')
        refs = update('topic') + update('dev')
        result = self.pre_push(refs)
        self.assertEqual(result.returncode, 0, result.stderr)
        self.assertIn('尚未包含最新', result.stderr)
        self.assertEqual(result.stdout, refs + refs + refs)
        self.assertEqual(self.pre_push('', MOCK_ASSET_RC='3').returncode, 3)
        self.assertEqual(self.pre_push('', MOCK_SIZE_RC='4').returncode, 4)
        self.assertEqual(self.pre_push('', MOCK_LAYOUT_RC='5').returncode, 5)
