import { Component } from '@angular/core';
import { provideRouter, Router } from '@angular/router';
import { fireEvent, render, screen, waitFor } from '@testing-library/angular';
import { beforeEach, describe, expect, it, vi } from 'vitest';
import { AuthStateService } from '../../services/auth-state.service';
import { CartService } from '../../services/cart.service';
import { CatalogService } from '../../services/catalog.service';
import { OrderService } from '../../services/order.service';
import { MenuComponent } from './menu.component';

@Component({ selector: 'app-blank', template: '' })
class BlankComponent {}

const cappuccino = {
  id: 'p1',
  categoryId: null,
  name: 'Cappuccino',
  description: 'Milk coffee',
  price: '3.75',
  sku: 'CAP',
  imageUrl: '',
  isAvailable: true,
  isArchived: false,
  modifierGroups: [
    {
      id: 'g1',
      name: 'Milk',
      minSelections: 1,
      maxSelections: 1,
      isRequired: true,
      sortOrder: 0,
      modifiers: [{ id: 'm1', name: 'Oat milk', priceDelta: '0.75', sortOrder: 0 }],
    },
  ],
};

describe('MenuComponent', () => {
  let catalog: {
    categories: ReturnType<typeof vi.fn>;
    products: ReturnType<typeof vi.fn>;
  };

  beforeEach(() => {
    catalog = {
      categories: vi
        .fn()
        .mockResolvedValue([
          {
            id: 'c1',
            name: 'Coffee',
            description: '',
            sortOrder: 0,
            isActive: true,
            isArchived: false,
          },
        ]),
      products: vi.fn().mockResolvedValue([cappuccino]),
    };
  });

  function testProviders() {
    return [
      provideRouter([]),
      { provide: CatalogService, useValue: catalog },
      {
        provide: AuthStateService,
        useValue: { hasPermission: () => false, roles: () => ['customer'] },
      },
      {
        provide: OrderService,
        useValue: { customers: vi.fn().mockResolvedValue([]), placeOrder: vi.fn() },
      },
    ];
  }

  async function setup() {
    const rendered = await render(MenuComponent, { providers: testProviders() });
    const router = rendered.fixture.debugElement.injector.get(Router);
    const navigate = vi.spyOn(router, 'navigate').mockResolvedValue(true);
    const cart = rendered.fixture.debugElement.injector.get(CartService);
    return { ...rendered, navigate, cart };
  }

  it('opens the cart dialog from the Cart button without navigating to /order', async () => {
    const { fixture, navigate } = await setup();
    fireEvent.click(screen.getByRole('button', { name: 'Cart' }));
    const instance = fixture.componentInstance as unknown as { cartDialogVisible: () => boolean };
    expect(instance.cartDialogVisible()).toBe(true);
    expect(screen.getByText('The cart is empty.')).toBeTruthy();
    expect(navigate).not.toHaveBeenCalled();
  });

  it('lists categories and products', async () => {
    await setup();
    expect(await screen.findByText('Cappuccino')).toBeTruthy();
    expect(screen.getByRole('button', { name: 'Coffee' })).toBeTruthy();
  });

  it('clears the previous products when a category load fails', async () => {
    await setup();
    expect(await screen.findByText('Cappuccino')).toBeTruthy();

    catalog.products.mockRejectedValue(new Error('products failed'));
    fireEvent.click(screen.getByRole('button', { name: 'Coffee' }));

    expect(await screen.findByText('Unable to load the menu. Please try again.')).toBeTruthy();
    expect(screen.queryByText('Cappuccino')).toBeNull();
  });

  it('shows the category navigation horizontally on all screen sizes', async () => {
    const { fixture } = await setup();
    const host = fixture.nativeElement as HTMLElement;
    const nav = host.querySelector('[aria-label="Categories"] > div') as HTMLElement;
    const layout = nav.parentElement?.parentElement as HTMLElement;
    expect(nav.classList.contains('flex')).toBe(true);
    expect(nav.classList.contains('overflow-x-auto')).toBe(true);
    expect(nav.classList.contains('md:flex-col')).toBe(false);
    expect(layout.classList.contains('md:grid-cols-[13rem_1fr]')).toBe(false);
  });

  it('requires the modifier group before adding to the cart', async () => {
    const { cart, navigate } = await setup();
    fireEvent.click(await screen.findByRole('button', { name: 'Add' }));

    fireEvent.click(screen.getByRole('button', { name: 'Add to order · $3.75' }));
    expect(cart.lines()).toHaveLength(0);

    fireEvent.click(screen.getByLabelText(/Oat milk/));
    fireEvent.click(screen.getByRole('button', { name: 'Add to order · $4.50' }));

    await waitFor(() => expect(cart.lines()).toHaveLength(1));
    expect(cart.lines()[0].modifiers[0].name).toBe('Oat milk');
    expect(navigate).not.toHaveBeenCalled();
  });

  it('does not flash a skeleton when the menu loads quickly', async () => {
    vi.useFakeTimers();
    try {
      const { fixture } = await render(MenuComponent, {
        providers: testProviders(),
        detectChangesOnRender: false,
      });
      fixture.detectChanges();
      await Promise.resolve();
      await Promise.resolve();
      fixture.detectChanges();

      expect(screen.getByText('Cappuccino')).toBeTruthy();
      expect(fixture.nativeElement.querySelector('p-skeleton')).toBeNull();
      vi.advanceTimersByTime(1000);
      fixture.detectChanges();
      expect(fixture.nativeElement.querySelector('p-skeleton')).toBeNull();
    } finally {
      vi.useRealTimers();
    }
  });

  it('shows a skeleton only after the delay and holds it briefly on a slow load', async () => {
    vi.useFakeTimers();
    let resolveProducts!: (products: unknown[]) => void;
    catalog.products = vi.fn(
      () =>
        new Promise<unknown[]>((resolve) => {
          resolveProducts = resolve;
        }),
    );
    try {
      const { fixture } = await render(MenuComponent, {
        providers: testProviders(),
        detectChangesOnRender: false,
      });
      fixture.detectChanges();
      await Promise.resolve();
      fixture.detectChanges();
      expect(fixture.nativeElement.querySelector('p-skeleton')).toBeNull();

      vi.advanceTimersByTime(250);
      fixture.detectChanges();
      expect(fixture.nativeElement.querySelector('p-skeleton')).toBeTruthy();

      resolveProducts([cappuccino]);
      await Promise.resolve();
      await Promise.resolve();
      fixture.detectChanges();
      expect(fixture.nativeElement.querySelector('p-skeleton')).toBeTruthy();

      vi.advanceTimersByTime(400);
      await Promise.resolve();
      fixture.detectChanges();
      expect(fixture.nativeElement.querySelector('p-skeleton')).toBeNull();
      expect(screen.getByText('Cappuccino')).toBeTruthy();
    } finally {
      vi.useRealTimers();
    }
  });
});
