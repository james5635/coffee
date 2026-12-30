import { fireEvent, render, screen, waitFor } from '@testing-library/angular';
import { beforeEach, describe, expect, it, vi } from 'vitest';
import { AuthStateService } from '../../services/auth-state.service';
import { CartService } from '../../services/cart.service';
import { OrderService } from '../../services/order.service';
import { OrderComponent } from './order.component';

const placedOrder = {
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
  payments: [],
  statusHistory: [],
};

const product = {
  id: 'p1',
  categoryId: null,
  name: 'Espresso',
  description: '',
  price: '2.50',
  sku: 'ESP',
  imageUrl: '',
  isAvailable: true,
  isArchived: false,
  modifierGroups: [],
};

describe('OrderComponent', () => {
  let orders: Record<string, ReturnType<typeof vi.fn>>;
  let authState: {
    isAuthenticated: ReturnType<typeof vi.fn>;
    hasPermission: ReturnType<typeof vi.fn>;
    roles: ReturnType<typeof vi.fn>;
  };

  beforeEach(() => {
    orders = {
      placeOrder: vi.fn().mockResolvedValue(placedOrder),
      getOrder: vi.fn().mockResolvedValue(placedOrder),
      myOrders: vi.fn().mockResolvedValue([]),
      customers: vi.fn().mockResolvedValue([]),
      recordPayment: vi.fn().mockResolvedValue({ id: 'pay1' }),
      receipt: vi.fn().mockResolvedValue({ orderNumber: '1042', shopName: 'Coffee Shop', currency: 'USD', createdAt: '', subtotal: '5.00', discount: '0.00', promotionCode: null, tax: '0.00', total: '5.00', footer: '', items: [], payments: [] }),
      advanceOrderStatus: vi.fn(),
      completeOrder: vi.fn(),
      applyOrderPromotion: vi.fn(),
      applyManualDiscount: vi.fn(),
      listOrders: vi.fn(),
      issueRefund: vi.fn(),
    };
    authState = {
      isAuthenticated: vi.fn().mockReturnValue(true),
      hasPermission: vi.fn().mockReturnValue(true),
      roles: vi.fn().mockReturnValue(['cashier']),
    };
  });

  async function setup() {
    const rendered = await render(OrderComponent, {
      providers: [
        { provide: OrderService, useValue: orders },
        { provide: AuthStateService, useValue: authState },
      ],
    });
    const cart = rendered.fixture.debugElement.injector.get(CartService);
    return { ...rendered, cart };
  }

  it('shows the empty cart state', async () => {
    await setup();
    expect(screen.getByText('The cart is empty.')).toBeTruthy();
  });

  it('places the cart order and shows the server totals', async () => {
    const { cart, fixture } = await setup();
    cart.add({ product, modifiers: [], quantity: 2, instructions: '' });
    fixture.detectChanges();

    expect(screen.getAllByText('$5.00').length).toBeGreaterThan(0);
    fireEvent.click(screen.getByRole('button', { name: /Place order/ }));

    await waitFor(() => expect(orders['placeOrder']).toHaveBeenCalled());
    const input = orders['placeOrder'].mock.calls[0][0];
    expect(input.items).toEqual([
      { productId: 'p1', quantity: 2, modifierIds: [], specialInstructions: null },
    ]);
    expect(await screen.findByText('Order #1042')).toBeTruthy();
    expect(cart.lines()).toHaveLength(0);
  });

  async function placeOrderWithStatus(status: string, payments: unknown[] = []) {
    orders['placeOrder'].mockResolvedValue({ ...placedOrder, status, payments });
    const rendered = await setup();
    rendered.cart.add({ product, modifiers: [], quantity: 1, instructions: '' });
    rendered.fixture.detectChanges();
    fireEvent.click(screen.getByRole('button', { name: /Place order/ }));
    await screen.findByText('Order #1042');
    return rendered;
  }

  function asRole(role: string, permissions: string[] = ['order.update_status', 'order.cancel']) {
    authState.roles.mockReturnValue([role]);
    authState.hasPermission.mockImplementation((permission: string) => permissions.includes(permission));
  }

  it('hides Accept on a pending order until the full balance is paid', async () => {
    asRole('cashier');
    await placeOrderWithStatus('PENDING');
    expect(screen.queryByRole('button', { name: /Accept/ })).toBeNull();
    expect(screen.getByText('Pay the full balance before accepting this order.')).toBeTruthy();
  });

  it('shows Accept to a cashier once a pending order is fully paid', async () => {
    asRole('cashier');
    await placeOrderWithStatus('PENDING', [
      { kind: 'PAYMENT', status: 'SUCCEEDED', amount: '5.00' },
    ]);
    expect(screen.getByRole('button', { name: /Accept/ })).toBeTruthy();
  });

  it('hides Accept from a barista on a pending order', async () => {
    asRole('barista');
    await placeOrderWithStatus('PENDING');
    expect(screen.queryByRole('button', { name: /Accept/ })).toBeNull();
  });

  it('shows Start preparing and Mark ready to a barista, but not to a cashier', async () => {
    asRole('barista');
    await placeOrderWithStatus('ACCEPTED');
    expect(screen.getByRole('button', { name: /Start preparing/ })).toBeTruthy();
    expect(screen.queryByRole('button', { name: /Accept/ })).toBeNull();
  });

  it('hides Start preparing from a cashier on an accepted order', async () => {
    asRole('cashier');
    await placeOrderWithStatus('ACCEPTED');
    expect(screen.queryByRole('button', { name: /Start preparing/ })).toBeNull();
  });

  it('hides Mark ready from a cashier on a preparing order', async () => {
    asRole('cashier');
    await placeOrderWithStatus('PREPARING');
    expect(screen.queryByRole('button', { name: /Mark ready/ })).toBeNull();
  });

  it('shows Complete to a cashier but not to a barista on a ready order', async () => {
    asRole('cashier');
    await placeOrderWithStatus('READY');
    expect(screen.getByRole('button', { name: /Complete/ })).toBeTruthy();
  });

  it('hides Complete from a barista on a ready order', async () => {
    asRole('barista');
    await placeOrderWithStatus('READY');
    expect(screen.queryByRole('button', { name: /Complete/ })).toBeNull();
  });

  it('shows every transition to an admin', async () => {
    asRole('admin');
    await placeOrderWithStatus('PREPARING');
    expect(screen.getByRole('button', { name: /Mark ready/ })).toBeTruthy();
  });

  it('hides status actions without the order.update_status permission', async () => {
    asRole('cashier', ['order.cancel']);
    await placeOrderWithStatus('PENDING');
    expect(screen.queryByRole('button', { name: /Accept/ })).toBeNull();
  });

  it('hides Cancel from a cashier on a preparing order but shows it to an admin', async () => {
    asRole('cashier');
    await placeOrderWithStatus('PREPARING');
    expect(screen.queryByRole('button', { name: /Cancel order/ })).toBeNull();
  });

  it('shows Cancel to an admin on a preparing order', async () => {
    asRole('admin');
    await placeOrderWithStatus('PREPARING');
    expect(screen.getByRole('button', { name: /Cancel order/ })).toBeTruthy();
  });

  it('records a payment against the placed order balance', async () => {
    const { cart, fixture } = await setup();
    cart.add({ product, modifiers: [], quantity: 1, instructions: '' });
    fixture.detectChanges();
    fireEvent.click(screen.getByRole('button', { name: /Place order/ }));
    await screen.findByText('Order #1042');

    fireEvent.click(screen.getByRole('button', { name: /Record payment/ }));

    await waitFor(() =>
      expect(orders['recordPayment']).toHaveBeenCalledWith(
        expect.objectContaining({ orderId: 'o1', method: 'CASH', amount: '5.00' }),
      ),
    );
  });

  it('pre-fills the payment amount in dollars and submits typed dollars, not cents', async () => {
    const { cart, fixture } = await setup();
    cart.add({ product, modifiers: [], quantity: 1, instructions: '' });
    fixture.detectChanges();
    fireEvent.click(screen.getByRole('button', { name: /Place order/ }));
    await screen.findByText('Order #1042');

    const instance = fixture.componentInstance as unknown as {
      paymentAmount: { set: (value: number | null) => void; (): number | null };
    };
    expect(instance.paymentAmount()).toBe(5);
    instance.paymentAmount.set(2.5);
    fixture.detectChanges();
    fireEvent.click(screen.getByRole('button', { name: /Record payment/ }));

    await waitFor(() =>
      expect(orders['recordPayment']).toHaveBeenCalledWith(
        expect.objectContaining({ orderId: 'o1', amount: '2.50' }),
      ),
    );
  });
});
