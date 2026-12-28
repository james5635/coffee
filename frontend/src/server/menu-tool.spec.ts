import { asSchema } from 'ai';
import { describe, expect, it, vi } from 'vitest';
import { createMenuCoffeeTool } from './menu-tool';

interface GraphQLPayload {
  query?: string;
  variables?: Record<string, unknown>;
}

const menuResponse = {
  data: {
    categories: [
      { id: 'c1', name: 'Coffee', isActive: true },
      { id: 'c2', name: 'Bakery', isActive: true },
    ],
    products: [
      {
        id: 'p1',
        categoryId: 'c1',
        name: 'Espresso',
        description: 'Double shot of house espresso',
        price: '2.50',
        sku: 'DRINK-ESP',
        isAvailable: true,
        isArchived: false,
        modifierGroups: [{ name: 'Milk', modifiers: [{ name: 'Oat', priceDelta: '0.50' }] }],
      },
      {
        id: 'p2',
        categoryId: 'c2',
        name: 'Croissant',
        description: 'Butter croissant',
        price: '3.00',
        sku: 'FOOD-CRO',
        isAvailable: true,
        isArchived: false,
        modifierGroups: [],
      },
    ],
  },
};

function graphqlResponse(body: unknown, status = 200): Response {
  return new Response(JSON.stringify(body), {
    status,
    headers: { 'content-type': 'application/json' },
  });
}

async function executeTool(
  input: unknown,
  config: Omit<
    Parameters<typeof createMenuCoffeeTool>[0],
    'accessToken' | 'backendUrl' | 'fetchFn'
  > = {},
) {
  const fetchMock = vi.fn(async (_url: string | URL | Request, _init?: RequestInit) =>
    graphqlResponse(menuResponse),
  );
  const tool = createMenuCoffeeTool({
    backendUrl: 'http://127.0.0.1:8030',
    accessToken: 'admin-token',
    fetchFn: fetchMock,
    ...config,
  });
  const result = await tool.execute?.(input as never, {
    toolCallId: 'call-1',
    messages: [],
    context: {},
    abortSignal: new AbortController().signal,
  });
  return { result, fetchMock };
}

describe('createMenuCoffeeTool', () => {
  it('queries GraphQL with the caller token and maps the coffee menu compactly', async () => {
    const { result, fetchMock } = await executeTool({});
    expect(fetchMock).toHaveBeenCalledTimes(1);
    const [url, init] = fetchMock.mock.calls[0];
    expect(url).toBe('http://127.0.0.1:8030/query');
    expect(new Headers(init?.headers as HeadersInit).get('authorization')).toBe(
      'Bearer admin-token',
    );
    const body = JSON.parse(init?.body as string) as GraphQLPayload;
    expect(body.query).toContain('query ChatMenuCoffee');
    expect(body.variables).toEqual({ includeUnavailable: false });
    expect(result).toEqual({
      categories: [
        { name: 'Coffee', isActive: true },
        { name: 'Bakery', isActive: true },
      ],
      products: [
        {
          name: 'Espresso',
          category: 'Coffee',
          description: 'Double shot of house espresso',
          price: '2.50',
          sku: 'DRINK-ESP',
          isAvailable: true,
          isArchived: false,
          modifierGroups: [{ name: 'Milk', modifiers: [{ name: 'Oat', priceDelta: '0.50' }] }],
        },
        {
          name: 'Croissant',
          category: 'Bakery',
          description: 'Butter croissant',
          price: '3.00',
          sku: 'FOOD-CRO',
          isAvailable: true,
          isArchived: false,
          modifierGroups: [],
        },
      ],
    });
  });

  it('filters by category name case-insensitively and forwards includeUnavailable', async () => {
    const { result, fetchMock } = await executeTool({
      category: 'coffee',
      includeUnavailable: true,
    });
    const body = JSON.parse(fetchMock.mock.calls[0][1]?.body as string) as GraphQLPayload;
    expect(body.variables).toEqual({ includeUnavailable: true });
    expect((result as { products: { name: string }[] }).products.map((p) => p.name)).toEqual([
      'Espresso',
    ]);
  });

  it('uses the configured backend URL and forwards cancellation to fetch', async () => {
    const abortController = new AbortController();
    let resolveFetch: ((response: Response) => void) | undefined;
    const fetchMock = vi.fn(
      (_input: RequestInfo | URL, _init?: RequestInit) =>
        new Promise<Response>((resolve) => {
          resolveFetch = resolve;
        }),
    );
    const tool = createMenuCoffeeTool({
      backendUrl: 'https://coffee.internal:8030/',
      accessToken: 'admin-token',
      fetchFn: fetchMock,
    });
    const pending = tool.execute?.(
      {},
      { toolCallId: 'call-1', messages: [], context: {}, abortSignal: abortController.signal },
    );
    await vi.waitFor(() => expect(fetchMock).toHaveBeenCalledTimes(1));
    expect(fetchMock.mock.calls[0][0]).toBe('https://coffee.internal:8030/query');
    const signal = fetchMock.mock.calls[0][1]?.signal;
    expect(signal).toBeInstanceOf(AbortSignal);
    abortController.abort();
    expect(signal?.aborted).toBe(true);
    resolveFetch?.(graphqlResponse(menuResponse));
    await pending;
  });

  it('returns an error message when GraphQL rejects the query', async () => {
    const tool = createMenuCoffeeTool({
      backendUrl: 'http://127.0.0.1:8030',
      accessToken: 'admin-token',
      fetchFn: vi.fn(async () => graphqlResponse({ errors: [{ message: 'Forbidden resource' }] })),
    });
    const result = await tool.execute?.({}, { toolCallId: 'call-1', messages: [], context: {} });
    expect(result).toEqual({ error: 'Forbidden resource', products: [] });
  });

  it('returns an error message when the backend is unreachable or returns HTTP error', async () => {
    const unreachable = createMenuCoffeeTool({
      backendUrl: 'http://127.0.0.1:8030',
      accessToken: 'admin-token',
      fetchFn: vi.fn(async () => {
        throw new Error('ECONNREFUSED');
      }),
    });
    expect(
      await unreachable.execute?.({}, { toolCallId: 'call-1', messages: [], context: {} }),
    ).toEqual({
      error: 'Menu service is unreachable',
      products: [],
    });

    const httpError = createMenuCoffeeTool({
      backendUrl: 'http://127.0.0.1:8030',
      accessToken: 'admin-token',
      fetchFn: vi.fn(async () => graphqlResponse({}, 503)),
    });
    expect(
      await httpError.execute?.({}, { toolCallId: 'call-1', messages: [], context: {} }),
    ).toEqual({
      error: 'Menu service returned 503',
      products: [],
    });
  });

  it('rejects invalid tool input via its schema validator', async () => {
    const tool = createMenuCoffeeTool({
      backendUrl: 'http://127.0.0.1:8030',
      accessToken: 'admin-token',
    });
    const validate = asSchema(tool.inputSchema).validate;
    expect(validate).toBeDefined();
    expect((await validate?.({ includeUnavailable: 'yes' }))?.success).toBe(false);
    expect(await validate?.({ category: 'Coffee', includeUnavailable: true })).toEqual({
      success: true,
      value: { category: 'Coffee', includeUnavailable: true },
    });
  });
});
