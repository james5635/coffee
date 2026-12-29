import { fireEvent, render, screen, waitFor } from '@testing-library/angular';
import { beforeEach, describe, expect, it, vi } from 'vitest';
import { AuthStateService } from '../../services/auth-state.service';
import { OrderService } from '../../services/order.service';
import { PaymentMethod } from '../../../graphql/generated/graphql';
import { PaymentsComponent } from './payments.component';

type MutableSignal<T> = { set: (value: T) => void; (): T };

type PaymentsInstance = {
  paymentAmount: MutableSignal<number | null>;
  refundAmount: MutableSignal<number | null>;
  paymentMethod: MutableSignal<PaymentMethod>;
  paymentReference: MutableSignal<string>;
};

function paymentsInstance(fixture: { componentInstance: unknown }): PaymentsInstance {
  return fixture.componentInstance as unknown as PaymentsInstance;
}

const order = {
  id: 'o1',
  orderNumber: '1042',
  status: 'READY',
  orderType: 'TAKEAWAY',
  customerName: 'Cara Customer',
  notes: '',
  subtotal: '5.00',
  discountAmount: '0.00',
  promotionCode: null,
  promotionDiscount: '0.00',
  taxAmount: '0.00',
  total: '5.00',
  currency: 'USD',
  createdAt: '2026-12-18T08:00:00Z',
  updatedAt: '2026-12-18T08:00:00Z',
  completedAt: null,
  items: [],
  payments: [
    { id: 'pay1', kind: 'PAYMENT', status: 'SUCCEEDED', method: 'CASH', amount: '3.00', externalReference: null, createdAt: '', settledAt: '' },
  ],
  statusHistory: [],
};

describe('PaymentsComponent', () => {
  let orders: Record<string, ReturnType<typeof vi.fn>>;

  beforeEach(() => {
    orders = {
      listOrders: vi.fn().mockResolvedValue([order]),
      getOrder: vi.fn().mockResolvedValue(order),
      recordPayment: vi.fn().mockResolvedValue({ id: 'pay2' }),
      issueRefund: vi.fn().mockResolvedValue({ id: 'ref1' }),
      completeOrder: vi.fn().mockResolvedValue({ ...order, status: 'COMPLETED' }),
      receipt: vi.fn().mockResolvedValue(null),
    };
  });

  async function setup() {
    return render(PaymentsComponent, {
      providers: [
        { provide: OrderService, useValue: orders },
        { provide: AuthStateService, useValue: { hasPermission: () => true } },
      ],
    });
  }

  it('lists recent orders', async () => {
    await setup();
    expect(await screen.findByText('#1042')).toBeTruthy();
  });

  it('opens an order and shows its balance', async () => {
    await setup();
    fireEvent.click(await screen.findByRole('button', { name: 'Open' }));
    await waitFor(() => expect(orders['getOrder']).toHaveBeenCalledWith('o1'));
    expect(await screen.findByText('Order #1042')).toBeTruthy();
    expect(screen.getByText('$2.00')).toBeTruthy();
  });

  it('records a payment for the selected order', async () => {
    await setup();
    fireEvent.click(await screen.findByRole('button', { name: 'Open' }));
    await screen.findByText('Order #1042');
    fireEvent.click(screen.getByRole('button', { name: /Record/ }));
    await waitFor(() =>
      expect(orders['recordPayment']).toHaveBeenCalledWith(
        expect.objectContaining({ orderId: 'o1', method: 'CASH', amount: '2.00' }),
      ),
    );
  });

  it('pre-fills the payment and refund amounts in dollars, not cents', async () => {
    const { fixture } = await setup();
    fireEvent.click(await screen.findByRole('button', { name: 'Open' }));
    await screen.findByText('Order #1042');
    const instance = paymentsInstance(fixture);
    expect(instance.paymentAmount()).toBe(2);
    expect(instance.refundAmount()).toBe(3);
  });

  it('submits a typed dollar amount as decimal dollars, not as cents', async () => {
    const { fixture } = await setup();
    fireEvent.click(await screen.findByRole('button', { name: 'Open' }));
    await screen.findByText('Order #1042');
    paymentsInstance(fixture).paymentAmount.set(1.5);
    fixture.detectChanges();
    fireEvent.click(screen.getByRole('button', { name: /Record/ }));
    await waitFor(() =>
      expect(orders['recordPayment']).toHaveBeenCalledWith(
        expect.objectContaining({ orderId: 'o1', amount: '1.50' }),
      ),
    );
  });

  it('submits a typed refund dollar amount as decimal dollars, not as cents', async () => {
    const { fixture } = await setup();
    fireEvent.click(await screen.findByRole('button', { name: 'Open' }));
    await screen.findByText('Order #1042');
    paymentsInstance(fixture).refundAmount.set(1.25);
    fixture.detectChanges();
    fireEvent.click(screen.getByRole('button', { name: /Refund/ }));
    await waitFor(() =>
      expect(orders['issueRefund']).toHaveBeenCalledWith(
        expect.objectContaining({ orderId: 'o1', amount: '1.25' }),
      ),
    );
  });

  it('does not submit a QR payment without a reference', async () => {
    const { fixture } = await setup();
    fireEvent.click(await screen.findByRole('button', { name: 'Open' }));
    await screen.findByText('Order #1042');
    const instance = paymentsInstance(fixture);
    instance.paymentMethod.set(PaymentMethod.Qr);
    instance.paymentReference.set('');
    fixture.detectChanges();
    fireEvent.click(screen.getByRole('button', { name: /Record/ }));
    await new Promise((resolve) => setTimeout(resolve, 50));
    expect(orders['recordPayment']).not.toHaveBeenCalled();
  });
});
