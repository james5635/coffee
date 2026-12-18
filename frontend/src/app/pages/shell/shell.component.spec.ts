import { render, screen } from '@testing-library/angular';
import { describe, expect, it, vi } from 'vitest';
import { AuthStateService } from '../../services/auth-state.service';
import { ProfileService } from '../../services/profile.service';
import { ShellComponent } from './shell.component';

describe('ShellComponent', () => {
  async function setup(permissions: string[], roles: string[] = ['cashier']) {
    return render(ShellComponent, {
      providers: [
        {
          provide: AuthStateService,
          useValue: {
            isAuthenticated: () => true,
            hasPermission: (permission: string) => permissions.includes(permission),
            roles: () => roles,
          },
        },
        {
          provide: ProfileService,
          useValue: {
            profile: () => ({ displayName: 'Cass Cashier', roles }),
            load: vi.fn().mockResolvedValue(true),
          },
        },
      ],
    });
  }

  it('greets the user by first name', async () => {
    await setup([]);
    expect(screen.getByText(/Good .*Cass/)).toBeTruthy();
  });

  it('always shows the catalog and order cards', async () => {
    await setup([]);
    expect(screen.getByText('Menu')).toBeTruthy();
    expect(screen.getByText('New order')).toBeTruthy();
  });

  it('hides staff cards without permission', async () => {
    await setup([]);
    expect(screen.queryByText('Preparation queue')).toBeNull();
  });

  it('shows staff cards with permission', async () => {
    await setup(['order.read.preparation_queue']);
    expect(screen.getByText('Preparation queue')).toBeTruthy();
  });

  it('shows customer order history to non-staff users', async () => {
    await setup([], ['customer']);
    expect(screen.getByText('My orders')).toBeTruthy();
  });
});
