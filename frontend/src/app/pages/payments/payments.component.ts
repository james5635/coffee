import { Component, DestroyRef, OnInit, computed, inject, signal } from '@angular/core';
import { FormsModule } from '@angular/forms';
import { ButtonModule } from '@openng/optimus-ui/button';
import { CardModule } from '@openng/optimus-ui/card';
import { DialogModule } from '@openng/optimus-ui/dialog';
import { InputNumberModule } from '@openng/optimus-ui/inputnumber';
import { InputTextModule } from '@openng/optimus-ui/inputtext';
import { MessageModule } from '@openng/optimus-ui/message';
import { SelectModule } from '@openng/optimus-ui/select';
import { TableModule } from '@openng/optimus-ui/table';
import { TagModule } from '@openng/optimus-ui/tag';
import { OrderStatus, PaymentMethod } from '../../../graphql/generated/graphql';
import type { ReceiptQuery } from '../../../graphql/generated/graphql';
import type { Order } from '../../services/order.service';
import { AuthStateService } from '../../services/auth-state.service';
import { OrderError, OrderService } from '../../services/order.service';
import { centsToDecimalString, dollarsToCents, formatCents, formatMoney, parseDecimalToCents } from '../../utils/money';
import { summarizePayments } from '../../utils/payments';
import { createDelayedLoading } from '../../utils/delayed-loading';

/** Payments & refunds workspace: pick an order, then record or refund money. */
@Component({
  selector: 'app-payments',
  imports: [
    FormsModule,
    ButtonModule,
    CardModule,
    DialogModule,
    InputNumberModule,
    InputTextModule,
    MessageModule,
    SelectModule,
    TableModule,
    TagModule,
  ],
  templateUrl: './payments.component.html',
})
export class PaymentsComponent implements OnInit {
  private readonly orders = inject(OrderService);
  private readonly authState = inject(AuthStateService);
  private readonly skeleton = createDelayedLoading(inject(DestroyRef));

  protected readonly OrderStatus = OrderStatus;
  protected readonly PaymentMethod = PaymentMethod;
  protected readonly formatMoney = formatMoney;
  protected readonly formatCents = formatCents;

  protected readonly recent = signal<Order[]>([]);
  protected readonly selected = signal<Order | null>(null);
  protected readonly loading = this.skeleton.showSkeleton;
  protected readonly error = signal<string | null>(null);
  protected readonly busy = signal(false);

  protected readonly paymentMethod = signal<PaymentMethod>(PaymentMethod.Cash);
  protected readonly paymentAmount = signal<number | null>(null);
  protected readonly paymentReference = signal('');
  protected readonly refundMethod = signal<PaymentMethod>(PaymentMethod.Cash);
  protected readonly refundAmount = signal<number | null>(null);

  protected readonly receipt = signal<ReceiptQuery['receipt'] | null>(null);
  protected readonly receiptVisible = signal(false);

  protected readonly methodOptions = [
    { label: 'Cash', value: PaymentMethod.Cash },
    { label: 'QR', value: PaymentMethod.Qr },
  ];

  protected readonly canAcceptPayment = computed(() => this.authState.hasPermission('payment.accept'));
  protected readonly canRefund = computed(() => this.authState.hasPermission('payment.refund'));

  /** Amounts are held in dollars (currency-mode input); a QR payment also needs a reference. */
  protected readonly canRecordPayment = computed(
    () =>
      (this.paymentAmount() ?? 0) > 0 &&
      (this.paymentMethod() !== PaymentMethod.Qr || this.paymentReference().trim().length > 0),
  );

  protected readonly totals = computed(() => {
    const order = this.selected();
    if (!order) {
      return { total: 0, paid: 0, refunded: 0, net: 0, balance: 0 };
    }
    const total = parseDecimalToCents(order.total) ?? 0;
    const summary = summarizePayments(total, order.payments);
    return {
      total,
      paid: summary.paidCents,
      refunded: summary.refundedCents,
      net: summary.netCents,
      balance: summary.balanceCents,
    };
  });

  async ngOnInit(): Promise<void> {
    await this.loadRecent();
  }

  protected async loadRecent(): Promise<void> {
    this.skeleton.start();
    this.error.set(null);
    try {
      this.recent.set(await this.orders.listOrders(null, 20));
    } catch {
      this.error.set('Unable to load orders.');
    } finally {
      await this.skeleton.finish();
    }
  }

  protected async select(order: Order): Promise<void> {
    this.error.set(null);
    try {
      this.selected.set(await this.orders.getOrder(order.id));
      // Currency-mode inputs work in dollars, so pre-fill dollars, not cents.
      this.paymentAmount.set(this.totals().balance > 0 ? this.totals().balance / 100 : null);
      this.refundAmount.set(this.totals().net > 0 ? this.totals().net / 100 : null);
    } catch {
      this.error.set('Unable to load the order.');
    }
  }

  protected async pay(): Promise<void> {
    const order = this.selected();
    const amount = this.paymentAmount();
    if (!order || !amount || amount <= 0 || this.busy() || !this.canRecordPayment()) {
      return;
    }
    this.busy.set(true);
    this.error.set(null);
    try {
      await this.orders.recordPayment({
        orderId: order.id,
        method: this.paymentMethod(),
        amount: centsToDecimalString(dollarsToCents(amount)),
        externalReference:
          this.paymentMethod() === PaymentMethod.Qr ? this.paymentReference().trim() || null : null,
      });
      await this.select(order);
      this.paymentReference.set('');
    } catch (error) {
      this.error.set(this.describe(error));
    } finally {
      this.busy.set(false);
    }
  }

  protected async refund(): Promise<void> {
    const order = this.selected();
    const amount = this.refundAmount();
    if (!order || !amount || amount <= 0 || this.busy()) {
      return;
    }
    this.busy.set(true);
    this.error.set(null);
    try {
      await this.orders.issueRefund({
        orderId: order.id,
        method: this.refundMethod(),
        amount: centsToDecimalString(dollarsToCents(amount)),
        externalReference: null,
      });
      await this.select(order);
    } catch (error) {
      this.error.set(this.describe(error));
    } finally {
      this.busy.set(false);
    }
  }

  protected async complete(): Promise<void> {
    const order = this.selected();
    if (!order || this.busy()) {
      return;
    }
    this.busy.set(true);
    this.error.set(null);
    try {
      this.selected.set(await this.orders.completeOrder(order.id));
    } catch (error) {
      this.error.set(this.describe(error));
    } finally {
      this.busy.set(false);
    }
  }

  protected async showReceipt(): Promise<void> {
    const order = this.selected();
    if (!order) {
      return;
    }
    try {
      this.receipt.set(await this.orders.receipt(order.id));
      this.receiptVisible.set(true);
    } catch {
      this.error.set('Unable to load the receipt.');
    }
  }

  private describe(error: unknown): string {
    if (error instanceof OrderError) {
      switch (error.code) {
        case 'INSUFFICIENT_BALANCE':
          return 'The amount exceeds the available balance.';
        case 'INVALID_STATE':
          return 'That action is not allowed for this order.';
        case 'FORBIDDEN':
          return 'You are not allowed to perform that action.';
        default:
          return 'Something went wrong. Please try again.';
      }
    }
    return 'Something went wrong. Please try again.';
  }
}
