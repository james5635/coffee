import { computed, Injectable, signal } from '@angular/core';
import { Product } from './catalog.service';
import { parseDecimalToCents } from '../utils/money';

/** A modifier chosen for a cart line. */
export interface CartModifier {
  id: string;
  name: string;
  priceDelta: string;
}

/** One line of the in-progress order. */
export interface CartItem {
  key: string;
  product: Product;
  modifiers: CartModifier[];
  quantity: number;
  instructions: string;
}

/**
 * In-memory cart shared by the menu and order screens. Prices shown here are
 * estimates from catalog data; the backend computes the authoritative totals
 * when the order is placed.
 */
@Injectable({ providedIn: 'root' })
export class CartService {
  private readonly items = signal<CartItem[]>([]);

  readonly lines = this.items.asReadonly();

  readonly count = computed(() => this.items().reduce((sum, item) => sum + item.quantity, 0));

  readonly estimatedSubtotalCents = computed(() =>
    this.items().reduce((sum, item) => sum + this.unitCents(item) * item.quantity, 0),
  );

  /** Unit price in cents: product price plus selected modifier deltas. */
  unitCents(item: CartItem): number {
    const base = parseDecimalToCents(item.product.price) ?? 0;
    const modifiers = item.modifiers.reduce(
      (sum, modifier) => sum + (parseDecimalToCents(modifier.priceDelta) ?? 0),
      0,
    );
    return base + modifiers;
  }

  add(item: Omit<CartItem, 'key'>): void {
    const key = [
      item.product.id,
      item.modifiers.map((modifier) => modifier.id).sort().join('-'),
      item.instructions.trim(),
    ].join('|');
    this.items.update((items) => {
      const existing = items.find((line) => line.key === key);
      if (existing) {
        return items.map((line) =>
          line.key === key ? { ...line, quantity: line.quantity + item.quantity } : line,
        );
      }
      return [...items, { ...item, key }];
    });
  }

  setQuantity(key: string, quantity: number): void {
    if (quantity < 1) {
      this.remove(key);
      return;
    }
    this.items.update((items) =>
      items.map((line) => (line.key === key ? { ...line, quantity } : line)),
    );
  }

  remove(key: string): void {
    this.items.update((items) => items.filter((line) => line.key !== key));
  }

  clear(): void {
    this.items.set([]);
  }
}
