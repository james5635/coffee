import { Component } from '@angular/core';
import { fireEvent, render, screen, within } from '@testing-library/angular';
import { provideRouter } from '@angular/router';
import { MessageService } from '@openng/optimus-ui/api';
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest';
import { AuthService } from '../services/auth.service';
import { AuthStateService } from '../services/auth-state.service';
import { ProfileService } from '../services/profile.service';
import { avatarColor } from '../utils/avatar';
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

  afterEach(() => {
    localStorage.clear();
  });

  beforeEach(() => {
    localStorage.clear();
    authState = {
      isAuthenticated: vi.fn().mockReturnValue(true),
      hasPermission: vi
        .fn()
        .mockImplementation((permission: string) => permission === 'payment.accept'),
      roles: vi.fn().mockReturnValue(['cashier']),
    };
    auth = { logout: vi.fn().mockResolvedValue(undefined) };
    profile = {
      profile: vi.fn().mockReturnValue({
        id: 'opaque-user-1',
        displayName: 'Cass Cashier',
        roles: ['cashier'],
      }),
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

  it('shows the display-name initial in white on a user-id-colored avatar', async () => {
    const { fixture } = await setup();
    const avatars = Array.from(
      (fixture.nativeElement as HTMLElement).querySelectorAll('p-avatar'),
    ) as HTMLElement[];
    expect(avatars.length).toBeGreaterThan(0);
    for (const avatar of avatars) {
      expect(avatar.textContent?.trim()).toBe('C');
      expect(avatar.style.color).toBe('rgb(255, 255, 255)');
      expect(avatar.style.backgroundColor).not.toBe('');
    }
    const expected = avatarColor('opaque-user-1');
    const toHex = (rgb: string) =>
      `#${rgb
        .match(/\d+/g)
        ?.map((part) => Number(part).toString(16).padStart(2, '0'))
        .join('')}`;
    expect(toHex(avatars[0].style.backgroundColor)).toBe(expected);
  });

  it('shows always-available entries and gates the rest by permission', async () => {
    await setup();
    const sidebar = screen.getByRole('complementary', { name: 'Workspace' });

    expect(within(sidebar).getByRole('link', { name: 'Menu' })).toBeTruthy();
    expect(within(sidebar).getByRole('link', { name: 'Order' })).toBeTruthy();
    expect(within(sidebar).getByRole('link', { name: 'Payments' })).toBeTruthy();
    expect(within(sidebar).queryByRole('link', { name: 'Preparation' })).toBeNull();
    expect(within(sidebar).queryByRole('link', { name: 'Reports' })).toBeNull();
  });

  it('shows the preparation and reports when the claims allow them', async () => {
    authState.hasPermission.mockReturnValue(true);
    await setup();
    const sidebar = screen.getByRole('complementary', { name: 'Workspace' });

    expect(within(sidebar).getByRole('link', { name: 'Preparation' })).toBeTruthy();
    expect(within(sidebar).getByRole('link', { name: 'Reports' })).toBeTruthy();
    expect(within(sidebar).getByRole('link', { name: 'Login Screen' })).toBeTruthy();
  });

  it('hides the Login Screen entry without the login_screen.manage permission', async () => {
    await setup();
    const sidebar = screen.getByRole('complementary', { name: 'Workspace' });
    expect(within(sidebar).queryByRole('link', { name: 'Login Screen' })).toBeNull();
  });

  it('hides the Chat entry for non-admins', async () => {
    await setup();
    const sidebar = screen.getByRole('complementary', { name: 'Workspace' });
    expect(within(sidebar).queryByRole('link', { name: 'Chat' })).toBeNull();
  });

  it('shows the Chat entry for admins', async () => {
    authState.roles.mockReturnValue(['admin']);
    await setup();
    const sidebar = screen.getByRole('complementary', { name: 'Workspace' });
    expect(within(sidebar).getByRole('link', { name: 'Chat' })).toBeTruthy();
  });

  it('opens the settings dialog from the account menu', async () => {
    await setup();

    fireEvent.click(screen.getByRole('button', { name: 'Account menu' }));
    const settings = await screen.findByRole('menuitem', { name: /Settings/ });
    // The click handler lives on the inner content div, so click the label.
    fireEvent.click(within(settings).getByText('Settings'));

    const dialog = await screen.findByRole('dialog', { name: 'Settings' });
    const nav = within(dialog).getByRole('navigation', { name: 'Settings sections' });
    for (const label of ['General', 'Theme', 'Language']) {
      const item = within(nav).getByRole('button', { name: new RegExp(label) });
      expect(item.querySelector('i.pi')).toBeTruthy();
    }
    // General is the default section and shows the signed-in account.
    expect(within(dialog).getByText('Cass Cashier')).toBeTruthy();
  });

  it('switches settings sections from the left navigation', async () => {
    await setup();
    fireEvent.click(screen.getByRole('button', { name: 'Account menu' }));
    const settings = await screen.findByRole('menuitem', { name: /Settings/ });
    fireEvent.click(within(settings).getByText('Settings'));
    const dialog = await screen.findByRole('dialog', { name: 'Settings' });
    const nav = within(dialog).getByRole('navigation', { name: 'Settings sections' });

    fireEvent.click(within(nav).getByRole('button', { name: /Theme/ }));
    expect(within(dialog).getByRole('button', { name: /Dark/ })).toBeTruthy();

    fireEvent.click(within(nav).getByRole('button', { name: /Language/ }));
    expect(within(dialog).getByRole('button', { name: /Khmer/ })).toBeTruthy();
  });

  it('applies and persists the theme preference', async () => {
    await setup();
    fireEvent.click(screen.getByRole('button', { name: 'Account menu' }));
    const settings = await screen.findByRole('menuitem', { name: /Settings/ });
    fireEvent.click(within(settings).getByText('Settings'));
    const dialog = await screen.findByRole('dialog', { name: 'Settings' });
    fireEvent.click(
      within(within(dialog).getByRole('navigation', { name: 'Settings sections' })).getByRole(
        'button',
        {
          name: /Theme/,
        },
      ),
    );

    fireEvent.click(within(dialog).getByRole('button', { name: /Dark/ }));
    expect(document.documentElement.classList.contains('dark')).toBe(true);
    expect(localStorage.getItem('koffchak.theme')).toBe('dark');

    fireEvent.click(within(dialog).getByRole('button', { name: /Light/ }));
    expect(document.documentElement.classList.contains('dark')).toBe(false);
    expect(localStorage.getItem('koffchak.theme')).toBe('light');
  });

  it('persists the language preference', async () => {
    await setup();
    fireEvent.click(screen.getByRole('button', { name: 'Account menu' }));
    const settings = await screen.findByRole('menuitem', { name: /Settings/ });
    fireEvent.click(within(settings).getByText('Settings'));
    const dialog = await screen.findByRole('dialog', { name: 'Settings' });
    fireEvent.click(
      within(within(dialog).getByRole('navigation', { name: 'Settings sections' })).getByRole(
        'button',
        {
          name: /Language/,
        },
      ),
    );

    fireEvent.click(within(dialog).getByRole('button', { name: /Khmer/ }));
    expect(localStorage.getItem('koffchak.language')).toBe('km');
  });

  it('renders the profile name and role, and signs out from the drawer', async () => {
    await setup();
    expect(screen.getAllByText('Cass Cashier').length).toBeGreaterThan(0);

    fireEvent.click(screen.getByRole('button', { name: 'Open workspace menu' }));
    const signOut = await screen.findAllByRole('button', { name: 'Sign out' });
    fireEvent.click(signOut[0]);

    expect(auth.logout).toHaveBeenCalled();
  });

  it('shows the koffchak wordmark when expanded and hides the brand icon when collapsed', async () => {
    await setup();
    const sidebar = screen.getByRole('complementary', { name: 'Workspace' });
    expect(within(sidebar).getByRole('link', { name: 'koffchak home' }).textContent).toContain(
      'koffchak',
    );
    expect(within(sidebar).queryByText('Coffee Shop')).toBeNull();
    expect(within(sidebar).queryByText('Workspace')).toBeNull();
    expect(sidebar.querySelector('.pi-box')).toBeTruthy();

    fireEvent.click(within(sidebar).getByRole('button', { name: 'Collapse sidebar' }));
    expect(sidebar.querySelector('.pi-box')).toBeNull();
    expect(within(sidebar).queryByRole('link', { name: 'koffchak home' })).toBeNull();
    expect(within(sidebar).getByRole('button', { name: 'Expand sidebar' })).toBeTruthy();
  });

  it('collapses and expands the desktop sidebar', async () => {
    await setup();
    const sidebar = screen.getByRole('complementary', { name: 'Workspace' });
    expect(sidebar.getAttribute('style')).toContain('288px');

    fireEvent.click(screen.getByRole('button', { name: 'Collapse sidebar' }));
    expect(sidebar.getAttribute('style')).toContain('76px');
    expect(screen.queryByRole('separator', { name: 'Resize sidebar' })).toBeNull();

    fireEvent.click(screen.getByRole('button', { name: 'Expand sidebar' }));
    expect(sidebar.getAttribute('style')).toContain('288px');
    expect(screen.getByRole('separator', { name: 'Resize sidebar' })).toBeTruthy();
  });

  it('resizes the sidebar by keyboard within bounds', async () => {
    await setup();
    const handle = screen.getByRole('separator', { name: 'Resize sidebar' });
    fireEvent.keyDown(handle, { key: 'ArrowRight' });
    expect(handle.getAttribute('aria-valuenow')).toBe('304');
    fireEvent.keyDown(handle, { key: 'End' });
    expect(handle.getAttribute('aria-valuenow')).toBe('420');
    fireEvent.keyDown(handle, { key: 'Home' });
    expect(handle.getAttribute('aria-valuenow')).toBe('220');
  });

  it('resizes the sidebar by dragging the separator and persists width', async () => {
    await setup();
    const handle = screen.getByRole('separator', { name: 'Resize sidebar' });
    fireEvent.pointerDown(handle, { clientX: 288 });
    fireEvent.pointerMove(document, { clientX: 340 });
    fireEvent.pointerUp(document);
    expect(handle.getAttribute('aria-valuenow')).toBe('340');
    expect(localStorage.getItem('koffchak.sidebar.width')).toBe('340');
  });

  it('keeps the sidebar fixed and scrolls only the content pane', async () => {
    const { fixture } = await setup();
    const root = fixture.nativeElement.firstElementChild as HTMLElement;
    const sidebar = screen.getByRole('complementary', { name: 'Workspace' });
    const main = fixture.nativeElement.querySelector('main') as HTMLElement;

    expect(root.classList.contains('h-dvh')).toBe(true);
    expect(root.classList.contains('overflow-hidden')).toBe(true);
    expect(sidebar.classList.contains('overflow-hidden')).toBe(true);
    expect(sidebar.classList.contains('overflow-y-auto')).toBe(false);
    expect(main.classList.contains('overflow-y-auto')).toBe(true);
  });

  it('restores persisted sidebar width and collapsed state', async () => {
    localStorage.setItem('koffchak.sidebar.width', '360');
    localStorage.setItem('koffchak.sidebar.collapsed', 'true');
    await setup();
    const sidebar = screen.getByRole('complementary', { name: 'Workspace' });
    expect(sidebar.getAttribute('style')).toContain('76px');
    fireEvent.click(screen.getByRole('button', { name: 'Expand sidebar' }));
    expect(sidebar.getAttribute('style')).toContain('360px');
  });
});
