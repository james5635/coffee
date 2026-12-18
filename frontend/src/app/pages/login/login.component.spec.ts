import { fireEvent, render, screen, waitFor } from '@testing-library/angular';
import { Router } from '@angular/router';
import { beforeEach, describe, expect, it, vi } from 'vitest';
import { AuthError, AuthService } from '../../services/auth.service';
import { LoginComponent } from './login.component';

describe('LoginComponent', () => {
  let auth: { login: ReturnType<typeof vi.fn>; register: ReturnType<typeof vi.fn> };
  let router: { navigate: ReturnType<typeof vi.fn> };

  beforeEach(() => {
    auth = {
      login: vi.fn().mockResolvedValue({ accessToken: 'access' }),
      register: vi.fn().mockResolvedValue({ id: '1' }),
    };
    router = { navigate: vi.fn().mockResolvedValue(true) };
  });

  async function setup() {
    return render(LoginComponent, {
      providers: [
        { provide: AuthService, useValue: auth },
        { provide: Router, useValue: router },
      ],
    });
  }

  function fillForm(email: string, password: string) {
    fireEvent.input(screen.getByLabelText('Email'), { target: { value: email } });
    fireEvent.input(screen.getByLabelText('Password'), { target: { value: password } });
  }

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
