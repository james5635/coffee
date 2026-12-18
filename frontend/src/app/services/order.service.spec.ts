import { TestBed } from '@angular/core/testing';
import { beforeEach, describe, expect, it, vi } from 'vitest';
import { OrderType } from '../../graphql/generated/graphql';
import { AuthService } from './auth.service';
import { OrderService } from './order.service';

describe('OrderService', () => {
  let auth: { query: ReturnType<typeof vi.fn> };
  let service: OrderService;

  beforeEach(() => {
    auth = { query: vi.fn() };
    TestBed.configureTestingModule({
      providers: [OrderService, { provide: AuthService, useValue: auth }],
    });
    service = TestBed.inject(OrderService);
  });

  it('places an order through the typed document and returns the payload', async () => {
    auth.query.mockResolvedValue({ data: { placeOrder: { id: 'o1', orderNumber: '1042' } } });
    const result = await service.placeOrder({
      orderType: OrderType.Takeaway,
      items: [{ productId: 'p1', quantity: 1 }],
    });
    expect(result).toEqual({ id: 'o1', orderNumber: '1042' });
    expect(auth.query).toHaveBeenCalledWith(
      expect.objectContaining({
        variables: {
          input: { orderType: OrderType.Takeaway, items: [{ productId: 'p1', quantity: 1 }] },
        },
      }),
    );
  });

  it('maps GraphQL errors to a typed OrderError', async () => {
    auth.query.mockResolvedValue({
      errors: [{ message: 'nope', extensions: { code: 'FORBIDDEN' } }],
    });
    await expect(service.listOrders()).rejects.toMatchObject({ code: 'FORBIDDEN', name: 'OrderError' });
  });

  it('treats a missing payload as an internal error', async () => {
    auth.query.mockResolvedValue({ data: {} });
    await expect(service.myOrders()).rejects.toMatchObject({ code: 'INTERNAL' });
  });

  it('records a payment and returns it', async () => {
    auth.query.mockResolvedValue({ data: { recordPayment: { id: 'pay1', amount: '5.00' } } });
    const payment = await service.recordPayment({ orderId: 'o1', method: 'CASH' as never, amount: '5.00' });
    expect(payment).toEqual({ id: 'pay1', amount: '5.00' });
  });
});
