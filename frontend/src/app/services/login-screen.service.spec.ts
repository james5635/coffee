import { TestBed } from '@angular/core/testing';
import { beforeEach, describe, expect, it, vi } from 'vitest';
import { AuthService } from './auth.service';
import { AuthStateService } from './auth-state.service';
import { GraphQLService } from './graphql.service';
import { LoginScreenService, MAX_LOGIN_SCREEN_IMAGE_SIZE } from './login-screen.service';

describe('LoginScreenService', () => {
  let graphql: { query: ReturnType<typeof vi.fn> };
  let auth: { query: ReturnType<typeof vi.fn> };
  let authState: { accessToken: ReturnType<typeof vi.fn> };
  let service: LoginScreenService;

  beforeEach(() => {
    graphql = { query: vi.fn().mockResolvedValue({ data: { activeLoginScreenImage: null } }) };
    auth = { query: vi.fn() };
    authState = { accessToken: vi.fn().mockReturnValue('token-123') };
    TestBed.configureTestingModule({
      providers: [
        { provide: GraphQLService, useValue: graphql },
        { provide: AuthService, useValue: auth },
        { provide: AuthStateService, useValue: authState },
      ],
    });
    service = TestBed.inject(LoginScreenService);
  });

  it('returns null when no active image exists', async () => {
    expect(await service.activeImage()).toBeNull();
  });

  it('returns null instead of throwing when the active-image fetch fails', async () => {
    graphql.query.mockRejectedValueOnce(new Error('network'));
    expect(await service.activeImage()).toBeNull();
  });

  it('uploads via the GraphQL multipart spec with the bearer token', async () => {
    const fetchMock = vi.fn().mockResolvedValue({
      json: vi.fn().mockResolvedValue({
        data: {
          uploadLoginScreenImage: {
            id: '1',
            imageUrl: '/login-screen/hero.png',
            altText: '',
            isActive: true,
            createdAt: '2026-01-01T00:00:00Z',
          },
        },
      }),
    });
    vi.stubGlobal('fetch', fetchMock);
    try {
      const image = await service.upload(new File(['x'], 'hero.png', { type: 'image/png' }));
      expect(image.imageUrl).toBe('/login-screen/hero.png');
      const [url, init] = fetchMock.mock.calls[0] as [string, RequestInit];
      expect(url).toBe('/query');
      expect((init.headers as Record<string, string>)['Authorization']).toBe('Bearer token-123');
      const body = init.body as FormData;
      expect(JSON.parse(body.get('map') as string)).toEqual({ '1': ['variables.file'] });
      expect(body.get('1')).toBeInstanceOf(File);
    } finally {
      vi.unstubAllGlobals();
    }
  });

  it('rejects oversized files before sending', async () => {
    const big = new File([new Uint8Array(MAX_LOGIN_SCREEN_IMAGE_SIZE + 1)], 'big.png', {
      type: 'image/png',
    });
    await expect(service.upload(big)).rejects.toThrow(/5 MiB/);
  });

  it('lists images through the auth-aware query', async () => {
    auth.query.mockResolvedValue({
      data: {
        loginScreenImages: [
          {
            id: '1',
            imageUrl: '/login-screen/a.png',
            altText: '',
            isActive: true,
            createdAt: '2026-01-01T00:00:00Z',
          },
        ],
      },
    });
    expect((await service.list()).length).toBe(1);
  });
});
