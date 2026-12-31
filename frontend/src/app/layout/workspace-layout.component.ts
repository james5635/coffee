import { Component, OnInit, computed, inject, signal } from '@angular/core';
import { Router, RouterLink, RouterLinkActive, RouterOutlet } from '@angular/router';
import type { MenuItem } from '@openng/optimus-ui/api';
import { AvatarModule } from '@openng/optimus-ui/avatar';
import { ButtonModule } from '@openng/optimus-ui/button';
import { DialogModule } from '@openng/optimus-ui/dialog';
import { DrawerModule } from '@openng/optimus-ui/drawer';
import { MenuModule } from '@openng/optimus-ui/menu';
import { TagModule } from '@openng/optimus-ui/tag';
import { ToastModule } from '@openng/optimus-ui/toast';
import { TooltipModule } from '@openng/optimus-ui/tooltip';
import { avatarColor } from '../utils/avatar';

const SIDEBAR_MIN_WIDTH = 220;
const SIDEBAR_MAX_WIDTH = 420;
const SIDEBAR_DEFAULT_WIDTH = 288;
const SIDEBAR_COLLAPSED_WIDTH = 76;
const WIDTH_STORAGE_KEY = 'koffchak.sidebar.width';
const COLLAPSED_STORAGE_KEY = 'koffchak.sidebar.collapsed';
const THEME_STORAGE_KEY = 'koffchak.theme';
const LANGUAGE_STORAGE_KEY = 'koffchak.language';

/** Left-navigation sections of the settings dialog. */
type SettingsSection = 'general' | 'theme' | 'language';

type ThemePreference = 'light' | 'dark' | 'system';
type LanguagePreference = 'en' | 'km';
import { AuthService } from '../services/auth.service';
import { AuthStateService } from '../services/auth-state.service';
import { ProfileService } from '../services/profile.service';

/** One workspace navigation entry. */
interface NavEntry {
  label: string;
  icon: string;
  route: string;
}

/**
 * Shared workspace layout: every route except /login renders inside this
 * chrome. Navigation entries are gated from decoded access-token claims for
 * the UI only; the backend remains the permission boundary.
 */
@Component({
  selector: 'app-workspace-layout',
  imports: [
    RouterLink,
    RouterLinkActive,
    RouterOutlet,
    AvatarModule,
    ButtonModule,
    DialogModule,
    DrawerModule,
    MenuModule,
    TagModule,
    ToastModule,
    TooltipModule,
  ],
  templateUrl: './workspace-layout.component.html',
})
export class WorkspaceLayoutComponent implements OnInit {
  private readonly auth = inject(AuthService);
  private readonly authState = inject(AuthStateService);
  private readonly profileService = inject(ProfileService);
  private readonly router = inject(Router);

  /** Mobile drawer state. */
  protected readonly drawerOpen = signal(false);

  /** Settings dialog state. */
  protected readonly settingsVisible = signal(false);
  protected readonly settingsSection = signal<SettingsSection>('general');
  protected readonly themePreference = signal<ThemePreference>('system');
  protected readonly languagePreference = signal<LanguagePreference>('en');

  protected readonly settingsSections: { id: SettingsSection; label: string; icon: string }[] = [
    { id: 'general', label: 'General', icon: 'pi pi-user' },
    { id: 'theme', label: 'Theme', icon: 'pi pi-palette' },
    { id: 'language', label: 'Language', icon: 'pi pi-globe' },
  ];

  protected readonly themeOptions: {
    value: ThemePreference;
    label: string;
    icon: string;
    description: string;
  }[] = [
    {
      value: 'light',
      label: 'Light',
      icon: 'pi pi-sun',
      description: 'Always use the light theme.',
    },
    { value: 'dark', label: 'Dark', icon: 'pi pi-moon', description: 'Always use the dark theme.' },
    {
      value: 'system',
      label: 'System',
      icon: 'pi pi-desktop',
      description: 'Follow your device setting.',
    },
  ];

