"""Check the workbench contract from the same root as the TypeScript generator."""
import json
from pathlib import Path
import unittest

API = Path(__file__).resolve().parents[2] / 'api'
ENTRY = API / 'openapi.json'


class WorkbenchContract(unittest.TestCase):
    def test_local_references_and_operations(self):
        documents = {path: json.loads(path.read_text(encoding='utf-8')) for path in API.rglob('*.json')}
        referenced = set()

        def resolve(source, ref):
            name, pointer = ref.split('#/', 1)
            target = (source.parent / name).resolve() if name else source
            self.assertIn(target, documents, f'{source}: {ref}')
            value = documents[target]
            for token in pointer.split('/'):
                value = value[token.replace('~1', '/').replace('~0', '~')]
            referenced.add((target, pointer))
            return value

        def check(source, value):
            if isinstance(value, dict):
                if '$ref' in value:
                    resolve(source, value['$ref'])
                for item in value.values():
                    check(source, item)
            elif isinstance(value, list):
                for item in value:
                    check(source, item)

        for source, document in documents.items():
            check(source, document)

        operations = set()
        for route, item in documents[ENTRY]['paths'].items():
            if '$ref' in item:
                item = resolve(ENTRY, item['$ref'])
            methods = item.keys() & {'get', 'post', 'patch', 'put', 'delete', 'head', 'options', 'trace'}
            self.assertTrue(methods, route)
            for method in methods:
                operation = item[method]['operationId']
                self.assertNotIn(operation, operations, route)
                operations.add(operation)

        for source in (API / 'paths').glob('*.json'):
            for key in documents[source]:
                self.assertIn((source, key), referenced, 'unreachable path item')
