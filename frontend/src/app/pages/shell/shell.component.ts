import { Component, OnInit, computed, inject } from '@angular/core';
import { RouterLink } from '@angular/router';
import { CardModule } from '@openng/optimus-ui/card';
import { AuthStateService } from '../../services/auth-state.service';
import { ProfileService } from '../../services/profile.service';

/** One workspace shortcut card. */
interface WorkspaceCard {
  title: string;
  description: string;
  icon: string;
  route: string;
}

/**
 * Signed-in landing page. Cards are gated by decoded permissions for the UI
 * only; the backend still authorizes each destination.
 */
@Component({
  selector: 'app-shell',
  imports: [RouterLink, CardModule],
  templateUrl: './shell.component.html',
})
export class ShellComponent implements OnInit {
  private readonly profileService = inject(ProfileService);
  private readonly authState = inject(AuthStateService);

  protected readonly profile = this.profileService.profile;

  protected readonly greeting = computed(() => {
    const hour = new Date().getHours();
    const part = hour < 12 ? 'morning' : hour < 18 ? 'afternoon' : 'evening';
    const name = this.profile()?.displayName?.split(' ')[0];
    return `Good ${part}${name ? `, ${name}` : ''}`;
  });

  protected readonly today = new Date().toLocaleDateString(undefined, {
    weekday: 'long',
    year: 'numeric',
    month: 'long',
    day: 'numeric',
  });

  protected readonly cards = computed<WorkspaceCard[]>(() => {
    const cards: WorkspaceCard[] = [
      { title: 'Menu', description: 'Browse drinks and pastries', icon: 'pi pi-shopping-cart', route: '/menu' },
      { title: 'New order', description: 'Build an order at the counter', icon: 'pi pi-receipt', route: '/order' },
    ];
    if (this.authState.hasPermission('order.read.preparation_queue')) {
      cards.push({ title: 'Preparation queue', description: 'Accepted and preparing orders', icon: 'pi pi-clock', route: '/prep' });
    }
    if (this.authState.hasPermission('payment.accept') || this.authState.hasPermission('payment.refund')) {
      cards.push({ title: 'Payments', description: 'Take payment or issue a refund', icon: 'pi pi-wallet', route: '/payments' });
    }
    if (this.authState.hasPermission('report.sales.read')) {
      cards.push({ title: 'Reports', description: 'Sales, inventory and profit', icon: 'pi pi-chart-bar', route: '/reports' });
    }
    if (!this.authState.roles()?.some((role) => ['admin', 'cashier', 'barista'].includes(role))) {
      cards.push({ title: 'My orders', description: 'Track your order history', icon: 'pi pi-box', route: '/order' });
    }
    return cards;
  });

  ngOnInit(): void {
    if (this.authState.isAuthenticated() && this.profile() === null) {
      void this.profileService.load();
    }
  }
}