  protected readonly languageOptions: {
    value: LanguagePreference;
    label: string;
    nativeLabel: string;
    description: string;
  }[] = [
    {
      value: 'en',
      label: 'English',
      nativeLabel: 'English',
      description: 'Default interface language.',
    },
    {
      value: 'km',
      label: 'Khmer',
      nativeLabel: 'ខ្មែរ',
      description: 'Interface language in Khmer.',
    },
  ];

  /** Desktop sidebar state (collapsible rail + drag/keyboard resize). */
  protected readonly sidebarCollapsed = signal(false);
  protected readonly sidebarWidth = signal(SIDEBAR_DEFAULT_WIDTH);
  protected readonly resizing = signal(false);
  protected readonly sidebarWidthPx = computed(
    () => `${this.sidebarCollapsed() ? SIDEBAR_COLLAPSED_WIDTH : this.sidebarWidth()}px`,
  );

  constructor() {
    if (typeof window === 'undefined') {
      return;
    }
    const savedWidth = Number(window.localStorage.getItem(WIDTH_STORAGE_KEY));
    if (
      Number.isFinite(savedWidth) &&
      savedWidth >= SIDEBAR_MIN_WIDTH &&
      savedWidth <= SIDEBAR_MAX_WIDTH
    ) {
      this.sidebarWidth.set(savedWidth);
    }
    this.sidebarCollapsed.set(window.localStorage.getItem(COLLAPSED_STORAGE_KEY) === 'true');
    const savedTheme = window.localStorage.getItem(THEME_STORAGE_KEY);
    if (savedTheme === 'light' || savedTheme === 'dark' || savedTheme === 'system') {
      this.themePreference.set(savedTheme);
    }
    const savedLanguage = window.localStorage.getItem(LANGUAGE_STORAGE_KEY);
    if (savedLanguage === 'en' || savedLanguage === 'km') {
      this.languagePreference.set(savedLanguage);
    }
    this.applyTheme();
  }

  protected readonly isAuthenticated = computed(() => this.authState.isAuthenticated());

  protected readonly profile = this.profileService.profile;

  protected readonly profileInitial = computed(() => {
    const name = this.profile()?.displayName?.trim();
    return name ? name[0].toUpperCase() : '?';
  });

  protected readonly avatarBackground = computed(() => avatarColor(this.profile()?.id));

  protected readonly roleLabel = computed(() => {
    const role = this.profile()?.roles[0];
    return role ?? (this.isAuthenticated() ? 'Account' : 'Customer');
  });

  protected readonly canViewPrepQueue = computed(() =>
    this.authState.hasPermission('order.read.preparation_queue'),
  );

  protected readonly canManagePayments = computed(
    () =>
      this.authState.hasPermission('payment.accept') ||
      this.authState.hasPermission('payment.refund'),
  );

  protected readonly canViewReports = computed(() =>
    this.authState.hasPermission('report.sales.read'),
  );

  protected readonly canViewChat = computed(() => {
    const roles = this.authState.roles();
    return roles !== null ? roles.includes('admin') : this.authState.isAuthenticated();
  });

  protected readonly canManageLoginScreen = computed(() =>
    this.authState.hasPermission('login_screen.manage'),
  );

  protected readonly nav = computed<NavEntry[]>(() => {
    const entries: NavEntry[] = [
      { label: 'Menu', icon: 'pi pi-shopping-cart', route: '/menu' },
      { label: 'Order', icon: 'pi pi-receipt', route: '/order' },
    ];
    if (this.canViewPrepQueue()) {
      entries.push({ label: 'Preparation', icon: 'pi pi-clock', route: '/prep' });
    }
    if (this.canManagePayments()) {
      entries.push({ label: 'Payments', icon: 'pi pi-wallet', route: '/payments' });
    }
    if (this.canViewReports()) {
      entries.push({ label: 'Reports', icon: 'pi pi-chart-bar', route: '/reports' });
    }
    if (this.canViewChat()) {
      entries.push({ label: 'Chat', icon: 'pi pi-comments', route: '/chat' });
    }
    if (this.canManageLoginScreen()) {
      entries.push({ label: 'Login Screen', icon: 'pi pi-image', route: '/login-screen' });
    }
    return entries;
  });

