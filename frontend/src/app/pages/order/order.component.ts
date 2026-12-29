import { Component, OnInit, computed, inject, signal } from '@angular/core';
import { FormsModule } from '@angular/forms';
import { RouterLink } from '@angular/router';
import { ButtonModule } from '@openng/optimus-ui/button';
import { CardModule } from '@openng/optimus-ui/card';
import { DialogModule } from '@openng/optimus-ui/dialog';
import { InputNumberModule } from '@openng/optimus-ui/inputnumber';
import { InputTextModule } from '@openng/optimus-ui/inputtext';
import { MessageModule } from '@openng/optimus-ui/message';
import { SelectModule } from '@openng/optimus-ui/select';
import { TagModule } from '@openng/optimus-ui/tag';
import { TextareaModule } from '@openng/optimus-ui/textarea';
import { OrderStatus, OrderType, PaymentMethod } from '../../../graphql/generated/graphql';
import type { ReceiptQuery } from '../../../graphql/generated/graphql';
import type { Order } from '../../services/order.service';
import { AuthStateService } from '../../services/auth-state.service';
import { CartService } from '../../services/cart.service';
import { OrderError, OrderService } from '../../services/order.service';
import { centsToDecimalString, dollarsToCents, formatCents, formatMoney, parseDecimalToCents } from '../../utils/money';
import { summarizePayments } from '../../utils/payments';

/** One customer option for attaching to a counter order. */
interface CustomerOption {
  label: string;
  value: string;
}

/**
 * New order / checkout. Builds the cart, places the order server-side, then
 * exposes the payment panel and status actions the caller is permitted to use.
 */
@Component({
  selector: 'app-order',
  imports: [
    FormsModule,
    RouterLink,
    ButtonModule,
    CardModule,
    DialogModule,
    InputNumberModule,
    InputTextModule,
    MessageModule,
    SelectModule,
    TagModule,
    TextareaModule,
  ],
  templateUrl: './order.component.html',
})
export class OrderComponent implements OnInit {
  private readonly orders = inject(OrderService);
  private readonly authState = inject(AuthStateService);
  protected readonly cart = inject(CartService);

  protected readonly OrderStatus = OrderStatus;
  protected readonly PaymentMethod = PaymentMethod;
  protected readonly formatMoney = formatMoney;
  protected readonly formatCents = formatCents;

  protected readonly orderType = signal<OrderType>(OrderType.Takeaway);
  protected readonly customerId = signal<string | null>(null);
  protected readonly notes = signal('');
  protected readonly promotionCode = signal('');

  protected readonly placing = signal(false);
  protected readonly error = signal<string | null>(null);
  protected readonly placed = signal<Order | null>(null);
  protected readonly myOrders = signal<Order[]>([]);

  protected readonly customers = signal<CustomerOption[]>([]);
  protected readonly discountAmount = signal<number | null>(null);
  protected readonly discountReason = signal('');

  // Payment panel.
  protected readonly paymentMethod = signal<PaymentMethod>(PaymentMethod.Cash);
  protected readonly paymentAmount = signal<number | null>(null);
  protected readonly paymentReference = signal('');
  protected readonly paying = signal(false);
  protected readonly paymentError = signal<string | null>(null);

  protected readonly receipt = signal<ReceiptQuery['receipt'] | null>(null);
  protected readonly receiptVisible = signal(false);

  protected readonly isStaff = computed(() => {
    const roles = this.authState.roles() ?? [];
    return roles.includes('admin') || roles.includes('cashier') || roles.includes('barista');
  });

  protected readonly isAdmin = computed(() => (this.authState.roles() ?? []).includes('admin'));

  /** UI gating only: the backend still authorizes every operation. */
  protected can(permission: string): boolean {
    return this.authState.hasPermission(permission);
  }

  protected hasRole(role: string): boolean {
    return (this.authState.roles() ?? []).includes(role);
  }

