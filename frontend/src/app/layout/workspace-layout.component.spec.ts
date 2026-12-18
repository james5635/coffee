import { Component } from '@angular/core';
import { fireEvent, render, screen, within } from '@testing-library/angular';
import { provideRouter } from '@angular/router';
import { MessageService } from '@openng/optimus-ui/api';
import { beforeEach, describe, expect, it, vi } from 'vitest';
import { AuthService } from '../services/auth.service';
import { AuthStateService } from '../services/auth-state.service';
import { ProfileService } from '../services/profile.service';
import { WorkspaceLayoutComponent } from './workspace-layout.component';

@Component({ selector: 'app-blank', template: '' })
class BlankComponent {}

describe('WorkspaceLayoutComponent', () => {
  let authState: {
    isAuthenticated: ReturnType<typeof vi.fn>;
    hasPermission: ReturnType<typeof vi.fn>;
    roles: ReturnType<typeof vi.fn>;
  };
  let auth: { logout: ReturnType<typeof vi.fn> };
  let profile: {
    profile: ReturnType<typeof vi.fn>;
    load: ReturnType<typeof vi.fn>;
    clear: ReturnType<typeof vi.fn>;
  };

  beforeEach(() => {
    authState = {
      isAuthenticated: vi.fn().mockReturnValue(true),
      hasPermission: vi.fn().mockImplementation((permission: string) => permission === 'payment.accept'),
      roles: vi.fn().mockReturnValue(['cashier']),
    };
    auth = { logout: vi.fn().mockResolvedValue(undefined) };
    profile = {
      profile: vi.fn().mockReturnValue({ displayName: 'Cass Cashier', roles: ['cashier'] }),
      load: vi.fn().mockResolvedValue(true),
      clear: vi.fn(),
    };
  });

  async function setup() {
    return render(WorkspaceLayoutComponent, {
      providers: [
        provideRouter([{ path: 'login', component: BlankComponent }]),
        MessageService,
        { provide: AuthStateService, useValue: authState },
        { provide: AuthService, useValue: auth },
        { provide: ProfileService, useValue: profile },
      ],
    });
  }

  it('shows always-available entries and gates the rest by permission', async () => {
    await setup();
    const sidebar = screen.getByRole('complementary', { name: 'Workspace' });

    expect(within(sidebar).getByRole('link', { name: 'Menu' })).toBeTruthy();
    expect(within(sidebar).getByRole('link', { name: 'New order' })).toBeTruthy();
    expect(within(sidebar).getByRole('link', { name: 'Payments' })).toBeTruthy();
    expect(within(sidebar).queryByRole('link', { name: 'Prep queue' })).toBeNull();
    expect(within(sidebar).queryByRole('link', { name: 'Reports' })).toBeNull();
  });

  it('shows the prep queue and reports when the claims allow them', async () => {
    authState.hasPermission.mockReturnValue(true);
    await setup();
    const sidebar = screen.getByRole('complementary', { name: 'Workspace' });

    expect(within(sidebar).getByRole('link', { name: 'Prep queue' })).toBeTruthy();
    expect(within(sidebar).getByRole('link', { name: 'Reports' })).toBeTruthy();
  });

  it('renders the profile name and role, and signs out from the drawer', async () => {
    await setup();
    expect(screen.getAllByText('Cass Cashier').length).toBeGreaterThan(0);

    fireEvent.click(screen.getByRole('button', { name: 'Open workspace menu' }));
    const signOut = await screen.findAllByRole('button', { name: 'Sign out' });
    fireEvent.click(signOut[0]);

    expect(auth.logout).toHaveBeenCalled();
  });
});
