import { createHmac, timingSafeEqual } from 'node:crypto';
import type { Request, Response } from 'express';
import { createOpenAICompatible } from '@ai-sdk/openai-compatible';
import type { LanguageModel } from 'ai';
import {
  convertToModelMessages,
  isStepCount,
  pipeUIMessageStreamToResponse,
  safeValidateUIMessages,
  streamText,
  toUIMessageStream,
} from 'ai';
import { createMenuCoffeeTool, DEFAULT_BACKEND_URL } from './menu-tool';

const MAX_MESSAGES = 50;
const MAX_TOTAL_TEXT = 100_000;

const SYSTEM_INSTRUCTIONS =
  'You are the koffchak coffee shop assistant for shop admins. ' +
  'Answer concisely and helpfully about coffee shop operations, menu, orders, ' +
  'and staff workflow. Use the listMenuCoffee tool for questions about the ' +
  'menu, coffee drinks, prices, or availability. Never invent sales figures, ' +
  'prices, menu items, or customer data; say when information is not available.';

export interface ChatApiOptions {
  /** Overrides for the JWT verification secrets (default: process.env). */
  jwtSecret?: string;
  jwtIssuer?: string;
  jwtAudience?: string;
  /** Overrides for the OpenAI-compatible provider config (default: process.env). */
  providerName?: string;
  providerApiKey?: string;
  providerUrl?: string;
  modelName?: string;
  /** Backend base URL for the chat tools (default: BACKEND_URL env or local dev address). */
  backendUrl?: string;
  /** Model injection seam for tests; production uses `@ai-sdk/openai-compatible`. */
  model?: LanguageModel;
}

interface AccessClaims {
  sub?: unknown;
  iat?: unknown;
  exp?: unknown;
  iss?: unknown;
  aud?: unknown;
  roles?: unknown;
}

/** Returns the bearer token from an Authorization header, or null. */
function bearerToken(header: string | undefined): string | null {
  if (!header) {
    return null;
  }
  const match = /^Bearer (\S+)$/.exec(header.trim());
  return match?.[1] ?? null;
}

/**
 * Verifies an HS256 access JWT against the backend's signing rules
 * (signature, issuer, audience, expiry and positive subject).
 * Returns the decoded claims, or null when the token is invalid.
 */
function verifyAccessToken(
  token: string,
  secret: string,
  issuer: string,
  audience: string,
): AccessClaims | null {
  const segments = token.split('.');
  if (segments.length !== 3) {
    return null;
  }
  try {
    const expected = createHmac('sha256', secret)
      .update(`${segments[0]}.${segments[1]}`)
      .digest();
    const provided = Buffer.from(segments[2], 'base64url');
    if (provided.length !== expected.length || !timingSafeEqual(provided, expected)) {
      return null;
    }
    const payload = JSON.parse(Buffer.from(segments[1], 'base64url').toString('utf8')) as unknown;
    if (typeof payload !== 'object' || payload === null || Array.isArray(payload)) {
      return null;
    }
    const claims = payload as AccessClaims;
    if (
      typeof claims.sub !== 'number' ||
      claims.sub <= 0 ||
      claims.iss !== issuer ||
      claims.aud !== audience ||
      typeof claims.exp !== 'number' ||
      Math.floor(Date.now() / 1000) >= claims.exp
    ) {
      return null;
    }
    return claims;
  } catch {
    return null;
  }
}

/** Checks whether the decoded claims carry the admin role. */
function isAdmin(claims: AccessClaims): boolean {
  return Array.isArray(claims.roles) && claims.roles.includes('admin');
}

/** Total text across all UI message parts, to bound prompt size. */
function totalTextLength(messages: { parts: Array<{ type: string; text?: unknown }> }[]): number {
  let total = 0;
  for (const message of messages) {
    for (const part of message.parts) {
      if (part.type === 'text' && typeof part.text === 'string') {
        total += part.text.length;
      }
    }
  }
  return total;
}

/** Creates the Express handler for `POST /api/chat`. */
export function createChatHandler(options: ChatApiOptions = {}) {
  return async function chatHandler(req: Request, res: Response): Promise<void> {
    const jwtSecret = options.jwtSecret ?? process.env['JWT_SECRET'];
    const jwtIssuer = options.jwtIssuer ?? process.env['JWT_ISSUER'];
    const jwtAudience = options.jwtAudience ?? process.env['JWT_AUDIENCE'];
    const providerName = options.providerName ?? process.env['PROVIDER_NAME'];
    const providerApiKey = options.providerApiKey ?? process.env['PROVIDER_API_KEY'];
    const providerUrl = options.providerUrl ?? process.env['PROVIDER_URL'];
    const modelName = options.modelName ?? process.env['MODEL_NAME'];
    const backendUrl = options.backendUrl ?? process.env['BACKEND_URL'] ?? DEFAULT_BACKEND_URL;

    const token = bearerToken(req.header('authorization'));
    if (!token || !jwtSecret || !jwtIssuer || !jwtAudience) {
      res.status(401).type('text/plain').send('Authentication required');
      return;
    }
    const claims = verifyAccessToken(token, jwtSecret, jwtIssuer, jwtAudience);
    if (!claims) {
      res.status(401).type('text/plain').send('Invalid or expired access token');
      return;
    }
    if (!isAdmin(claims)) {
      res.status(403).type('text/plain').send('Admin role required');
      return;
    }
    if (!providerName || !providerApiKey || !providerUrl || !modelName) {
      res.status(503).type('text/plain').send('Chat is not configured');
      return;
    }

    const validation = await safeValidateUIMessages({ messages: req.body?.['messages'] });
    if (!validation.success || validation.data.length === 0) {
      res.status(400).type('text/plain').send('Invalid messages');
      return;
    }
    if (validation.data.length > MAX_MESSAGES || totalTextLength(validation.data) > MAX_TOTAL_TEXT) {
      res.status(413).type('text/plain').send('Conversation too large');
      return;
    }

    try {
      const model =
        options.model ??
        createOpenAICompatible({
          name: providerName,
          apiKey: providerApiKey,
          baseURL: providerUrl,
        })(modelName);
      const abortController = new AbortController();
      res.on('close', () => {
        if (!res.writableEnded) {
          abortController.abort();
        }
      });
      const result = streamText({
        model,
        instructions: SYSTEM_INSTRUCTIONS,
        messages: await convertToModelMessages(validation.data),
        tools: {
          listMenuCoffee: createMenuCoffeeTool({
            backendUrl,
            accessToken: token,
          }),
        },
        stopWhen: isStepCount(2),
        abortSignal: abortController.signal,
      });
      await pipeUIMessageStreamToResponse({
        response: res,
        stream: toUIMessageStream({ stream: result.stream }),
      });
    } catch (error) {
      console.error('chat stream failed', error);
      if (!res.headersSent) {
        res.status(500).type('text/plain').send('Chat request failed');
      } else if (!res.writableEnded) {
        res.end();
      }
    }
  };
}
