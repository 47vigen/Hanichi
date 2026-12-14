import {defineConfig} from 'orval';

// Generated from ../api/openapi.yaml by `pnpm gen` (or `make gen` at the repo root).
// Output lives in app/modules/API/Proxy — never edit it by hand.
const input = {target: '../api/openapi.yaml'};

export default defineConfig({
  hanichishi: {
    input,
    output: {
      mode: 'tags-split',
      target: 'app/modules/API/Proxy/endpoints',
      schemas: 'app/modules/API/Proxy/types',
      client: 'react-query',
      httpClient: 'fetch',
      baseUrl: '/api',
      mock: true,
      clean: true,
      formatter: 'prettier',
      override: {
        mutator: {path: 'app/libs/Http/customFetch.ts', name: 'customFetch'}
      }
    }
  },
  hanichishiZod: {
    input,
    output: {
      mode: 'tags-split',
      client: 'zod',
      target: 'app/modules/API/Proxy/zod',
      fileExtension: '.zod.ts',
      clean: true,
      formatter: 'prettier'
    }
  }
});
