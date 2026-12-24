import type { CodegenConfig } from '@graphql-codegen/cli';

/**
 * Generates the typed GraphQL layer from the backend SDL.
 *
 * One output file holds everything: schema types, operation result/variable
 * types, typed document nodes and the Apollo Angular services.
 *
 * Run with `pnpm run codegen` (or `pnpm run codegen:watch`).
 * `pnpm run codegen:check` verifies the committed output is current; it also
 * runs as the `pretest` step so stale output fails `pnpm test`.
 */
const config: CodegenConfig = {
  schema: '../backend/graphql/schema/*.graphqls',
  documents: 'src/graphql/operations/**/*.graphql',
  generates: {
    'src/graphql/generated/graphql.ts': {
      plugins: [
        { typescript: { typesPrefix: 'Schema', onlyOperationTypes: true } },
        { 'typescript-operations': { enumType: 'enum' } },
        // Services only: typed-document-node emits the document constants.
        {
          'typescript-apollo-angular': {
            documentMode: 'external',
            importDocumentNodeExternallyFrom: './graphql',
            importOperationTypesFrom: 'Operations',
          },
        },
        'typed-document-node',
      ],
      config: {
        documentMode: 'documentNode',
        // Backend Decimal and Time scalars are formatted as strings on the wire.
        scalars: {
          Decimal: 'string',
          Time: 'string',
          Upload: 'unknown',
        },
      },
    },
  },
  ignoreNoDocuments: true,
};

export default config;
