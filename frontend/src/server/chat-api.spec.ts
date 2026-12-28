import { createHmac } from 'node:crypto';
import express from 'express';
import type { Server } from 'node:http';
import { MockLanguageModelV4, simulateReadableStream } from 'ai/test';
import { afterEach, describe, expect, it, vi } from 'vitest';
import { createChatHandler, type ChatApiOptions } from './chat-api';

interface TestClaims {
  sub?: number;
  iat?: number;
  exp?: number;
  iss?: string;
  aud?: string;
  roles?: string[];
  permissions?: string[];
}

function signToken(claims: TestClaims, secret = 'test-jwt-secret'): string {
  const encode = (value: object) => Buffer.from(JSON.stringify(value)).toString('base64url');
  const signingInput = `${encode({ alg: 'HS256', typ: 'JWT' })}.${encode(claims)}`;
  const signature = createHmac('sha256', secret).update(signingInput).digest('base64url');
  return `${signingInput}.${signature}`;
}

function adminToken(overrides: TestClaims = {}): string {
  return signToken({
    sub: 1,
    iat: Math.floor(Date.now() / 1000),
    exp: Math.floor(Date.now() / 1000) + 900,
    iss: 'coffee',
    aud: 'coffee-api',
    roles: ['admin'],
    ...overrides,
  });
}

type MockStreamResult = Awaited<ReturnType<MockLanguageModelV4['doStream']>>;
type MockStreamPart = MockStreamResult['stream'] extends ReadableStream<infer T> ? T : never;

function mockModel(): MockLanguageModelV4 {
  return new MockLanguageModelV4({
    provider: 'test',
    modelId: 'test-model',
    doStream: async (): Promise<MockStreamResult> => ({
      stream: simulateReadableStream<MockStreamPart>({
        chunks: [
          { type: 'text-start', id: 't1' },
          { type: 'text-delta', id: 't1', delta: 'Fresh espresso is ready.' },
          { type: 'text-end', id: 't1' },
          {
            type: 'finish',
            finishReason: { unified: 'stop', raw: 'stop' },
            usage: {
              inputTokens: { total: 5, noCache: 5, cacheRead: 0, cacheWrite: 0 },
              outputTokens: { total: 4, text: 4, reasoning: 0 },
            },
          },
        ],
      }),
    }),
  });
}