  /**
   * Whether the caller may perform a status transition reserved for the
   * given role (admins may perform all of them), mirroring the backend's
   * `staffGuard("order.update_status", …)` transition table: accept and
   * complete are cashier/admin, start preparing and mark ready are
   * barista/admin. UI gating only.
   */
  protected canTransition(role: 'cashier' | 'barista'): boolean {
    return this.can('order.update_status') && (this.hasRole('admin') || this.hasRole(role));
  }

  /** Mirrors the backend's per-status cancel guards. UI gating only. */
  protected canCancel(): boolean {
    const order = this.placed();
    if (!order || !this.can('order.cancel')) {
      return false;
    }
    switch (order.status) {
      case OrderStatus.Pending:
        return true; // customer (own order) or cashier/admin
      case OrderStatus.Accepted:
        return this.hasRole('cashier') || this.hasRole('admin');
      case OrderStatus.Preparing:
      case OrderStatus.Ready:
        return this.hasRole('admin');
      default:
        return false;
    }
  }

  protected readonly canAcceptPayment = computed(() =>
    this.authState.hasPermission('payment.accept'),
  );

  /** Amounts are held in dollars (currency-mode input); a QR payment also needs a reference. */
  protected readonly canRecordPayment = computed(
    () =>
      (this.paymentAmount() ?? 0) > 0 &&
      (this.paymentMethod() !== PaymentMethod.Qr || this.paymentReference().trim().length > 0),
  );

  protected readonly canApplyPromotion = computed(() =>
    this.authState.hasPermission('promotion.apply'),
  );

  protected readonly canSearchCustomers = computed(() =>
    this.authState.hasPermission('customer.read'),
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

  protected readonly paymentMethodOptions = [
    { label: 'Cash', value: PaymentMethod.Cash },
    { label: 'QR', value: PaymentMethod.Qr },
  ];

  protected readonly estimatedSubtotal = computed(() =>
    formatCents(this.cart.estimatedSubtotalCents()),
  );

  /** The order's payment balance, computed from the recorded payments. */
  protected readonly balanceCents = computed(() => {
    const order = this.placed();
    if (!order) {
      return 0;
    }
    const total = parseDecimalToCents(order.total) ?? 0;
    return summarizePayments(total, order.payments).balanceCents;
  });

  protected readonly canPay = computed(() => {
    const order = this.placed();
    return (
      order !== null &&
      this.canAcceptPayment() &&
      this.balanceCents() > 0 &&
      order.status !== OrderStatus.Completed &&
      order.status !== OrderStatus.Cancelled
    );
  });

  async ngOnInit(): Promise<void> {
    if (!this.authState.isAuthenticated()) {
      return;
    }
    if (this.canSearchCustomers()) {
      try {
        const rows = await this.orders.customers();
        this.customers.set(
          rows.map((row) => ({ label: row.displayName, value: row.id })),
        );
      } catch {
        this.customers.set([]);
      }
    }
    if (!this.isStaff()) {
      await this.loadMyOrders();
    }
  }

  protected dateOnly(value: string): string {
    return value.slice(0, 10);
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
      const input = {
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
      };
      const order = await this.orders.placeOrder(input);
      this.placed.set(order);
      this.cart.clear();
      this.promotionCode.set('');
      this.notes.set('');
      if (this.balanceCents() > 0) {
        this.paymentAmount.set(this.balanceCents() / 100);
      }
    } catch (error) {
      this.error.set(this.describe(error));
    } finally {
      this.placing.set(false);
    }
  }

  protected async pay(): Promise<void> {
    const order = this.placed();
    const amount = this.paymentAmount();
    if (!order || !amount || amount <= 0 || this.paying() || !this.canRecordPayment()) {
      return;
    }
    this.paying.set(true);
    this.paymentError.set(null);
    try {
      await this.orders.recordPayment({
        orderId: order.id,
        method: this.paymentMethod(),
        amount: centsToDecimalString(dollarsToCents(amount)),
        externalReference:
          this.paymentMethod() === PaymentMethod.Qr ? this.paymentReference().trim() || null : null,
      });
      await this.reload();
      this.paymentReference.set('');
      this.paymentAmount.set(this.balanceCents() > 0 ? this.balanceCents() / 100 : null);
      await this.loadReceipt(order.id);
    } catch (error) {
      this.paymentError.set(this.describe(error));
    } finally {
      this.paying.set(false);
    }
  }

