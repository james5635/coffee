import { Component, OnInit, computed, inject, signal } from '@angular/core';
import { Router, RouterLink, RouterLinkActive, RouterOutlet } from '@angular/router';
import type { MenuItem } from '@openng/optimus-ui/api';
import { AvatarModule } from '@openng/optimus-ui/avatar';
import { ButtonModule } from '@openng/optimus-ui/button';
import { DrawerModule } from '@openng/optimus-ui/drawer';
import { MenuModule } from '@openng/optimus-ui/menu';
import { ToastModule } from '@openng/optimus-ui/toast';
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
    DrawerModule,
    MenuModule,
    ToastModule,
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

  protected readonly isAuthenticated = computed(() => this.authState.isAuthenticated());

  protected readonly profile = this.profileService.profile;

  protected readonly profileInitial = computed(() => {
    const name = this.profile()?.displayName?.trim();
    return name ? name[0].toUpperCase() : '?';
  });

  protected readonly roleLabel = computed(() => {
    const role = this.profile()?.roles[0];
    return role ?? (this.isAuthenticated() ? 'Account' : 'Guest');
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

  protected readonly nav = computed<NavEntry[]>(() => {
    const entries: NavEntry[] = [
      { label: 'Menu', icon: 'pi pi-shopping-cart', route: '/menu' },
      { label: 'New order', icon: 'pi pi-receipt', route: '/order' },
    ];
    if (this.canViewPrepQueue()) {
      entries.push({ label: 'Prep queue', icon: 'pi pi-clock', route: '/prep' });
    }
    if (this.canManagePayments()) {
      entries.push({ label: 'Payments', icon: 'pi pi-wallet', route: '/payments' });
    }
    if (this.canViewReports()) {
      entries.push({ label: 'Reports', icon: 'pi pi-chart-bar', route: '/reports' });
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
        label: this.profile()?.displayName ?? 'Signed in',
        items: [
          {
            label: 'Sign out',
            icon: 'pi pi-sign-out',
            command: () => void this.logout(),
          },
        ],
      },
    ];
  });

  ngOnInit(): void {
    if (this.authState.isAuthenticated() && this.profile() === null) {
      void this.profileService.load();
    }
  }

  protected closeDrawer(): void {
    this.drawerOpen.set(false);
  }

  protected async logout(): Promise<void> {
    this.profileService.clear();
    await this.auth.logout();
    await this.router.navigate(['/login']);
  }
}
