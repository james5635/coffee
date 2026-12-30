import { Component, DestroyRef, OnInit, inject, signal } from '@angular/core';
import { ButtonModule } from '@openng/optimus-ui/button';
import { CardModule } from '@openng/optimus-ui/card';
import { DialogModule } from '@openng/optimus-ui/dialog';
import { MessageModule } from '@openng/optimus-ui/message';
import { SkeletonModule } from '@openng/optimus-ui/skeleton';
import { TagModule } from '@openng/optimus-ui/tag';
import { OrderStatus } from '../../../graphql/generated/graphql';
import type { RecipesQuery } from '../../../graphql/generated/graphql';
import type { Order } from '../../services/order.service';
import { CatalogService } from '../../services/catalog.service';
import { OrderError, OrderService } from '../../services/order.service';
import { createDelayedLoading } from '../../utils/delayed-loading';

/**
 * Preparation: accepted and preparing orders, oldest first. Baristas
 * move an order through preparing → ready; the backend validates each step.
 */
@Component({
  selector: 'app-prep',
  imports: [ButtonModule, CardModule, DialogModule, MessageModule, SkeletonModule, TagModule],
  templateUrl: './prep.component.html',
})
export class PrepComponent implements OnInit {
  private readonly orders = inject(OrderService);
  private readonly catalog = inject(CatalogService);
  private readonly destroyRef = inject(DestroyRef);
  private readonly queueSkeleton = createDelayedLoading(this.destroyRef);
  private readonly recipeSkeleton = createDelayedLoading(this.destroyRef);

  protected readonly OrderStatus = OrderStatus;
  protected readonly tab = signal<'queue' | 'all'>('queue');
  protected readonly loadedTab = signal<'queue' | 'all' | null>(null);
  protected readonly switching = signal(false);
  protected readonly queue = signal<Order[]>([]);
  protected readonly loading = this.queueSkeleton.showSkeleton;
  protected readonly error = signal<string | null>(null);
  protected readonly busy = signal<string | null>(null);

  protected readonly recipeVisible = signal(false);
  protected readonly recipeTitle = signal('');
  protected readonly recipeLines = signal<RecipesQuery['recipes']>([]);
  protected readonly recipeLoading = this.recipeSkeleton.showSkeleton;

  async ngOnInit(): Promise<void> {
    await this.load();
  }

  protected async load(): Promise<void> {
    this.queueSkeleton.start();
    this.error.set(null);
    try {
      this.queue.set(await this.orders.preparationQueue(this.tab() === 'all'));
    } catch {
      this.error.set('Unable to load the preparation queue.');
    } finally {
      this.loadedTab.set(this.tab());
      this.switching.set(false);
      await this.queueSkeleton.finish();
    }
  }

  protected async selectTab(tab: 'queue' | 'all'): Promise<void> {
    if (this.tab() === tab) {
      return;
    }
    this.switching.set(true);
    this.loadedTab.set(null);
    this.tab.set(tab);
    await this.load();
  }

  protected async start(order: Order): Promise<void> {
    await this.advance(order, OrderStatus.Preparing);
  }

  protected async ready(order: Order): Promise<void> {
    await this.advance(order, OrderStatus.Ready);
  }

  private async advance(order: Order, status: OrderStatus): Promise<void> {
    this.busy.set(order.id);
    this.error.set(null);
    try {
      await this.orders.advanceOrderStatus(order.id, status);
      await this.load();
    } catch (error) {
      this.error.set(this.describe(error));
    } finally {
      this.busy.set(null);
    }
  }

  protected async showRecipe(productId: string | null, productName: string): Promise<void> {
    if (!productId) {
      return;
    }
    this.recipeTitle.set(productName);
    this.recipeLines.set([]);
    this.recipeVisible.set(true);
    this.recipeSkeleton.start();
    try {
      this.recipeLines.set(await this.catalog.recipes(productId));
    } catch {
      this.recipeLines.set([]);
    } finally {
      await this.recipeSkeleton.finish();
    }
  }

  protected elapsed(createdAt: string): string {
    const minutes = Math.max(0, Math.round((Date.now() - new Date(createdAt).getTime()) / 60000));
    return minutes < 60 ? `${minutes} min` : `${Math.floor(minutes / 60)} h ${minutes % 60} min`;
  }

  private describe(error: unknown): string {
    if (error instanceof OrderError) {
      if (error.code === 'INVALID_STATE') {
        return 'The order changed in the meantime. Reloading.';
      }
      if (error.code === 'FORBIDDEN') {
        return 'You are not allowed to update this order.';
      }
    }
    return 'Unable to update the order.';
  }
}
