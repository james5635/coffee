import { Component, DestroyRef, OnInit, computed, inject, signal } from '@angular/core';
import { FormsModule } from '@angular/forms';
import { CartDialogComponent } from './cart-dialog.component';
import { ButtonModule } from '@openng/optimus-ui/button';
import { CardModule } from '@openng/optimus-ui/card';
import { CheckboxModule } from '@openng/optimus-ui/checkbox';
import { DialogModule } from '@openng/optimus-ui/dialog';
import { InputNumberModule } from '@openng/optimus-ui/inputnumber';
import { MessageModule } from '@openng/optimus-ui/message';
import { RadioButtonModule } from '@openng/optimus-ui/radiobutton';
import { SkeletonModule } from '@openng/optimus-ui/skeleton';
import { TextareaModule } from '@openng/optimus-ui/textarea';
import { CartService } from '../../services/cart.service';
import { CatalogService, Category, Product } from '../../services/catalog.service';
import { formatCents, formatMoney, parseDecimalToCents } from '../../utils/money';
import { createDelayedLoading } from '../../utils/delayed-loading';

/** One modifier group of the open product. */
type ProductGroup = Product['modifierGroups'][number];

/**
 * Public menu: categories, available products and the modifier dialog. Adding
 * a product puts it in the shared cart without leaving the menu.
 */
@Component({
  selector: 'app-menu',
  imports: [
    FormsModule,
    CartDialogComponent,
    ButtonModule,
    CardModule,
    CheckboxModule,
    DialogModule,
    InputNumberModule,
    MessageModule,
    RadioButtonModule,
    SkeletonModule,
    TextareaModule,
  ],
  templateUrl: './menu.component.html',
})
export class MenuComponent implements OnInit {
  private readonly catalog = inject(CatalogService);
  protected readonly cart = inject(CartService);
  protected readonly cartDialogVisible = signal(false);
  private readonly skeleton = createDelayedLoading(inject(DestroyRef));

  protected readonly categories = signal<Category[]>([]);
  protected readonly products = signal<Product[]>([]);
  protected readonly selectedCategory = signal<string | null>(null);
  protected readonly loading = this.skeleton.showSkeleton;
  protected readonly error = signal<string | null>(null);

  // Modifier dialog state.
  protected readonly activeProduct = signal<Product | null>(null);
  protected readonly dialogVisible = signal(false);
  protected readonly selections = signal<Record<string, string[]>>({});
  protected readonly quantity = signal(1);
  protected readonly instructions = signal('');
  protected readonly attempt = signal(false);

  protected readonly formatMoney = formatMoney;

  protected readonly dialogTotal = computed(() => {
    const product = this.activeProduct();
    if (!product) {
      return '';
    }
    let cents = parseDecimalToCents(product.price) ?? 0;
    for (const group of product.modifierGroups) {
      for (const modifier of group.modifiers) {
        if (this.isSelected(group.id, modifier.id)) {
          cents += parseDecimalToCents(modifier.priceDelta) ?? 0;
        }
      }
    }
    return formatCents(cents * this.quantity());
  });

  async ngOnInit(): Promise<void> {
    await this.load();
  }

  protected async load(): Promise<void> {
    this.skeleton.start();
    this.error.set(null);
    // Drop the previous category's products up front so a failed load
    // cannot leave them on screen under the newly selected category.
    this.products.set([]);
    try {
      const [categories, products] = await Promise.all([
        this.catalog.categories(),
        this.catalog.products(this.selectedCategory()),
      ]);
      this.categories.set(categories);
      this.products.set(products);
    } catch {
      this.error.set('Unable to load the menu. Please try again.');
    } finally {
      await this.skeleton.finish();
    }
  }

  protected async selectCategory(id: string | null): Promise<void> {
    this.selectedCategory.set(id);
    await this.load();
  }

  protected open(product: Product): void {
    this.activeProduct.set(product);
    this.selections.set({});
    this.quantity.set(1);
    this.instructions.set('');
    this.attempt.set(false);
    this.dialogVisible.set(true);
  }

  protected isSelected(groupId: string, modifierId: string): boolean {
    return (this.selections()[groupId] ?? []).includes(modifierId);
  }

  protected toggleModifier(group: ProductGroup, modifierId: string): void {
    const single = group.maxSelections === 1;
    this.selections.update((current) => {
      const selected = current[group.id] ?? [];
      const without = selected.filter((id) => id !== modifierId);
      if (selected.includes(modifierId)) {
        return { ...current, [group.id]: without };
      }
      return { ...current, [group.id]: single ? [modifierId] : [...selected, modifierId] };
    });
  }

  /** Whether a group violates its min/max/required constraints. */
  protected groupInvalid(group: ProductGroup): boolean {
    const count = (this.selections()[group.id] ?? []).length;
    return (
      count < group.minSelections ||
      count > group.maxSelections ||
      (group.isRequired && count === 0)
    );
  }

  protected formInvalid(): boolean {
    return (this.activeProduct()?.modifierGroups ?? []).some((group) => this.groupInvalid(group));
  }

  protected addToCart(): void {
    this.attempt.set(true);
    const product = this.activeProduct();
    if (!product || this.formInvalid()) {
      return;
    }
    const modifiers = product.modifierGroups.flatMap((group) =>
      group.modifiers
        .filter((modifier) => this.isSelected(group.id, modifier.id))
        .map((modifier) => ({
          id: modifier.id,
          name: modifier.name,
          priceDelta: modifier.priceDelta,
        })),
    );
    this.cart.add({
      product,
      modifiers,
      quantity: this.quantity(),
      instructions: this.instructions().trim(),
    });
    this.dialogVisible.set(false);
  }
}
