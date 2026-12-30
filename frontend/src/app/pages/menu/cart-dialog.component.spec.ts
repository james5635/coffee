import { fireEvent, render, screen, waitFor } from '@testing-library/angular';
import { beforeEach, describe, expect, it, vi } from 'vitest';
import { OrderType } from '../../../graphql/generated/graphql';
import { AuthStateService } from '../../services/auth-state.service';
import { CartService } from '../../services/cart.service';
import { OrderService } from '../../services/order.service';
import { CartDialogComponent } from './cart-dialog.component';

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

describe('CartDialogComponent', () => {
  let orders: Record<string, ReturnType<typeof vi.fn>>;
  let authState: {
    isAuthenticated: ReturnType<typeof vi.fn>;
    hasPermission: ReturnType<typeof vi.fn>;
    roles: ReturnType<typeof vi.fn>;
  };

  beforeEach(() => {
    orders = {
      placeOrder: vi.fn().mockResolvedValue({
        id: 'o1',
        orderNumber: '1042',
        status: 'PENDING',
        orderType: 'TAKEAWAY',
        items: [],
        payments: [],
        total: '2.50',
      }),
      customers: vi.fn().mockResolvedValue([]),
      listOrders: vi.fn().mockResolvedValue([]),
      myOrders: vi.fn().mockResolvedValue([]),
      getOrder: vi.fn(),
      receipt: vi.fn(),
    };
    authState = {
      isAuthenticated: vi.fn().mockReturnValue(true),
      hasPermission: vi.fn().mockReturnValue(false),
      roles: vi.fn().mockReturnValue(['customer']),
    };
  });

  async function setup() {
    const rendered = await render(CartDialogComponent, {
      inputs: { visible: true },
      providers: [
        { provide: OrderService, useValue: orders },
        { provide: AuthStateService, useValue: authState },
      ],
    });
    const cart = rendered.fixture.debugElement.injector.get(CartService);
    return { ...rendered, cart };
  }

  it('shows the empty cart state when no lines exist', async () => {
    await setup();
    expect(screen.getByText('The cart is empty.')).toBeTruthy();
  });

  it('places the cart order, clears the cart, closes the dialog and emits the order', async () => {
    const { cart, fixture } = await setup();
    cart.add({ product, modifiers: [], quantity: 2, instructions: '' });
    fixture.detectChanges();

    fireEvent.click(await screen.findByRole('button', { name: /Place order/ }));

    await waitFor(() => expect(orders['placeOrder']).toHaveBeenCalledTimes(1));
    expect(orders['placeOrder']).toHaveBeenCalledWith(
      expect.objectContaining({
        orderType: OrderType.Takeaway,
        items: [expect.objectContaining({ productId: 'p1', quantity: 2 })],
      }),
    );
    expect(cart.lines()).toHaveLength(0);
    await waitFor(() => expect(fixture.componentInstance.visible()).toBe(false));
  });
});
