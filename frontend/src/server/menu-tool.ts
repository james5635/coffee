import {
  ApolloClient,
  CombinedGraphQLErrors,
  HttpLink,
  InMemoryCache,
  ServerError,
  ServerParseError,
} from '@apollo/client/core';
import { jsonSchema, tool } from 'ai';
import {
  ChatMenuCoffeeDocument,
  type ChatMenuCoffeeQuery,
  type ChatMenuCoffeeQueryVariables,
} from '../graphql/generated/graphql';

export const DEFAULT_BACKEND_URL = 'http://127.0.0.1:8030';

interface MenuToolInput {
  category?: string;
  includeUnavailable?: boolean;
}

export interface MenuToolConfig {
  /** Backend base URL, resolved by the chat handler from BACKEND_URL. */
  backendUrl: string;
  /** Verified admin access token forwarded to the backend GraphQL API. */
  accessToken: string;
  /** Override for tests. */
  fetchFn?: typeof globalThis.fetch;
}

function validateInput(value: unknown) {
  if (typeof value !== 'object' || value === null || Array.isArray(value)) {
    return { success: false as const, error: new Error('Invalid tool input') };
  }
  const input = value as Record<string, unknown>;
  if (input['category'] !== undefined && typeof input['category'] !== 'string') {
    return { success: false as const, error: new Error('category must be a string') };
  }
  if (
    input['includeUnavailable'] !== undefined &&
    typeof input['includeUnavailable'] !== 'boolean'
  ) {
    return { success: false as const, error: new Error('includeUnavailable must be a boolean') };
  }
  return { success: true as const, value: input as MenuToolInput };
}

/** Describes a failed GraphQL query without leaking internal transport details. */
function describeQueryError(error: unknown): string {
  if (CombinedGraphQLErrors.is(error)) {
    return error.errors.map((item) => item.message).join('; ');
  }
  if (ServerError.is(error)) {
    return `Menu service returned ${error.statusCode}`;
  }
  if (ServerParseError.is(error)) {
    return 'Menu service returned an invalid response';
  }
  return 'Menu service is unreachable';
}

/** Creates the AI SDK tool that queries the live backend menu via Apollo Client. */
export function createMenuCoffeeTool(config: MenuToolConfig) {
  return tool({
    description:
      'List coffee shop menu items with category names, descriptions, prices, availability and modifier groups. ' +
      'Use this to answer questions about the menu, coffee drinks, prices, or what is available. ' +
      'Optionally filter by category name (e.g. "Coffee") or include unavailable items.',
    inputSchema: jsonSchema<MenuToolInput>(
      {
        type: 'object',
        properties: {
          category: { type: 'string', description: 'Category name to filter by, e.g. "Coffee".' },
          includeUnavailable: {
            type: 'boolean',
            description: 'Include unavailable or archived items (admin only).',
          },
        },
        additionalProperties: false,
      },
      { validate: validateInput },
    ),
    execute: async (input, options) => {
      const endpoint = `${config.backendUrl.replace(/\/+$/, '')}/query`;
      // Per-request client: bearer auth is caller-specific and menu data must
      // never be cached across admins.
      const client = new ApolloClient({
        link: new HttpLink({
          uri: endpoint,
          headers: { authorization: `Bearer ${config.accessToken}` },
          ...(config.fetchFn ? { fetch: config.fetchFn } : {}),
        }),
        cache: new InMemoryCache(),
        defaultOptions: { query: { fetchPolicy: 'no-cache' } },
      });

      let data: ChatMenuCoffeeQuery;
      try {
        const result = await client.query<ChatMenuCoffeeQuery, ChatMenuCoffeeQueryVariables>({
          query: ChatMenuCoffeeDocument,
          variables: { includeUnavailable: input.includeUnavailable ?? false },
          fetchPolicy: 'no-cache',
          context: { fetchOptions: { signal: options?.abortSignal } },
        });
        if (!result.data) {
          return { error: 'Menu service returned an invalid response', products: [] };
        }
        data = result.data;
      } catch (error) {
        return { error: describeQueryError(error), products: [] };
      }

      const categoryNames = new Map(
        data.categories.map((category) => [category.id, category.name]),
      );
      const categoryFilter = input.category?.trim().toLowerCase();
      const products = data.products
        .filter((product) => {
          if (!categoryFilter) {
            return true;
          }
          const productCategory = product.categoryId
            ? categoryNames.get(product.categoryId)
            : undefined;
          return productCategory?.toLowerCase() === categoryFilter;
        })
        .map((product) => ({
          name: product.name,
          category: product.categoryId ? (categoryNames.get(product.categoryId) ?? null) : null,
          description: product.description,
          price: product.price,
          sku: product.sku,
          isAvailable: product.isAvailable,
          isArchived: product.isArchived,
          modifierGroups: product.modifierGroups.map((group) => ({
            name: group.name,
            modifiers: group.modifiers.map((modifier) => ({
              name: modifier.name,
              priceDelta: modifier.priceDelta,
            })),
          })),
        }));

      return {
        categories: data.categories.map((category) => ({
          name: category.name,
          isActive: category.isActive,
        })),
        products,
      };
    },
  });
}
