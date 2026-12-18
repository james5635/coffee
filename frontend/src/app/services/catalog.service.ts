import { inject, Injectable } from '@angular/core';
import {
  CategoriesDocument,
  CategoriesQuery,
  ProductsDocument,
  ProductsQuery,
  RecipesDocument,
  RecipesQuery,
} from '../../graphql/generated/graphql';
import { AuthService } from './auth.service';
import { GraphQLResponse, graphQLErrorCode } from './graphql.service';

/** A catalog category. */
export type Category = CategoriesQuery['categories'][number];

/** A sellable catalog product with its modifier groups. */
export type Product = ProductsQuery['products'][number];

/**
 * Public catalog reads (categories and products). Anonymous callers are
 * allowed by the backend; when a token is held the same calls also see
 * staff-only rows if `includeUnavailable` is used.
 */
@Injectable({ providedIn: 'root' })
export class CatalogService {
  private readonly auth = inject(AuthService);

  /** Loads active categories (all of them for admins via `includeInactive`). */
  async categories(includeInactive = false): Promise<Category[]> {
    const response = await this.auth.query<CategoriesQuery>({
      query: CategoriesDocument,
    });
    const categories = this.unwrap(response, response.data?.categories, 'load the menu');
    if (includeInactive) {
      return categories;
    }
    return categories.filter((category) => category.isActive && !category.isArchived);
  }

  /** Loads a product's recipe lines (staff only; the backend enforces it). */
  async recipes(productId: string): Promise<RecipesQuery['recipes']> {
    const response = await this.auth.query<RecipesQuery>({
      query: RecipesDocument,
      variables: { productId },
    });
    return this.unwrap(response, response.data?.recipes, 'load the recipe');
  }

  /** Loads sellable products, optionally for one category. */
  async products(categoryId?: string | null): Promise<Product[]> {
    const response = await this.auth.query<ProductsQuery>({
      query: ProductsDocument,
      variables: { categoryId: categoryId ?? null },
    });
    return this.unwrap(response, response.data?.products, 'load the products');
  }

  private unwrap<T>(response: GraphQLResponse<unknown>, value: T | null | undefined, action: string): T {
    const error = response.errors?.[0];
    if (error) {
      throw new Error(`${graphQLErrorCode(error) ?? 'INTERNAL'}: ${error.message ?? 'request failed'}`);
    }
    if (value === undefined || value === null) {
      throw new Error(`Unable to ${action}.`);
    }
    return value;
  }
}
