import type { InputFiltersOptions, Options } from 'orval'
import { defineConfig } from 'orval'

const service = (name: string, filters: InputFiltersOptions): Options => ({
  input: { target: `apps/${name}/docs/openapi.json`, filters },
  output: {
    mode: 'tags-split',
    target: `packages/queries/${name}/index.ts`,
    schemas: { path: `packages/models/${name}`, type: 'zod', mode: 'single', importPath: `@tandem/models/${name}` },
    schemaFileExtension: '.ts',
    client: 'vue-query',
    packageJson: 'packages/queries/package.json',
    clean: true,
    override: { fetch: { includeHttpResponseReturnType: false, forceSuccessResponse: true } },
  },
})

export default defineConfig({
  api: service('api', { mode: 'exclude', tags: ['applications', 'plugin'], operationIds: ['health', 'login', 'callback', 'link'] }),
})
