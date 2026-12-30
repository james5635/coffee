import { fireEvent, render, screen, waitFor } from '@testing-library/angular';
import { beforeEach, describe, expect, it, vi } from 'vitest';
import { CatalogService } from '../../services/catalog.service';
import { OrderService } from '../../services/order.service';
import { PrepComponent } from './prep.component';

const acceptedOrder = {
  id: 'o1',
  orderNumber: '1040',
  status: 'ACCEPTED',
  orderType: 'TAKEAWAY',
  customerName: 'Cara',
  notes: '',
  createdAt: new Date().toISOString(),
  items: [
    {
      id: 'i1',
      productId: 'p1',
      productName: 'Espresso',
      quantity: 2,
      specialInstructions: '',
      modifiers: [{ id: 'm1', modifierName: 'Oat milk' }],
    },
  ],
  payments: [],
  statusHistory: [],
};

describe('PrepComponent', () => {
  let orders: Record<string, ReturnType<typeof vi.fn>>;
  let catalog: Record<string, ReturnType<typeof vi.fn>>;

  beforeEach(() => {
    orders = {
      preparationQueue: vi.fn().mockResolvedValue([acceptedOrder]),
      advanceOrderStatus: vi.fn().mockResolvedValue({ ...acceptedOrder, status: 'PREPARING' }),
    };
    catalog = { recipes: vi.fn().mockResolvedValue([]) };
  });

  async function setup() {
    return render(PrepComponent, {
      providers: [
        { provide: OrderService, useValue: orders },
        { provide: CatalogService, useValue: catalog },
      ],
    });
  }

  it('renders the queue with items and customizations', async () => {
    await setup();
    expect(await screen.findByText('#1040')).toBeTruthy();
    expect(screen.getByText('2× Espresso')).toBeTruthy();
    expect(screen.getByText('· Oat milk')).toBeTruthy();
  });

  it('switches between Queue and All, passing includeReady only for All', async () => {
    const readyOrder = { ...acceptedOrder, id: 'o2', orderNumber: '1041', status: 'READY' };
    orders['preparationQueue'].mockImplementation((includeReady: boolean) =>
      Promise.resolve(includeReady ? [acceptedOrder, readyOrder] : [acceptedOrder]),
    );
    await setup();

    expect(await screen.findByText('#1040')).toBeTruthy();
    expect(orders['preparationQueue']).toHaveBeenLastCalledWith(false);
    expect(screen.queryByText('#1041')).toBeNull();

    fireEvent.click(screen.getByRole('button', { name: /All/ }));
    expect(await screen.findByText('#1041')).toBeTruthy();
    expect(orders['preparationQueue']).toHaveBeenLastCalledWith(true);
    expect(screen.getByRole('button', { name: /Start preparing/ })).toBeTruthy();
    expect(screen.queryByRole('button', { name: /Mark ready/ })).toBeNull();

    fireEvent.click(screen.getByRole('button', { name: /Queue/ }));
    await waitFor(() => expect(screen.queryByText('#1041')).toBeNull());
    expect(orders['preparationQueue']).toHaveBeenLastCalledWith(false);
  });

  it('does not flash the empty state while switching to All', async () => {
    let resolveAll!: (rows: unknown[]) => void;
    orders['preparationQueue'].mockImplementation((includeReady: boolean) =>
      includeReady
        ? new Promise<unknown[]>((resolve) => {
            resolveAll = resolve;
          })
        : Promise.resolve([]),
    );
    await setup();
    expect(await screen.findByText('Nothing waiting. The counter is clear.')).toBeTruthy();

    fireEvent.click(screen.getByRole('button', { name: /All/ }));
    expect(screen.queryByText('No preparation orders yet.')).toBeNull();
    expect(screen.queryByText('Nothing waiting. The counter is clear.')).toBeNull();

    resolveAll([{ ...acceptedOrder, id: 'o2', orderNumber: '1041', status: 'READY' }]);
    expect(await screen.findByText('#1041')).toBeTruthy();
  });

  it('starts preparing an accepted order and reloads the queue', async () => {
    await setup();
    fireEvent.click(await screen.findByRole('button', { name: /Start preparing/ }));
    await waitFor(() =>
      expect(orders['advanceOrderStatus']).toHaveBeenCalledWith('o1', 'PREPARING'),
    );
    expect(orders['preparationQueue']).toHaveBeenCalledTimes(2);
  });

  it('opens the recipe for an item', async () => {
    await setup();
    fireEvent.click(await screen.findByRole('button', { name: /Recipe/ }));
    await waitFor(() => expect(catalog['recipes']).toHaveBeenCalledWith('p1'));
  });

  it('shows a loading state instead of "no recipe" while the recipe is loading', async () => {
    let resolveRecipes!: (lines: unknown[]) => void;
    catalog['recipes'] = vi.fn(
      () =>
        new Promise<unknown[]>((resolve) => {
          resolveRecipes = resolve;
        }),
    );
    await setup();
    fireEvent.click(await screen.findByRole('button', { name: /Recipe/ }));
    await waitFor(() => expect(catalog['recipes']).toHaveBeenCalledWith('p1'));
    expect(await screen.findByText(/Loading recipe/, undefined, { timeout: 1000 })).toBeTruthy();
    expect(screen.queryByText(/No recipe recorded/)).toBeNull();
    resolveRecipes([
      {
        inventoryItemId: 'ing1',
        ingredientName: 'Espresso beans',
        ingredientUnit: 'g',
        quantity: '18',
        preparationInstructions: '',
      },
    ]);
    expect(await screen.findByText('Espresso beans', undefined, { timeout: 1500 })).toBeTruthy();
    expect(screen.queryByText(/Loading recipe/)).toBeNull();
  });

  it('shows "no recipe" only after an empty result has loaded', async () => {
    await setup();
    fireEvent.click(await screen.findByRole('button', { name: /Recipe/ }));
    expect(await screen.findByText(/No recipe recorded/)).toBeTruthy();
    expect(screen.queryByText(/Loading recipe/)).toBeNull();
  });
});
