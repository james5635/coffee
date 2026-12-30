import { fireEvent, render, screen, waitFor, within } from '@testing-library/angular';
import { beforeEach, describe, expect, it, vi } from 'vitest';
import { AuthStateService } from '../../services/auth-state.service';
import { OrderService } from '../../services/order.service';
import { OrderComponent } from './order.component';

const baseOrder = {
  id: 'o1',
  orderNumber: '1042',
  status: 'PENDING',
  orderType: 'TAKEAWAY',
  customerName: 'Cara',
  customerEmail: null,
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
  payments: [] as { id: string; kind: string; status: string; method: string; amount: string }[],
  statusHistory: [],
};

function orderWith(overrides: Partial<typeof baseOrder>) {
  return { ...baseOrder, ...overrides };
}

describe('OrderComponent', () => {
  let orders: Record<string, ReturnType<typeof vi.fn>>;
  let authState: {
    isAuthenticated: ReturnType<typeof vi.fn>;
    hasPermission: ReturnType<typeof vi.fn>;
    roles: ReturnType<typeof vi.fn>;
  };

  beforeEach(() => {
    orders = {
      listOrders: vi.fn().mockResolvedValue([baseOrder]),
      myOrders: vi.fn().mockResolvedValue([baseOrder]),
      getOrder: vi.fn().mockResolvedValue(baseOrder),
      recordPayment: vi.fn().mockResolvedValue({ id: 'pay1' }),
      advanceOrderStatus: vi.fn().mockResolvedValue(baseOrder),
      completeOrder: vi.fn().mockResolvedValue(baseOrder),
      applyOrderPromotion: vi.fn().mockResolvedValue(baseOrder),
      applyManualDiscount: vi.fn().mockResolvedValue(baseOrder),
      receipt: vi
        .fn()
        .mockResolvedValue({
          orderNumber: '1042',
          shopName: 'Coffee Shop',
          currency: 'USD',
          createdAt: '',
          subtotal: '5.00',
          discount: '0.00',
          promotionCode: null,
          tax: '0.00',
          total: '5.00',
          footer: '',
          items: [],
          payments: [],
        }),
    };
    authState = {
      isAuthenticated: vi.fn().mockReturnValue(true),
      hasPermission: vi.fn().mockReturnValue(true),
      roles: vi.fn().mockReturnValue(['cashier']),
    };
  });

  async function setup() {
    return render(OrderComponent, {
      providers: [
        { provide: OrderService, useValue: orders },
        { provide: AuthStateService, useValue: authState },
      ],
    });
  }

  function asRole(
    role: string,
    permissions: string[] = ['order.update_status', 'order.cancel', 'payment.accept'],
  ) {
    authState.roles.mockReturnValue([role]);
    authState.hasPermission.mockImplementation((permission: string) =>
      permissions.includes(permission),
    );
  }

  async function openOrder(overrides: Partial<typeof baseOrder> = {}) {
    const detail = orderWith(overrides);
    orders['listOrders'].mockResolvedValue([detail]);
    orders['myOrders'].mockResolvedValue([detail]);
    orders['getOrder'].mockResolvedValue(detail);
    const rendered = await setup();
    await screen.findByRole('button', { name: /#1042/ });
    fireEvent.click(screen.getByRole('button', { name: /#1042/ }));
    await screen.findByText('Order details, payment and status.');
    return rendered;
  }

  it('lists staff orders on init', async () => {
    asRole('cashier');
    await setup();
    expect(await screen.findByRole('button', { name: /#1042/ })).toBeTruthy();
    expect(orders['listOrders']).toHaveBeenCalledTimes(1);
    expect(screen.getByText('$5.00')).toBeTruthy();
  });

  it('lists only own orders for a customer', async () => {
    asRole('customer', ['order.cancel']);
    await setup();
    expect(await screen.findByRole('button', { name: /#1042/ })).toBeTruthy();
    expect(orders['myOrders']).toHaveBeenCalledTimes(1);
    expect(orders['listOrders']).not.toHaveBeenCalled();
  });

  it('shows an empty state when no orders exist', async () => {
    orders['listOrders'].mockResolvedValue([]);
    await setup();
    expect(await screen.findByText('No orders yet.')).toBeTruthy();
  });

  it('shows order detail with a breadcrumb and returns to the list from the Order crumb', async () => {
    asRole('cashier');
    await openOrder();
    expect(orders['getOrder']).toHaveBeenCalledWith('o1');
    expect(screen.getAllByText('Order #1042').length).toBeGreaterThan(0);
    const breadcrumb = document.querySelector('p-breadcrumb') as HTMLElement;
    expect(within(breadcrumb).getByText('Order')).toBeTruthy();
    expect(within(breadcrumb).getByText('Order #1042')).toBeTruthy();
    fireEvent.click(within(breadcrumb).getByText('Order'));
    await waitFor(() => expect(screen.getByRole('button', { name: /#1042/ })).toBeTruthy());

    expect(orders['listOrders']).toHaveBeenCalledTimes(2);
  });

  it('hides Accept on an unpaid pending order and shows it once paid in full', async () => {
    asRole('cashier');
    await openOrder();
    expect(screen.queryByRole('button', { name: /Accept/ })).toBeNull();
    expect(screen.getByText('Pay the full balance before accepting this order.')).toBeTruthy();

    const paid = orderWith({
      payments: [
        { id: 'pay1', kind: 'PAYMENT', status: 'SUCCEEDED', method: 'CASH', amount: '5.00' },
      ],
    });
    orders['getOrder'].mockResolvedValue(paid);
    fireEvent.click(screen.getByRole('button', { name: 'Back to orders' }));
    await screen.findByRole('button', { name: /#1042/ });
    fireEvent.click(screen.getByRole('button', { name: /#1042/ }));
    await waitFor(() => expect(screen.getByRole('button', { name: /Accept/ })).toBeTruthy());
  });

  it('shows Start preparing to a barista on an accepted order', async () => {
    asRole('barista');
    await openOrder({ status: 'ACCEPTED' });
    expect(screen.getByRole('button', { name: /Start preparing/ })).toBeTruthy();
  });

  it('hides Start preparing from a cashier', async () => {
    asRole('cashier');
    await openOrder({ status: 'ACCEPTED' });
    expect(screen.queryByRole('button', { name: /Start preparing/ })).toBeNull();
  });

  it('shows Complete to a cashier on a ready order', async () => {
    asRole('cashier');
    await openOrder({ status: 'READY' });
    expect(screen.getByRole('button', { name: /Complete/ })).toBeTruthy();
  });

  it('hides Complete from a barista on a ready order', async () => {
    asRole('barista');
    await openOrder({ status: 'READY' });
    expect(screen.queryByRole('button', { name: /Complete/ })).toBeNull();
  });

  it('records a payment with typed dollars against the selected order', async () => {
    asRole('cashier');
    const { fixture } = await openOrder();

    const instance = fixture.componentInstance as unknown as {
      paymentAmount: { set: (value: number | null) => void; (): number | null };
    };
    expect(instance.paymentAmount()).toBe(5);
    instance.paymentAmount.set(2.5);
    fixture.detectChanges();
    fireEvent.click(screen.getByRole('button', { name: /Record payment/ }));

    await waitFor(() =>
      expect(orders['recordPayment']).toHaveBeenCalledWith(
        expect.objectContaining({ orderId: 'o1', method: 'CASH', amount: '2.50' }),
      ),
    );
  });

  it('surfaces a list-load error', async () => {
    orders['listOrders'].mockRejectedValue(new Error('load failed'));
    await setup();
    expect(await screen.findByText('load failed')).toBeTruthy();
  });
});
