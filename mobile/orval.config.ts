import { defineConfig } from 'orval';

export default defineConfig({
  kvartirnik: {
    input: {
      target: '../backend/api/openapi.yaml',
    },
    output: {
      mode: 'tags-split',
      target: './src/api/generated/kvartirnik.ts',
      schemas: './src/api/generated/models',
      client: 'fetch',
      clean: true,
      baseUrl: {
        runtime: 'getApiBaseUrl()',
        imports: [{ name: 'getApiBaseUrl', importPath: '@/api/base-url' }],
      },
      override: {
        mutator: {
          path: './src/api/mutator.ts',
          name: 'apiFetch',
        },
      },
    },
  },
});
