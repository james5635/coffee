import { fireEvent, render, screen, waitFor } from '@testing-library/angular';
import { Router } from '@angular/router';
import { beforeEach, describe, expect, it, vi } from 'vitest';
import { AuthError, AuthService } from '../../services/auth.service';
import { LoginScreenService } from '../../services/login-screen.service';
import { LoginComponent } from './login.component';

describe('LoginComponent', () => {
  let auth: { login: ReturnType<typeof vi.fn>; register: ReturnType<typeof vi.fn> };
  let router: { navigate: ReturnType<typeof vi.fn> };
  let loginScreen: { activeImage: ReturnType<typeof vi.fn> };

  beforeEach(() => {
    auth = {
      login: vi.fn().mockResolvedValue({ accessToken: 'access' }),
      register: vi.fn().mockResolvedValue({ id: '1' }),
    };
    router = { navigate: vi.fn().mockResolvedValue(true) };
    loginScreen = { activeImage: vi.fn().mockResolvedValue(null) };
  });

  async function setup() {
    return render(LoginComponent, {
      providers: [
        { provide: AuthService, useValue: auth },
        { provide: Router, useValue: router },
        { provide: LoginScreenService, useValue: loginScreen },
      ],
    });
  }

  function fillForm(email: string, password: string) {
    fireEvent.input(screen.getByLabelText('Email'), { target: { value: email } });
    fireEvent.input(screen.getByLabelText('Password'), { target: { value: password } });
  }

  it('shows the active login-screen photo as a full-screen backdrop', async () => {
    loginScreen.activeImage.mockResolvedValue({
      id: '1',
      imageUrl: '/login-screen/hero.png',
      altText: '',
      isActive: true,
      createdAt: '2026-01-01T00:00:00Z',
    });
    await setup();
    await waitFor(() => expect(screen.getByRole('img')).toBeTruthy());
    expect(screen.getByRole('img').getAttribute('src')).toBe('/login-screen/hero.png');
  });

  it('falls back to the gradient when no active image exists', async () => {
    await setup();
    expect(screen.queryByRole('img')).toBeNull();
    expect(screen.getByRole('button', { name: 'Sign in' })).toBeTruthy();
  });

  it('signs in and navigates to the workspace', async () => {
    await setup();
    fillForm('admin@coffee.local', 'password123');
    fireEvent.click(screen.getByRole('button', { name: 'Sign in' }));

    await waitFor(() => expect(auth.login).toHaveBeenCalledWith('admin@coffee.local', 'password123'));
    expect(router.navigate).toHaveBeenCalledWith(['/']);
  });

  it('shows an invalid-credentials message', async () => {
    auth.login.mockRejectedValue(new AuthError('UNAUTHENTICATED'));
    await setup();
    fillForm('admin@coffee.local', 'wrong');
    fireEvent.click(screen.getByRole('button', { name: 'Sign in' }));

    expect(await screen.findByText('Invalid email or password.')).toBeTruthy();
    expect(router.navigate).not.toHaveBeenCalled();
  });

  it('creates an account and returns to sign in', async () => {
    await setup();
    fireEvent.click(screen.getByRole('button', { name: 'Create account' }));
    fireEvent.input(screen.getByLabelText('Display name'), { target: { value: 'Cara' } });
    fillForm('cara@coffee.local', 'password123');
    fireEvent.click(screen.getByRole('button', { name: 'Create account' }));

    await waitFor(() =>
      expect(auth.register).toHaveBeenCalledWith({
        email: 'cara@coffee.local',
        password: 'password123',
        displayName: 'Cara',
      }),
    );
    expect(await screen.findByText('Account created. Sign in to continue.')).toBeTruthy();
  });
});