  protected readonly profileMenu = computed<MenuItem[]>(() => {
    if (!this.isAuthenticated()) {
      return [
        {
          label: 'Sign in',
          icon: 'pi pi-sign-in',
          command: () => void this.router.navigate(['/login']),
        },
      ];
    }
    return [
      {
        label: 'Settings',
        icon: 'pi pi-cog',
        command: () => this.openSettings(),
      },
      { separator: true },
      {
        label: 'Sign out',
        icon: 'pi pi-sign-out',
        command: () => void this.logout(),
      },
    ];
  });

  protected openSettings(): void {
    this.settingsSection.set('general');
    this.settingsVisible.set(true);
  }

  protected openSettingsFromDrawer(): void {
    this.drawerOpen.set(false);
    this.openSettings();
  }

  protected selectTheme(preference: ThemePreference): void {
    this.themePreference.set(preference);
    if (typeof window !== 'undefined') {
      window.localStorage.setItem(THEME_STORAGE_KEY, preference);
    }
    this.applyTheme();
  }

  private applyTheme(): void {
    if (typeof window === 'undefined') {
      return;
    }
    const preference = this.themePreference();
    const prefersDark =
      typeof window.matchMedia === 'function' &&
      window.matchMedia('(prefers-color-scheme: dark)').matches;
    const dark = preference === 'dark' || (preference === 'system' && prefersDark);
    document.documentElement.classList.toggle('dark', dark);
  }

  protected selectLanguage(preference: LanguagePreference): void {
    this.languagePreference.set(preference);
    if (typeof window !== 'undefined') {
      window.localStorage.setItem(LANGUAGE_STORAGE_KEY, preference);
    }
  }

  ngOnInit(): void {
    if (this.authState.isAuthenticated() && this.profile() === null) {
      void this.profileService.load();
    }
  }

  protected closeDrawer(): void {
    this.drawerOpen.set(false);
  }

  protected toggleSidebar(): void {
    this.sidebarCollapsed.update((collapsed) => !collapsed);
    this.persistSidebar();
  }

  protected startResize(event: Event): void {
    if (this.sidebarCollapsed()) {
      return;
    }
    event.preventDefault();
    const startX = (event as PointerEvent).clientX;
    const startWidth = this.sidebarWidth();
    this.resizing.set(true);

    const onMove = (moveEvent: PointerEvent): void => {
      this.setSidebarWidth(startWidth + moveEvent.clientX - startX);
    };
    const onUp = (): void => {
      window.removeEventListener('pointermove', onMove);
      window.removeEventListener('pointerup', onUp);
      this.resizing.set(false);
      this.persistSidebar();
    };
    window.addEventListener('pointermove', onMove);
    window.addEventListener('pointerup', onUp);
  }

  protected onResizeKey(event: KeyboardEvent): void {
    if (this.sidebarCollapsed()) {
      return;
    }
    const step = event.shiftKey ? 32 : 16;
    let next = this.sidebarWidth();
    switch (event.key) {
      case 'ArrowRight':
        next += step;
        break;
      case 'ArrowLeft':
        next -= step;
        break;
      case 'Home':
        next = SIDEBAR_MIN_WIDTH;
        break;
      case 'End':
        next = SIDEBAR_MAX_WIDTH;
        break;
      default:
        return;
    }
    event.preventDefault();
    this.setSidebarWidth(next);
    this.persistSidebar();
  }

  protected resetSidebarWidth(): void {
    this.setSidebarWidth(SIDEBAR_DEFAULT_WIDTH);
    this.persistSidebar();
  }

  private setSidebarWidth(value: number): void {
    this.sidebarWidth.set(
      Math.min(SIDEBAR_MAX_WIDTH, Math.max(SIDEBAR_MIN_WIDTH, Math.round(value))),
    );
  }

  private persistSidebar(): void {
    if (typeof window === 'undefined') {
      return;
    }
    window.localStorage.setItem(WIDTH_STORAGE_KEY, String(this.sidebarWidth()));
    window.localStorage.setItem(COLLAPSED_STORAGE_KEY, String(this.sidebarCollapsed()));
  }

  protected async logout(): Promise<void> {
    this.profileService.clear();
    await this.auth.logout();
    await this.router.navigate(['/login']);
  }
}
