import { inject, Injectable } from '@angular/core';
import {
  AdvanceOrderStatusDocument,
  AdvanceOrderStatusMutation,
  ApplyManualDiscountDocument,
  ApplyManualDiscountMutation,
  ApplyOrderPromotionDocument,
  ApplyOrderPromotionMutation,
  CompleteOrderDocument,
  CompleteOrderMutation,
  CustomersDocument,
  CustomersQuery,
  IssueRefundDocument,
  IssueRefundMutation,
  MyOrdersDocument,
  MyOrdersQuery,
  OrderDetailFragment,
  OrderDocument,
  OrderQuery,
  OrdersDocument,
  OrdersQuery,
  PlaceOrderDocument,
  PlaceOrderMutation,
  PreparationQueueDocument,
  PreparationQueueQuery,
  ReceiptDocument,
  ReceiptQuery,
  RecordPaymentDocument,
  RecordPaymentMutation,
} from '../../graphql/generated/graphql';
import type {
  IssueRefundInput,
  OrderStatus,
  PlaceOrderInput,
  RecordPaymentInput,
} from '../../graphql/generated/graphql';
import { AuthService } from './auth.service';
import { GraphQLError, GraphQLResponse, graphQLErrorCode } from './graphql.service';

/**
 * Thrown by `OrderService`; `code` carries the backend GraphQL error code
 * (`BAD_USER_INPUT`, `INVALID_STATE`, `NOT_FOUND`, `FORBIDDEN`,
 * `INSUFFICIENT_BALANCE`, auth codes, or `INTERNAL`).
 */
export class OrderError extends Error {
  constructor(
    readonly code: string,
    message?: string,
  ) {
    super(message ?? code);
    this.name = 'OrderError';
  }
}

/** The order graph node shared by every order operation. */
export type Order = OrderDetailFragment;

/** One recorded payment/refund event. */
export type Payment = RecordPaymentMutation['recordPayment'];

export type OrderDetail = Order;

/**
 * Order, payment and preparation operations through the typed documents.
 *
 * Every call goes through `AuthService.query`, so token refresh on expiry
 * applies unchanged. The backend remains the permission boundary and surfaces
 * `FORBIDDEN`, `INVALID_STATE` or `INSUFFICIENT_BALANCE` as error codes.
 */
@Injectable({ providedIn: 'root' })
export class OrderService {
  private readonly auth = inject(AuthService);

  /** Places an order; totals are computed server-side. */
  async placeOrder(input: PlaceOrderInput): Promise<OrderDetail> {
    const response = await this.auth.query<PlaceOrderMutation>({
      query: PlaceOrderDocument,
      variables: { input },
    });
    return this.unwrap(response, response.data?.placeOrder, 'place the order');
  }

  /** Loads an order (staff or the owning customer; the backend enforces access). */
  async getOrder(id: string): Promise<OrderDetail> {
    const response = await this.auth.query<OrderQuery>({
      query: OrderDocument,
      variables: { id },
    });
    return this.unwrap(response, response.data?.order, 'load the order');
  }

  /** Lists orders for staff, newest first. */
  async listOrders(status?: OrderStatus | null, pageSize = 25): Promise<OrderDetail[]> {
    const response = await this.auth.query<OrdersQuery>({
      query: OrdersDocument,
      variables: { status: status ?? null, pageSize, pageOffset: 0 },
    });
    return this.unwrap(response, response.data?.orders, 'load the orders');
  }

  /** Lists the signed-in customer's own orders. */
  async myOrders(): Promise<OrderDetail[]> {
    const response = await this.auth.query<MyOrdersQuery>({
      query: MyOrdersDocument,
      variables: { pageSize: 25, pageOffset: 0 },
    });
    return this.unwrap(response, response.data?.myOrders, 'load your orders');
  }

  /** Loads the preparation view (queue: accepted/preparing; all also includes ready). */
  async preparationQueue(includeReady = false): Promise<OrderDetail[]> {
    const response = await this.auth.query<PreparationQueueQuery>({
      query: PreparationQueueDocument,
      variables: { includeReady },
    });
    return this.unwrap(response, response.data?.preparationQueue, 'load the preparation queue');
  }

  /** Advances an order through the allowed lifecycle transitions. */
  async advanceOrderStatus(orderId: string, status: OrderStatus): Promise<OrderDetail> {
    const response = await this.auth.query<AdvanceOrderStatusMutation>({
      query: AdvanceOrderStatusDocument,
      variables: { orderId, status },
    });
    return this.unwrap(response, response.data?.advanceOrderStatus, 'update the order status');
  }

  /** Completes a ready order; an admin may force it with a recorded reason. */
  async completeOrder(orderId: string, forceReason?: string): Promise<OrderDetail> {
    const response = await this.auth.query<CompleteOrderMutation>({
      query: CompleteOrderDocument,
      variables: { orderId, forceReason: forceReason ?? null },
    });
    return this.unwrap(response, response.data?.completeOrder, 'complete the order');
  }

  /** Attaches an active promotion to a pending order. */
  async applyOrderPromotion(orderId: string, code: string): Promise<OrderDetail> {
    const response = await this.auth.query<ApplyOrderPromotionMutation>({
      query: ApplyOrderPromotionDocument,
      variables: { orderId, code },
    });
    return this.unwrap(response, response.data?.applyOrderPromotion, 'apply the promotion');
  }

  /** Applies an admin manual discount to a pending order. */
  async applyManualDiscount(orderId: string, amount: string, reason: string): Promise<OrderDetail> {
    const response = await this.auth.query<ApplyManualDiscountMutation>({
      query: ApplyManualDiscountDocument,
      variables: { orderId, amount, reason },
    });
    return this.unwrap(response, response.data?.applyManualDiscount, 'apply the discount');
  }

  /** Searches customers for attaching to a counter order. */
  async customers(q = ''): Promise<CustomersQuery['customers']> {
    const response = await this.auth.query<CustomersQuery>({
      query: CustomersDocument,
      variables: { q: q || null },
    });
    return this.unwrap(response, response.data?.customers, 'load customers');
  }

  /** Records a payment against an order balance. */
  async recordPayment(input: RecordPaymentInput): Promise<Payment> {
    const response = await this.auth.query<RecordPaymentMutation>({
      query: RecordPaymentDocument,
      variables: { input },
    });
    return this.unwrap(response, response.data?.recordPayment, 'record the payment');
  }

  /** Issues a refund against an order's recorded payments. */
  async issueRefund(input: IssueRefundInput): Promise<Payment> {
    const response = await this.auth.query<IssueRefundMutation>({
      query: IssueRefundDocument,
      variables: { input },
    });
    return this.unwrap(response, response.data?.issueRefund, 'issue the refund');
  }

  /** Builds the receipt-ready record for an order. */
  async receipt(orderId: string): Promise<ReceiptQuery['receipt']> {
    const response = await this.auth.query<ReceiptQuery>({
      query: ReceiptDocument,
      variables: { orderId },
    });
    return this.unwrap(response, response.data?.receipt, 'load the receipt');
  }

  /** Converts a GraphQL error response into a typed `OrderError`. */
  private unwrap<T>(
    response: GraphQLResponse<unknown>,
    value: T | null | undefined,
    action: string,
  ): T {
    const error: GraphQLError | undefined = response.errors?.[0];
    if (error) {
      throw new OrderError(graphQLErrorCode(error) ?? 'INTERNAL', error.message);
    }
    if (value === undefined || value === null) {
      throw new OrderError('INTERNAL', `Unable to ${action}.`);
    }
    return value;
  }
}
