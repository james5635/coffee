import {
  ChangeDetectionStrategy,
  Component,
  computed,
  effect,
  inject,
  model,
  output,
  signal,
} from '@angular/core';
import { FormsModule } from '@angular/forms';
import { ButtonModule } from '@openng/optimus-ui/button';
import { DialogModule } from '@openng/optimus-ui/dialog';
import { InputNumberModule } from '@openng/optimus-ui/inputnumber';
import { InputTextModule } from '@openng/optimus-ui/inputtext';
import { MessageModule } from '@openng/optimus-ui/message';
import { SelectModule } from '@openng/optimus-ui/select';
import { TextareaModule } from '@openng/optimus-ui/textarea';
import { OrderType } from '../../../graphql/generated/graphql';
import { AuthStateService } from '../../services/auth-state.service';
import { CartService } from '../../services/cart.service';
import { OrderService, type Order } from '../../services/order.service';
import { formatCents } from '../../utils/money';

interface CustomerOption {
  label: string;
  value: string;
}

/** Cart and checkout dialog opened from the Menu page. */
@Component({
  selector: 'app-cart-dialog',
  standalone: true,
  imports: [
    FormsModule,
    ButtonModule,
    DialogModule,
    InputNumberModule,
    InputTextModule,
    MessageModule,
    SelectModule,
    TextareaModule,
  ],
  templateUrl: './cart-dialog.component.html',
  changeDetection: ChangeDetectionStrategy.OnPush,
})
export class CartDialogComponent {
  readonly visible = model(false);
  readonly placed = output<Order>();

  private readonly cart = inject(CartService);
  private readonly orders = inject(OrderService);
  private readonly authState = inject(AuthStateService);

  protected readonly orderType = signal<OrderType>(OrderType.Takeaway);
  protected readonly customerId = signal<string | null>(null);
  protected readonly customers = signal<CustomerOption[]>([]);
  protected readonly promotionCode = signal('');
  protected readonly notes = signal('');
  protected readonly placing = signal(false);
  protected readonly error = signal<string | null>(null);

  protected readonly formatCents = formatCents;

  protected readonly isStaff = computed(() => {
    const roles = this.authState.roles() ?? [];
    return roles.includes('admin') || roles.includes('cashier') || roles.includes('barista');
  });

  protected readonly canSearchCustomers = computed(() =>
    this.authState.hasPermission('customer.read'),
  );

  protected readonly canApplyPromotion = computed(() =>
    this.authState.hasPermission('promotion.apply'),
  );

  protected readonly orderTypeOptions = computed(() =>
    this.isStaff()
      ? [
          { label: 'Walk-in', value: OrderType.WalkIn },
          { label: 'Takeaway', value: OrderType.Takeaway },
          { label: 'Dine-in', value: OrderType.DineIn },
        ]
      : [
          { label: 'Takeaway', value: OrderType.Takeaway },
          { label: 'Dine-in', value: OrderType.DineIn },
        ],
  );

  protected readonly estimatedSubtotal = computed(() =>
    formatCents(this.cart.estimatedSubtotalCents()),
  );

  constructor() {
    effect(() => {
      if (this.visible() && this.canSearchCustomers()) {
        void this.loadCustomers();
      }
    });
  }

  protected lineTotalCents(index: number): number {
    const line = this.cart.lines()[index];
    return this.cart.unitCents(line) * line.quantity;
  }

  protected increase(index: number): void {
    const line = this.cart.lines()[index];
    this.cart.setQuantity(line.key, line.quantity + 1);
  }

  protected decrease(index: number): void {
    const line = this.cart.lines()[index];
    this.cart.setQuantity(line.key, line.quantity - 1);
  }

  protected remove(index: number): void {
    this.cart.remove(this.cart.lines()[index].key);
  }

  protected async placeOrder(): Promise<void> {
    if (this.cart.lines().length === 0 || this.placing()) {
      return;
    }
    this.placing.set(true);
    this.error.set(null);
    try {
      const order = await this.orders.placeOrder({
        orderType: this.orderType(),
        notes: this.notes().trim() || null,
        customerId: this.isStaff() ? this.customerId() : null,
        promotionCode: this.canApplyPromotion() ? this.promotionCode().trim() || null : null,
        items: this.cart.lines().map((line) => ({
          productId: line.product.id,
          quantity: line.quantity,
          modifierIds: line.modifiers.map((modifier) => modifier.id),
          specialInstructions: line.instructions || null,
        })),
      });
      this.cart.clear();
      this.promotionCode.set('');
      this.notes.set('');
      this.visible.set(false);
      this.placed.emit(order);
    } catch (error) {
      this.error.set(error instanceof Error ? error.message : 'Unable to place the order.');
    } finally {
      this.placing.set(false);
    }
  }

  private async loadCustomers(): Promise<void> {
    try {
      this.customers.set(
        (await this.orders.customers()).map((customer) => ({
          label: `${customer.displayName} · ${customer.email ?? ''}`.trim(),
          value: customer.id,
        })),
      );
    } catch {
      this.customers.set([]);
    }
  }
}