  protected async applyPromotion(): Promise<void> {
    const order = this.placed();
    const code = this.promotionCode().trim();
    if (!order || !code) {
      return;
    }
    try {
      this.placed.set(await this.orders.applyOrderPromotion(order.id, code));
      this.error.set(null);
    } catch (error) {
      this.error.set(this.describe(error));
    }
  }

  protected async applyDiscount(): Promise<void> {
    const order = this.placed();
    const amount = this.discountAmount();
    if (!order || !amount || amount <= 0) {
      return;
    }
    try {
      this.placed.set(
        await this.orders.applyManualDiscount(
          order.id,
          centsToDecimalString(dollarsToCents(amount)),
          this.discountReason().trim() || 'manual discount',
        ),
      );
      this.discountAmount.set(null);
      this.discountReason.set('');
      this.error.set(null);
    } catch (error) {
      this.error.set(this.describe(error));
    }
  }

  protected async advance(status: OrderStatus): Promise<void> {
    const order = this.placed();
    if (!order) {
      return;
    }
    try {
      this.placed.set(await this.orders.advanceOrderStatus(order.id, status));
    } catch (error) {
      this.error.set(this.describe(error));
    }
  }

  protected async complete(): Promise<void> {
    const order = this.placed();
    if (!order) {
      return;
    }
    try {
      this.placed.set(await this.orders.completeOrder(order.id));
    } catch (error) {
      this.error.set(this.describe(error));
    }
  }

  protected async view(orderId: string): Promise<void> {
    try {
      const order = await this.orders.getOrder(orderId);
      this.placed.set(order);
      this.paymentAmount.set(this.balanceCents() > 0 ? this.balanceCents() / 100 : null);
    } catch (error) {
      this.error.set(this.describe(error));
    }
  }

  protected startNewOrder(): void {
    this.placed.set(null);
    this.paymentAmount.set(null);
    this.paymentReference.set('');
    this.paymentError.set(null);
    this.error.set(null);
  }

  protected async showReceipt(): Promise<void> {
    const order = this.placed();
    if (!order) {
      return;
    }
    await this.loadReceipt(order.id);
    this.receiptVisible.set(true);
  }

  protected statusSeverity(status: OrderStatus): 'success' | 'info' | 'warn' | 'danger' | 'secondary' {
    switch (status) {
      case OrderStatus.Completed:
        return 'success';
      case OrderStatus.Cancelled:
        return 'danger';
      case OrderStatus.Ready:
        return 'warn';
      case OrderStatus.Pending:
        return 'secondary';
      default:
        return 'info';
    }
  }

  private async loadReceipt(orderId: string): Promise<void> {
    try {
      this.receipt.set(await this.orders.receipt(orderId));
    } catch {
      this.receipt.set(null);
    }
  }

  private async reload(): Promise<void> {
    const order = this.placed();
    if (!order) {
      return;
    }
    this.placed.set(await this.orders.getOrder(order.id));
  }

  private async loadMyOrders(): Promise<void> {
    try {
      this.myOrders.set(await this.orders.myOrders());
    } catch {
      this.myOrders.set([]);
    }
  }

  private describe(error: unknown): string {
    if (error instanceof OrderError) {
      switch (error.code) {
        case 'INSUFFICIENT_BALANCE':
          return 'The amount exceeds the outstanding balance.';
        case 'INVALID_STATE':
          return 'That action is not allowed in the order’s current state.';
        case 'FORBIDDEN':
          return 'You are not allowed to perform that action.';
        case 'BAD_USER_INPUT':
          return 'Please check the entered values.';
        case 'NOT_FOUND':
          return 'The order could not be found.';
        default:
          return 'Something went wrong. Please try again.';
      }
    }
    return 'Something went wrong. Please try again.';
  }
}
