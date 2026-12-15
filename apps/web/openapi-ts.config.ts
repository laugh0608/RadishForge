import { defineConfig } from '@hey-api/openapi-ts';

export default defineConfig({
  input: '../../api/openapi.json',
  output: 'src/api/generated',
  parser: {
    // The 0.99 bundler hoists external Path Items into schemas. Inline just those
    // references before type generation so paths do not become unknown DTOs.
    patch(spec) {
      if (!('components' in spec) || !spec.components?.schemas || !spec.paths) return;
      const schemas = spec.components.schemas;
      const pathItems = new Set<string>();
      for (const [route, item] of Object.entries(spec.paths)) {
        const ref = item?.$ref;
        if (!ref?.startsWith('#/components/schemas/')) continue;
        const key = ref.slice('#/components/schemas/'.length);
        const path = schemas[key];
        if (!path || !('get' in path || 'post' in path || 'patch' in path || 'put' in path || 'delete' in path)) {
          throw new Error('Invalid bundled Path Item for ' + route);
        }
        Object.assign(spec.paths, { [route]: path });
        pathItems.add(key);
      }
      for (const key of pathItems) delete schemas[key];
    },
  },
  plugins: ['@hey-api/typescript', '@hey-api/sdk', '@hey-api/client-fetch'],
});
