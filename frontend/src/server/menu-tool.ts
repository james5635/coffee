import { jsonSchema, tool } from 'ai';

export const DEFAULT_BACKEND_URL = 'http://127.0.0.1:8030';

const MENU_COFFEE_QUERY = `
  query ChatMenuCoffee($includeUnavailable: Boolean) {
    categories(includeInactive: true) {
      id
      name
      isActive
    }
    products(includeUnavailable: $includeUnavailable) {
      id
      categoryId
      name
      description
      price
      sku
      isAvailable
      isArchived
      modifierGroups {
        name
        modifiers {
          name
          priceDelta
        }
      }
    }
  }
`;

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

interface CategoryNode {
  id: string;
  name: string;
  isActive: boolean;
}

interface ProductNode {
  categoryId: string | null;
  name: string;
  description: string;
  price: string;
  sku: string | null;
  isAvailable: boolean;
  isArchived: boolean;
  modifierGroups: {
    name: string;
    modifiers: { name: string; priceDelta: string }[];
  }[];
}

interface GraphQLResponse {
  data?: { categories?: CategoryNode[]; products?: ProductNode[] };
  errors?: { message: string }[];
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

/** Creates the AI SDK tool that queries the live backend menu. */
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
      const fetchFn = config.fetchFn ?? globalThis.fetch;

      let response: Response;
      try {
        response = await fetchFn(endpoint, {
          method: 'POST',
          headers: {
            'content-type': 'application/json',
            authorization: `Bearer ${config.accessToken}`,
          },
          body: JSON.stringify({
            query: MENU_COFFEE_QUERY,
            variables: { includeUnavailable: input.includeUnavailable ?? false },
          }),
          signal: options?.abortSignal,
        });
      } catch {
        return { error: 'Menu service is unreachable', products: [] };
      }

      if (!response.ok) {
        return { error: `Menu service returned ${response.status}`, products: [] };
      }

      let payload: GraphQLResponse;
      try {
        payload = (await response.json()) as GraphQLResponse;
      } catch {
        return { error: 'Menu service returned an invalid response', products: [] };
      }
      if (payload.errors?.length) {
        return { error: payload.errors.map((e) => e.message).join('; '), products: [] };
      }

      const categories = payload.data?.categories ?? [];
      const categoryNames = new Map(categories.map((category) => [category.id, category.name]));
      const categoryFilter = input.category?.trim().toLowerCase();
      const products = (payload.data?.products ?? [])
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
        categories: categories.map((category) => ({
          name: category.name,
          isActive: category.isActive,
        })),
        products,
      };
    },
  });
}
