import type { InputFiltersOptions, Options } from 'orval'
import { defineConfig } from 'orval'

const service = (name: string, filters: InputFiltersOptions, baseUrl?: string): Options => ({
  input: { target: `apps/${name}/docs/openapi.json`, filters },
  output: {
    target: `packages/queries/${name}/index.ts`,
    schemas: { path: `packages/models/${name}`, type: 'zod', mode: 'single', importPath: `@tandem/models/${name}` },
    schemaFileExtension: '.ts',
    client: 'vue-query',
    baseUrl,
    packageJson: 'packages/queries/package.json',
    clean: true,
    override: { fetch: { includeHttpResponseReturnType: false, forceSuccessResponse: true } },
  },
})

export default defineConfig({
  api: service('api', { mode: 'exclude', operationIds: ['health', 'login', 'callback'] }),
})