describe('POST /api/chat', () => {
  let server: Server | undefined;
  let url = '';

  async function start(options: ChatApiOptions = {}): Promise<void> {
    if (server) {
      await new Promise<void>((resolve) => server?.close(() => resolve()));
    }
    const app = express();
    app.post('/api/chat', express.json({ limit: '1mb' }), createChatHandler(options));
    await new Promise<void>((resolve) => {
      server = app.listen(0, '127.0.0.1', () => resolve());
    });
    const address = server?.address();
    if (!address || typeof address === 'string') {
      throw new Error('failed to bind test server');
    }
    url = `http://127.0.0.1:${address.port}/api/chat`;
  }

  afterEach(async () => {
    await new Promise<void>((resolve) => server?.close(() => resolve()));
    server = undefined;
  });

  const baseOptions: ChatApiOptions = {
    jwtSecret: 'test-jwt-secret',
    jwtIssuer: 'coffee',
    jwtAudience: 'coffee-api',
    providerName: 'test-provider',
    providerApiKey: 'test-provider-key',
    providerUrl: 'https://provider.test/v1',
    modelName: 'test-model',
    model: mockModel(),
  };

  const body = {
    messages: [{ id: 'u1', role: 'user', parts: [{ type: 'text', text: 'What is fresh?' }] }],
  };

  it('rejects requests without a bearer token', async () => {
    await start(baseOptions);
    const response = await fetch(url, {
      method: 'POST',
      headers: { 'content-type': 'application/json' },
      body: JSON.stringify(body),
    });
    expect(response.status).toBe(401);
    expect(await response.text()).toBe('Authentication required');
  });

  it('rejects tokens with a bad signature, expiry or issuer/audience', async () => {
    await start(baseOptions);
    const tokens = [
      signToken({ sub: 1, exp: 9999999999, iss: 'coffee', aud: 'coffee-api' }, 'wrong-secret'),
      adminToken({ exp: Math.floor(Date.now() / 1000) - 10 }),
      adminToken({ iss: 'other' }),
      adminToken({ aud: 'other' }),
      'not-a-jwt',
    ];
    for (const token of tokens) {
      const response = await fetch(url, {
        method: 'POST',
        headers: { 'content-type': 'application/json', authorization: `Bearer ${token}` },
        body: JSON.stringify(body),
      });
      expect(response.status).toBe(401);
    }
  });

  it('rejects non-admin users', async () => {
    await start(baseOptions);
    const response = await fetch(url, {
      method: 'POST',
      headers: {
        'content-type': 'application/json',
        authorization: `Bearer ${adminToken({ roles: ['barista'] })}`,
      },
      body: JSON.stringify(body),
    });
    expect(response.status).toBe(403);
    expect(await response.text()).toBe('Admin role required');
  });

  it('rejects malformed message payloads', async () => {
    await start(baseOptions);
    for (const payload of [
      {},
      { messages: 'nope' },
      { messages: [{ id: 'u1', role: 'user', parts: [{ type: 'unknown' }] }] },
    ]) {
      const response = await fetch(url, {
        method: 'POST',
        headers: { 'content-type': 'application/json', authorization: `Bearer ${adminToken()}` },
        body: JSON.stringify(payload),
      });
      expect(response.status).toBe(400);
    }
  });

  it('rejects oversized conversations', async () => {
    await start(baseOptions);
    const messages = Array.from({ length: 100 }, (_, index) => ({
      id: `u${index}`,
      role: 'user',
      parts: [{ type: 'text', text: 'hello' }],
    }));
    const response = await fetch(url, {
      method: 'POST',
      headers: { 'content-type': 'application/json', authorization: `Bearer ${adminToken()}` },
      body: JSON.stringify({ messages }),
    });
    expect(response.status).toBe(413);
  });

  it('returns 503 when any provider or model setting is missing', async () => {
    vi.stubEnv('PROVIDER_NAME', '');
    vi.stubEnv('PROVIDER_API_KEY', '');
    vi.stubEnv('PROVIDER_URL', '');
    vi.stubEnv('MODEL_NAME', '');
    try {
      for (const options of [
        { ...baseOptions, providerName: undefined },
        { ...baseOptions, providerApiKey: undefined },
        { ...baseOptions, providerUrl: undefined },
        { ...baseOptions, modelName: undefined },
      ]) {
        await start(options);
        const response = await fetch(url, {
          method: 'POST',
          headers: { 'content-type': 'application/json', authorization: `Bearer ${adminToken()}` },
          body: JSON.stringify(body),
        });
        expect(response.status).toBe(503);
        expect(await response.text()).toBe('Chat is not configured');
      }
    } finally {
      vi.unstubAllEnvs();
    }
  });

  it('streams a UI message stream for an admin', async () => {
    await start(baseOptions);
    const response = await fetch(url, {
      method: 'POST',
      headers: { 'content-type': 'application/json', authorization: `Bearer ${adminToken()}` },
      body: JSON.stringify(body),
    });
    expect(response.status).toBe(200);
    expect(response.headers.get('content-type')).toContain('text/event-stream');
    const text = await response.text();
    expect(text).toContain('Fresh espresso is ready.');
    expect(text).toContain('"type":"text-delta"');
  });

  it('uses environment configuration when options are omitted', async () => {
    vi.stubEnv('JWT_SECRET', 'test-jwt-secret');
    vi.stubEnv('JWT_ISSUER', 'coffee');
    vi.stubEnv('JWT_AUDIENCE', 'coffee-api');
    vi.stubEnv('PROVIDER_NAME', 'test-provider');
    vi.stubEnv('PROVIDER_API_KEY', 'test-provider-key');
    vi.stubEnv('PROVIDER_URL', 'https://provider.test/v1');
    vi.stubEnv('MODEL_NAME', 'test-model');
    try {
      await start({ model: mockModel() });
      const response = await fetch(url, {
        method: 'POST',
        headers: { 'content-type': 'application/json', authorization: `Bearer ${adminToken()}` },
        body: JSON.stringify(body),
      });
      expect(response.status).toBe(200);
      expect(await response.text()).toContain('Fresh espresso is ready.');
    } finally {
      vi.unstubAllEnvs();
    }
  });

  it('sends MODEL_NAME and PROVIDER_API_KEY to PROVIDER_URL when using the compatible provider', async () => {
    const realFetch = globalThis.fetch;
    let upstream: { url: string; authorization: string | null; model: unknown } | undefined;
    const upstreamFetch = vi.fn(async (input: RequestInfo | URL, init?: RequestInit) => {
      const request = input instanceof Request ? input : new Request(input, init);
      upstream = {
        url: request.url,
        authorization: request.headers.get('authorization'),
        model: (JSON.parse(await request.text()) as { model?: unknown }).model,
      };
      const chunks = [
        {
          id: 'cmpl-1',
          model: 'test-model',
          choices: [
            { index: 0, delta: { role: 'assistant', content: 'Fresh espresso is ready.' } },
          ],
        },
        {
          id: 'cmpl-1',
          model: 'test-model',
          choices: [{ index: 0, delta: {}, finish_reason: 'stop' }],
        },
      ];
      return new Response(
        `${chunks.map((c) => `data: ${JSON.stringify(c)}\n\n`).join('')}data: [DONE]\n\n`,
        {
          status: 200,
          headers: { 'content-type': 'text/event-stream' },
        },
      );
    });

    vi.stubEnv('JWT_SECRET', 'test-jwt-secret');
    vi.stubEnv('JWT_ISSUER', 'coffee');
    vi.stubEnv('JWT_AUDIENCE', 'coffee-api');
    vi.stubEnv('PROVIDER_NAME', 'test-provider');
    vi.stubEnv('PROVIDER_API_KEY', 'test-provider-key');
    vi.stubEnv('PROVIDER_URL', 'https://provider.test/v1');
    vi.stubEnv('MODEL_NAME', 'test-model');
    vi.stubGlobal('fetch', upstreamFetch);
    try {
      await start();
      const response = await realFetch(url, {
        method: 'POST',
        headers: { 'content-type': 'application/json', authorization: `Bearer ${adminToken()}` },
        body: JSON.stringify(body),
      });
      expect(response.status).toBe(200);
      expect(await response.text()).toContain('Fresh espresso is ready.');
      expect(upstream).toEqual({
        url: 'https://provider.test/v1/chat/completions',
        authorization: 'Bearer test-provider-key',
        model: 'test-model',
      });
    } finally {
      vi.unstubAllEnvs();
      vi.unstubAllGlobals();
    }
  });

  it('lets the model call listMenuCoffee and answer from live GraphQL menu data', async () => {
    const realFetch = globalThis.fetch;
    const token = adminToken();
    let graphql: { url: string; authorization: string | null; variables: unknown } | undefined;
    const usage = {
      inputTokens: { total: 5, noCache: 5, cacheRead: 0, cacheWrite: 0 },
      outputTokens: { total: 4, text: 4, reasoning: 0 },
    };
    let step = 0;
    const model = new MockLanguageModelV4({
      provider: 'test',
      modelId: 'test-model',
      doStream: async (): Promise<MockStreamResult> => {
        step++;
        const chunks: MockStreamPart[] =
          step === 1
            ? [
                { type: 'tool-input-start', id: 'call-1', toolName: 'listMenuCoffee' },
                { type: 'tool-input-delta', id: 'call-1', delta: '{"category":"Coffee"}' },
                { type: 'tool-input-end', id: 'call-1' },
                {
                  type: 'tool-call',
                  toolCallId: 'call-1',
                  toolName: 'listMenuCoffee',
                  input: '{"category":"Coffee"}',
                },
                {
                  type: 'finish',
                  finishReason: { unified: 'tool-calls', raw: 'tool_calls' },
                  usage,
                },
              ]
            : [
                { type: 'text-start', id: 't1' },
                { type: 'text-delta', id: 't1', delta: 'Espresso is 2.50.' },
                { type: 'text-end', id: 't1' },
                { type: 'finish', finishReason: { unified: 'stop', raw: 'stop' }, usage },
              ];
        return { stream: simulateReadableStream<MockStreamPart>({ chunks }) };
      },
    });
    const menuFetch = vi.fn(async (input: RequestInfo | URL, init?: RequestInit) => {
      const request = input instanceof Request ? input : new Request(input, init);
      const parsed = JSON.parse(await request.text()) as { variables?: unknown };
      graphql = {
        url: request.url,
        authorization: request.headers.get('authorization'),
        variables: parsed.variables,
      };
      return new Response(
        JSON.stringify({
          data: {
            categories: [{ id: 'c1', name: 'Coffee', isActive: true }],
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
                modifierGroups: [],
              },
            ],
          },
        }),
        { status: 200, headers: { 'content-type': 'application/json' } },
      );
    });

    vi.stubEnv('BACKEND_URL', 'https://coffee.internal:8030');
    vi.stubGlobal('fetch', menuFetch);
    try {
      await start({ ...baseOptions, model });
      const response = await realFetch(url, {
        method: 'POST',
        headers: { 'content-type': 'application/json', authorization: `Bearer ${token}` },
        body: JSON.stringify(body),
      });
      expect(response.status).toBe(200);
      const text = await response.text();
      expect(text).toContain('Espresso is 2.50.');
      expect(text).toContain(
        '"type":"tool-input-available","toolCallId":"call-1","toolName":"listMenuCoffee"',
      );
      expect(text).toContain('"type":"tool-output-available"');
      expect(step).toBe(2);
      expect(graphql).toEqual({
        url: 'https://coffee.internal:8030/query',
        authorization: `Bearer ${token}`,
        variables: { includeUnavailable: false },
      });
    } finally {
      vi.unstubAllEnvs();
      vi.unstubAllGlobals();
    }
  });
});
