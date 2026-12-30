import { Component, OnInit, computed, inject, signal } from '@angular/core';
import { FormsModule } from '@angular/forms';
import { BreadcrumbModule } from '@openng/optimus-ui/breadcrumb';
import { ButtonModule } from '@openng/optimus-ui/button';
import { CardModule } from '@openng/optimus-ui/card';
import { DialogModule } from '@openng/optimus-ui/dialog';
import { InputNumberModule } from '@openng/optimus-ui/inputnumber';
import { InputTextModule } from '@openng/optimus-ui/inputtext';
import { MessageModule } from '@openng/optimus-ui/message';
import { SelectModule } from '@openng/optimus-ui/select';
import { SkeletonModule } from '@openng/optimus-ui/skeleton';
import { TagModule } from '@openng/optimus-ui/tag';
import type { MenuItem } from '@openng/optimus-ui/api';
import { OrderStatus, PaymentMethod } from '../../../graphql/generated/graphql';
import type { ReceiptQuery } from '../../../graphql/generated/graphql';
import { AuthStateService } from '../../services/auth-state.service';
import { OrderError, OrderService, type Order } from '../../services/order.service';
import {
  centsToDecimalString,
  dollarsToCents,
  formatCents,
  formatMoney,
  parseDecimalToCents,
} from '../../utils/money';
import { summarizePayments } from '../../utils/payments';

/**
 * Order history browser. Lists all orders visible to the caller; selecting an
 * order opens its detail with the status actions and payment panels the caller
 * is permitted to use.
 */
@Component({
  selector: 'app-order',
  imports: [
    FormsModule,
    BreadcrumbModule,
    ButtonModule,
    CardModule,
    DialogModule,
    InputNumberModule,
    InputTextModule,
    MessageModule,
    SelectModule,
    SkeletonModule,
    TagModule,
  ],
  templateUrl: './order.component.html',
})
export class OrderComponent implements OnInit {
  private readonly orders = inject(OrderService);
  private readonly authState = inject(AuthStateService);

  protected readonly OrderStatus = OrderStatus;
  protected readonly PaymentMethod = PaymentMethod;
  protected readonly formatMoney = formatMoney;
  protected readonly formatCents = formatCents;

  protected readonly orderList = signal<Order[]>([]);
  protected readonly listLoading = signal(false);
  protected readonly selected = signal<Order | null>(null);
  protected readonly error = signal<string | null>(null);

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

  protected readonly breadcrumbItems = computed<MenuItem[]>(() => {
    const order = this.selected();
    const crumbs: MenuItem[] = [{ label: 'Order', command: () => this.backToList() }];
    if (order) {
      crumbs.push({ label: `Order #${order.orderNumber}` });
    }
    return crumbs;
  });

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
   * `staffGuard("order.update_status", …)` transition table.
   */
  protected canTransition(role: 'cashier' | 'barista'): boolean {
    return this.can('order.update_status') && (this.hasRole('admin') || this.hasRole(role));
  }

  /** Mirrors the backend's per-status cancel guards. UI gating only. */
  protected canCancel(): boolean {
    const order = this.selected();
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

  protected readonly paymentMethodOptions = [
    { label: 'Cash', value: PaymentMethod.Cash },
    { label: 'QR', value: PaymentMethod.Qr },
  ];

  /** The order's payment balance, computed from the recorded payments. */
  protected balanceCents(order: Order): number {
    const total = parseDecimalToCents(order.total) ?? 0;
    return summarizePayments(total, order.payments).balanceCents;
  }

  protected readonly canPay = computed(() => {
    const order = this.selected();
    return (
      order !== null &&
      this.canAcceptPayment() &&
      this.balanceCents(order) > 0 &&
      order.status !== OrderStatus.Completed &&
      order.status !== OrderStatus.Cancelled
    );
  });

  async ngOnInit(): Promise<void> {
    await this.loadOrders();
  }

  protected async loadOrders(): Promise<void> {
    this.listLoading.set(true);
    this.error.set(null);
    try {
      this.orderList.set(
        this.isStaff() ? await this.orders.listOrders() : await this.orders.myOrders(),
      );
    } catch (error) {
      this.error.set(this.describe(error));
    } finally {
      this.listLoading.set(false);
    }
  }

  protected async selectOrder(order: Order): Promise<void> {
    this.error.set(null);
    this.paymentError.set(null);
    this.discountAmount.set(null);
    this.discountReason.set('');
    try {
      const detail = await this.orders.getOrder(order.id);
      this.selected.set(detail);
      const balance = this.balanceCents(detail);
      this.paymentAmount.set(balance > 0 ? balance / 100 : null);
    } catch (error) {
      this.error.set(this.describe(error));
    }
  }

  protected backToList(): void {
    this.selected.set(null);
    this.error.set(null);
    this.paymentError.set(null);
    void this.loadOrders();
  }

  protected async advance(status: OrderStatus): Promise<void> {
    const order = this.selected();
    if (!order) {
      return;
    }
    this.error.set(null);
    try {
      this.selected.set(await this.orders.advanceOrderStatus(order.id, status));
    } catch (error) {
      this.error.set(this.describe(error));
    }
  }

  protected async complete(): Promise<void> {
    const order = this.selected();
    if (!order) {
      return;
    }
    this.error.set(null);
    try {
      this.selected.set(await this.orders.completeOrder(order.id));
    } catch (error) {
      this.error.set(this.describe(error));
    }
  }

  protected async pay(): Promise<void> {
    const order = this.selected();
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
      const balance = this.balanceCents(this.selected() ?? order);
      this.paymentAmount.set(balance > 0 ? balance / 100 : null);
      await this.loadReceipt(order.id);
    } catch (error) {
      this.paymentError.set(this.describe(error));
    } finally {
      this.paying.set(false);
    }
  }

  protected async applyPromotion(): Promise<void> {
    const order = this.selected();
    const code = this.promotionCode();
    if (!order || !code.trim()) {
      return;
    }
    this.error.set(null);
    try {
      this.selected.set(await this.orders.applyOrderPromotion(order.id, code.trim()));
      this.promotionCode.set('');
    } catch (error) {
      this.error.set(this.describe(error));
    }
  }

  protected readonly promotionCode = signal('');

  protected async applyDiscount(): Promise<void> {
    const order = this.selected();
    const amount = this.discountAmount();
    if (!order || !amount || amount <= 0 || !this.discountReason().trim()) {
      return;
    }
    this.error.set(null);
    try {
      this.selected.set(
        await this.orders.applyManualDiscount(
          order.id,
          centsToDecimalString(dollarsToCents(amount)),
          this.discountReason().trim(),
        ),
      );
      this.discountAmount.set(null);
      this.discountReason.set('');
    } catch (error) {
      this.error.set(this.describe(error));
    }
  }

  protected async showReceipt(): Promise<void> {
    const order = this.selected();
    if (!order) {
      return;
    }
    await this.loadReceipt(order.id);
    this.receiptVisible.set(true);
  }

  protected dateOnly(value: string): string {
    return value.slice(0, 10);
  }

  protected statusSeverity(
    status: OrderStatus,
  ): 'success' | 'info' | 'warn' | 'danger' | 'secondary' {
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
    const order = this.selected();
    if (!order) {
      return;
    }
    this.selected.set(await this.orders.getOrder(order.id));
  }

  private describe(error: unknown): string {
    if (error instanceof OrderError) {
      return error.message;
    }
    return error instanceof Error ? error.message : 'Something went wrong.';
  }
}
