export type Maybe<T> = T | null;
export type InputMaybe<T> = Maybe<T>;
/** All built-in and custom scalars, mapped to their actual values */
export type Scalars = {
  ID: { input: string; output: string; }
  String: { input: string; output: string; }
  Boolean: { input: boolean; output: boolean; }
  Int: { input: number; output: number; }
  Float: { input: number; output: number; }
  Decimal: { input: string; output: string; }
  Time: { input: string; output: string; }
};

export type AdjustStockInput = {
  inventoryItemId: Scalars['ID']['input'];
  note: Scalars['String']['input'];
  quantity: Scalars['Decimal']['input'];
  reason: Scalars['String']['input'];
};

export type AdjustStockPayload = {
  __typename?: 'AdjustStockPayload';
  inventoryItem: InventoryItem;
  movement: StockMovement;
};

export type ArchiveProductInput = {
  id: Scalars['ID']['input'];
};

export type ArchiveProductPayload = {
  __typename?: 'ArchiveProductPayload';
  product: Product;
};

export type AttachModifierGroupInput = {
  groupId: Scalars['ID']['input'];
  productId: Scalars['ID']['input'];
  sortOrder?: InputMaybe<Scalars['Int']['input']>;
};

export type AttachModifierGroupPayload = {
  __typename?: 'AttachModifierGroupPayload';
  product: Product;
};

export type AuthPayload = {
  __typename?: 'AuthPayload';
  accessToken: Scalars['String']['output'];
  expiresIn: Scalars['Int']['output'];
  refreshToken: Scalars['String']['output'];
  tokenType: Scalars['String']['output'];
};

export type Category = {
  __typename?: 'Category';
  description: Scalars['String']['output'];
  id: Scalars['ID']['output'];
  isActive: Scalars['Boolean']['output'];
  name: Scalars['String']['output'];
  sortOrder: Scalars['Int']['output'];
};

export type CreateCategoryInput = {
  description?: InputMaybe<Scalars['String']['input']>;
  name: Scalars['String']['input'];
  sortOrder?: InputMaybe<Scalars['Int']['input']>;
};

export type CreateCategoryPayload = {
  __typename?: 'CreateCategoryPayload';
  category: Category;
};

export type CreateInventoryItemInput = {
  lowStockThreshold: Scalars['Decimal']['input'];
  name: Scalars['String']['input'];
  supplierId?: InputMaybe<Scalars['ID']['input']>;
  unit: Scalars['String']['input'];
  unitCost?: InputMaybe<Scalars['Decimal']['input']>;
};

export type CreateInventoryItemPayload = {
  __typename?: 'CreateInventoryItemPayload';
  inventoryItem: InventoryItem;
};

export type CreateModifierGroupInput = {
  isRequired?: InputMaybe<Scalars['Boolean']['input']>;
  maxSelections?: InputMaybe<Scalars['Int']['input']>;
  minSelections?: InputMaybe<Scalars['Int']['input']>;
  name: Scalars['String']['input'];
};

export type CreateModifierGroupPayload = {
  __typename?: 'CreateModifierGroupPayload';
  modifierGroup: ModifierGroup;
};

export type CreateModifierInput = {
  groupId: Scalars['ID']['input'];
  name: Scalars['String']['input'];
  priceDelta: Scalars['Decimal']['input'];
  sortOrder?: InputMaybe<Scalars['Int']['input']>;
};

export type CreateModifierPayload = {
  __typename?: 'CreateModifierPayload';
  modifier: Modifier;
};

export type CreateProductInput = {
  categoryId?: InputMaybe<Scalars['ID']['input']>;
  description?: InputMaybe<Scalars['String']['input']>;
  name: Scalars['String']['input'];
  price: Scalars['Decimal']['input'];
  sku?: InputMaybe<Scalars['String']['input']>;
};

export type CreateProductPayload = {
  __typename?: 'CreateProductPayload';
  product: Product;
};

export type CreatePurchaseOrderInput = {
  notes?: InputMaybe<Scalars['String']['input']>;
  supplierId: Scalars['ID']['input'];
};

export type CreatePurchaseOrderLineInput = {
  inventoryItemId: Scalars['ID']['input'];
  purchaseOrderId: Scalars['ID']['input'];
  quantity: Scalars['Decimal']['input'];
  unitCost: Scalars['Decimal']['input'];
};

export type CreatePurchaseOrderLinePayload = {
  __typename?: 'CreatePurchaseOrderLinePayload';
  purchaseOrderLine: PurchaseOrderLine;
};

export type CreatePurchaseOrderPayload = {
  __typename?: 'CreatePurchaseOrderPayload';
  purchaseOrder: PurchaseOrder;
};

export type CreateRecipeInput = {
  inventoryItemId: Scalars['ID']['input'];
  preparationInstructions?: InputMaybe<Scalars['String']['input']>;
  productId: Scalars['ID']['input'];
  quantity: Scalars['Decimal']['input'];
  yield?: InputMaybe<Scalars['Decimal']['input']>;
};

export type CreateRecipePayload = {
  __typename?: 'CreateRecipePayload';
  recipe: RecipeLine;
};

export type CreateStaffUserInput = {
  displayName: Scalars['String']['input'];
  email: Scalars['String']['input'];
  password: Scalars['String']['input'];
  role: Scalars['String']['input'];
};

export type CreateSupplierInput = {
  contactName?: InputMaybe<Scalars['String']['input']>;
  email?: InputMaybe<Scalars['String']['input']>;
  name: Scalars['String']['input'];
  notes?: InputMaybe<Scalars['String']['input']>;
  phone?: InputMaybe<Scalars['String']['input']>;
};

export type CreateSupplierPayload = {
  __typename?: 'CreateSupplierPayload';
  supplier: Supplier;
};

export type DayPoint = {
  __typename?: 'DayPoint';
  day: Scalars['String']['output'];
  netSales: Scalars['Decimal']['output'];
  orderCount: Scalars['Int']['output'];
};

export type DeletePurchaseOrderLineInput = {
  id: Scalars['ID']['input'];
  purchaseOrderId: Scalars['ID']['input'];
};

export type DeletePurchaseOrderLinePayload = {
  __typename?: 'DeletePurchaseOrderLinePayload';
  id: Scalars['ID']['output'];
  purchaseOrderId: Scalars['ID']['output'];
};

export type DeleteRecipeInput = {
  inventoryItemId: Scalars['ID']['input'];
  productId: Scalars['ID']['input'];
};

export type DeleteRecipePayload = {
  __typename?: 'DeleteRecipePayload';
  inventoryItemId: Scalars['ID']['output'];
  productId: Scalars['ID']['output'];
};

export type DetachModifierGroupInput = {
  groupId: Scalars['ID']['input'];
  productId: Scalars['ID']['input'];
};

export type DetachModifierGroupPayload = {
  __typename?: 'DetachModifierGroupPayload';
  product: Product;
};

export type HourPoint = {
  __typename?: 'HourPoint';
  hour: Scalars['Int']['output'];
  orderCount: Scalars['Int']['output'];
};

export type InventoryItem = {
  __typename?: 'InventoryItem';
  id: Scalars['ID']['output'];
  isActive: Scalars['Boolean']['output'];
  isLowStock: Scalars['Boolean']['output'];
  lowStockThreshold: Scalars['Decimal']['output'];
  name: Scalars['String']['output'];
  quantity: Scalars['Decimal']['output'];
  supplierId?: Maybe<Scalars['ID']['output']>;
  supplierName?: Maybe<Scalars['String']['output']>;
  unit: Scalars['String']['output'];
  unitCost?: Maybe<Scalars['Decimal']['output']>;
  updatedAt: Scalars['Time']['output'];
};

export type IssueRefundInput = {
  amount: Scalars['Decimal']['input'];
  externalReference?: InputMaybe<Scalars['String']['input']>;
  method: PaymentMethod;
  orderId: Scalars['ID']['input'];
};

export type Modifier = {
  __typename?: 'Modifier';
  id: Scalars['ID']['output'];
  name: Scalars['String']['output'];
  priceDelta: Scalars['Decimal']['output'];
  sortOrder: Scalars['Int']['output'];
};

export type ModifierGroup = {
  __typename?: 'ModifierGroup';
  id: Scalars['ID']['output'];
  isRequired: Scalars['Boolean']['output'];
  maxSelections: Scalars['Int']['output'];
  minSelections: Scalars['Int']['output'];
  modifiers: Array<Modifier>;
  name: Scalars['String']['output'];
  sortOrder: Scalars['Int']['output'];
};

export type Mutation = {
  __typename?: 'Mutation';
  adjustStock: AdjustStockPayload;
  advanceOrderStatus: Order;
  archiveProduct: ArchiveProductPayload;
  attachModifierGroup: AttachModifierGroupPayload;
  cancelPurchaseOrder: PurchaseOrder;
  completeOrder: Order;
  createCategory: CreateCategoryPayload;
  createInventoryItem: CreateInventoryItemPayload;
  createModifier: CreateModifierPayload;
  createModifierGroup: CreateModifierGroupPayload;
  createProduct: CreateProductPayload;
  createPurchaseOrder: CreatePurchaseOrderPayload;
  createPurchaseOrderLine: CreatePurchaseOrderLinePayload;
  createRecipe: CreateRecipePayload;
  createStaffUser: Viewer;
  createSupplier: CreateSupplierPayload;
  deletePurchaseOrderLine: DeletePurchaseOrderLinePayload;
  deleteRecipe: DeleteRecipePayload;
  detachModifierGroup: DetachModifierGroupPayload;
  issueRefund: Payment;
  login: AuthPayload;
  logout: Scalars['Boolean']['output'];
  orderPurchaseOrder: PurchaseOrder;
  placeOrder: Order;
  receivePurchaseOrder: ReceivePurchaseOrderPayload;
  recordPayment: Payment;
  refreshToken: AuthPayload;
  registerCustomer: Viewer;
  restoreProduct: RestoreProductPayload;
  setProductImage: SetProductImagePayload;
  updateCategory: UpdateCategoryPayload;
  updateInventoryItem: UpdateInventoryItemPayload;
  updateModifier: UpdateModifierPayload;
  updateModifierGroup: UpdateModifierGroupPayload;
  updatePassword: Scalars['Boolean']['output'];
  updateProduct: UpdateProductPayload;
  updateProfile: Viewer;
  updatePurchaseOrder: UpdatePurchaseOrderPayload;
  updatePurchaseOrderLine: UpdatePurchaseOrderLinePayload;
  updateRecipe: UpdateRecipePayload;
  updateSupplier: UpdateSupplierPayload;
};


export type MutationAdjustStockArgs = {
  input: AdjustStockInput;
};


export type MutationAdvanceOrderStatusArgs = {
  orderId: Scalars['ID']['input'];
  status: OrderStatus;
};


export type MutationArchiveProductArgs = {
  input: ArchiveProductInput;
};


export type MutationAttachModifierGroupArgs = {
  input: AttachModifierGroupInput;
};


export type MutationCancelPurchaseOrderArgs = {
  id: Scalars['ID']['input'];
};


export type MutationCompleteOrderArgs = {
  orderId: Scalars['ID']['input'];
};


export type MutationCreateCategoryArgs = {
  input: CreateCategoryInput;
};


export type MutationCreateInventoryItemArgs = {
  input: CreateInventoryItemInput;
};


export type MutationCreateModifierArgs = {
  input: CreateModifierInput;
};


export type MutationCreateModifierGroupArgs = {
  input: CreateModifierGroupInput;
};


export type MutationCreateProductArgs = {
  input: CreateProductInput;
};


export type MutationCreatePurchaseOrderArgs = {
  input: CreatePurchaseOrderInput;
};


export type MutationCreatePurchaseOrderLineArgs = {
  input: CreatePurchaseOrderLineInput;
};


export type MutationCreateRecipeArgs = {
  input: CreateRecipeInput;
};


export type MutationCreateStaffUserArgs = {
  input: CreateStaffUserInput;
};


export type MutationCreateSupplierArgs = {
  input: CreateSupplierInput;
};


export type MutationDeletePurchaseOrderLineArgs = {
  input: DeletePurchaseOrderLineInput;
};


export type MutationDeleteRecipeArgs = {
  input: DeleteRecipeInput;
};


export type MutationDetachModifierGroupArgs = {
  input: DetachModifierGroupInput;
};


export type MutationIssueRefundArgs = {
  input: IssueRefundInput;
};


export type MutationLoginArgs = {
  email: Scalars['String']['input'];
  password: Scalars['String']['input'];
};


export type MutationOrderPurchaseOrderArgs = {
  id: Scalars['ID']['input'];
};


export type MutationPlaceOrderArgs = {
  input: PlaceOrderInput;
};


export type MutationReceivePurchaseOrderArgs = {
  input: ReceivePurchaseOrderInput;
};


export type MutationRecordPaymentArgs = {
  input: RecordPaymentInput;
};


export type MutationRegisterCustomerArgs = {
  input: RegisterCustomerInput;
};


export type MutationRestoreProductArgs = {
  input: RestoreProductInput;
};


export type MutationSetProductImageArgs = {
  input: SetProductImageInput;
};


export type MutationUpdateCategoryArgs = {
  input: UpdateCategoryInput;
};


export type MutationUpdateInventoryItemArgs = {
  input: UpdateInventoryItemInput;
};


export type MutationUpdateModifierArgs = {
  input: UpdateModifierInput;
};


export type MutationUpdateModifierGroupArgs = {
  input: UpdateModifierGroupInput;
};


export type MutationUpdatePasswordArgs = {
  currentPassword: Scalars['String']['input'];
  newPassword: Scalars['String']['input'];
};


export type MutationUpdateProductArgs = {
  input: UpdateProductInput;
};


export type MutationUpdateProfileArgs = {
  input: UpdateProfileInput;
};


export type MutationUpdatePurchaseOrderArgs = {
  input: UpdatePurchaseOrderInput;
};


export type MutationUpdatePurchaseOrderLineArgs = {
  input: UpdatePurchaseOrderLineInput;
};


export type MutationUpdateRecipeArgs = {
  input: UpdateRecipeInput;
};


export type MutationUpdateSupplierArgs = {
  input: UpdateSupplierInput;
};

export type Order = {
  __typename?: 'Order';
  completedAt?: Maybe<Scalars['Time']['output']>;
  createdAt: Scalars['Time']['output'];
  currency: Scalars['String']['output'];
  customerEmail?: Maybe<Scalars['String']['output']>;
  customerName?: Maybe<Scalars['String']['output']>;
  discountAmount: Scalars['Decimal']['output'];
  id: Scalars['ID']['output'];
  items: Array<OrderItem>;
  notes: Scalars['String']['output'];
  orderNumber: Scalars['ID']['output'];
  orderType: OrderType;
  payments: Array<Payment>;
  status: OrderStatus;
  subtotal: Scalars['Decimal']['output'];
  taxAmount: Scalars['Decimal']['output'];
  total: Scalars['Decimal']['output'];
  updatedAt: Scalars['Time']['output'];
};

export type OrderItem = {
  __typename?: 'OrderItem';
  id: Scalars['ID']['output'];
  lineTotal: Scalars['Decimal']['output'];
  modifiers: Array<OrderItemModifier>;
  productId?: Maybe<Scalars['ID']['output']>;
  productName: Scalars['String']['output'];
  quantity: Scalars['Int']['output'];
  specialInstructions: Scalars['String']['output'];
  unitPrice: Scalars['Decimal']['output'];
};

export type OrderItemModifier = {
  __typename?: 'OrderItemModifier';
  id: Scalars['ID']['output'];
  modifierId?: Maybe<Scalars['ID']['output']>;
  modifierName: Scalars['String']['output'];
  priceDelta: Scalars['Decimal']['output'];
};

export enum OrderStatus {
  Accepted = 'ACCEPTED',
  Cancelled = 'CANCELLED',
  Completed = 'COMPLETED',
  Pending = 'PENDING',
  Preparing = 'PREPARING',
  Ready = 'READY'
}

export enum OrderType {
  Delivery = 'DELIVERY',
  DineIn = 'DINE_IN',
  Takeaway = 'TAKEAWAY'
}

export type Payment = {
  __typename?: 'Payment';
  amount: Scalars['Decimal']['output'];
  createdAt: Scalars['Time']['output'];
  externalReference?: Maybe<Scalars['String']['output']>;
  id: Scalars['ID']['output'];
  kind: PaymentKind;
  method: PaymentMethod;
  settledAt?: Maybe<Scalars['Time']['output']>;
  status: PaymentStatus;
};

export enum PaymentKind {
  Payment = 'PAYMENT',
  Refund = 'REFUND'
}

export enum PaymentMethod {
  Cash = 'CASH',
  Qr = 'QR'
}

export type PaymentMethodPoint = {
  __typename?: 'PaymentMethodPoint';
  amount: Scalars['Decimal']['output'];
  count: Scalars['Int']['output'];
  method: PaymentMethod;
};

export enum PaymentStatus {
  Cancelled = 'CANCELLED',
  Failed = 'FAILED',
  Pending = 'PENDING',
  Succeeded = 'SUCCEEDED'
}

export type PlaceOrderInput = {
  customerEmail?: InputMaybe<Scalars['String']['input']>;
  customerName?: InputMaybe<Scalars['String']['input']>;
  items: Array<PlaceOrderItemInput>;
  notes?: InputMaybe<Scalars['String']['input']>;
  orderType: OrderType;
};

export type PlaceOrderItemInput = {
  modifierIds?: InputMaybe<Array<Scalars['ID']['input']>>;
  productId: Scalars['ID']['input'];
  quantity: Scalars['Int']['input'];
  specialInstructions?: InputMaybe<Scalars['String']['input']>;
};

export type Product = {
  __typename?: 'Product';
  categoryId?: Maybe<Scalars['ID']['output']>;
  description: Scalars['String']['output'];
  id: Scalars['ID']['output'];
  imageUrl: Scalars['String']['output'];
  isArchived: Scalars['Boolean']['output'];
  isAvailable: Scalars['Boolean']['output'];
  modifierGroups: Array<ModifierGroup>;
  name: Scalars['String']['output'];
  price: Scalars['Decimal']['output'];
  sku?: Maybe<Scalars['String']['output']>;
};

export type PurchaseOrder = {
  __typename?: 'PurchaseOrder';
  cancelledAt?: Maybe<Scalars['Time']['output']>;
  createdAt: Scalars['Time']['output'];
  createdBy?: Maybe<Scalars['ID']['output']>;
  id: Scalars['ID']['output'];
  lines: Array<PurchaseOrderLine>;
  notes: Scalars['String']['output'];
  orderedAt?: Maybe<Scalars['Time']['output']>;
  receivedAt?: Maybe<Scalars['Time']['output']>;
  status: PurchaseOrderStatus;
  supplierId: Scalars['ID']['output'];
  supplierName: Scalars['String']['output'];
  updatedAt: Scalars['Time']['output'];
};

export type PurchaseOrderLine = {
  __typename?: 'PurchaseOrderLine';
  id: Scalars['ID']['output'];
  ingredientName: Scalars['String']['output'];
  inventoryItemId: Scalars['ID']['output'];
  quantity: Scalars['Decimal']['output'];
  receivedQuantity: Scalars['Decimal']['output'];
  unitCost: Scalars['Decimal']['output'];
};

export type PurchaseOrderLineReceiptInput = {
  lineId: Scalars['ID']['input'];
  receivedQuantity: Scalars['Decimal']['input'];
};

export enum PurchaseOrderStatus {
  Cancelled = 'CANCELLED',
  Draft = 'DRAFT',
  Ordered = 'ORDERED',
  Received = 'RECEIVED'
}

export type Query = {
  __typename?: 'Query';
  categories: Array<Category>;
  inventoryItem: InventoryItem;
  inventoryItems: Array<InventoryItem>;
  lowStockInventory: Array<InventoryItem>;
  me: Viewer;
  order: Order;
  preparationQueue: Array<Order>;
  products: Array<Product>;
  purchaseOrder: PurchaseOrder;
  purchaseOrders: Array<PurchaseOrder>;
  recipes: Array<RecipeLine>;
  salesSummary: SalesSummary;
  stockMovements: Array<StockMovement>;
  supplier: Supplier;
  suppliers: Array<Supplier>;
};


export type QueryInventoryItemArgs = {
  id: Scalars['ID']['input'];
};


export type QueryOrderArgs = {
  id: Scalars['ID']['input'];
};


export type QueryProductsArgs = {
  categoryId?: InputMaybe<Scalars['ID']['input']>;
};


export type QueryPurchaseOrderArgs = {
  id: Scalars['ID']['input'];
};


export type QueryRecipesArgs = {
  productId: Scalars['ID']['input'];
};


export type QueryStockMovementsArgs = {
  inventoryItemId: Scalars['ID']['input'];
  limit?: InputMaybe<Scalars['Int']['input']>;
};


export type QuerySupplierArgs = {
  id: Scalars['ID']['input'];
};

export type ReceivePurchaseOrderInput = {
  id: Scalars['ID']['input'];
  lineReceipts: Array<PurchaseOrderLineReceiptInput>;
};

export type ReceivePurchaseOrderPayload = {
  __typename?: 'ReceivePurchaseOrderPayload';
  purchaseOrder: PurchaseOrder;
};

export type RecipeLine = {
  __typename?: 'RecipeLine';
  ingredientName: Scalars['String']['output'];
  ingredientUnit: Scalars['String']['output'];
  inventoryItemId: Scalars['ID']['output'];
  preparationInstructions: Scalars['String']['output'];
  quantity: Scalars['Decimal']['output'];
  yield: Scalars['Decimal']['output'];
};

export type RecordPaymentInput = {
  amount: Scalars['Decimal']['input'];
  externalReference?: InputMaybe<Scalars['String']['input']>;
  method: PaymentMethod;
  orderId: Scalars['ID']['input'];
};

export type RefundLine = {
  __typename?: 'RefundLine';
  amount: Scalars['Decimal']['output'];
  createdAt: Scalars['Time']['output'];
  orderNumber: Scalars['ID']['output'];
};

export type RefundSummary = {
  __typename?: 'RefundSummary';
  count: Scalars['Int']['output'];
  recent: Array<RefundLine>;
  total: Scalars['Decimal']['output'];
};

export type RegisterCustomerInput = {
  displayName: Scalars['String']['input'];
  email: Scalars['String']['input'];
  password: Scalars['String']['input'];
};

export type RestoreProductInput = {
  id: Scalars['ID']['input'];
};

export type RestoreProductPayload = {
  __typename?: 'RestoreProductPayload';
  product: Product;
};

export type SalesSnapshot = {
  __typename?: 'SalesSnapshot';
  averageOrderValue: Scalars['Decimal']['output'];
  grossSales: Scalars['Decimal']['output'];
  netSales: Scalars['Decimal']['output'];
  orderCount: Scalars['Int']['output'];
  refundCount: Scalars['Int']['output'];
  refundTotal: Scalars['Decimal']['output'];
};

export type SalesSummary = {
  __typename?: 'SalesSummary';
  currency: Scalars['String']['output'];
  hours: Array<HourPoint>;
  refunds: RefundSummary;
  split: Array<PaymentMethodPoint>;
  timezone: Scalars['String']['output'];
  today: SalesSnapshot;
  topItems: Array<TopItem>;
  trend: Array<DayPoint>;
  yesterday: SalesSnapshot;
};

export type SetProductImageInput = {
  imageUrl: Scalars['String']['input'];
  productId: Scalars['ID']['input'];
};

export type SetProductImagePayload = {
  __typename?: 'SetProductImagePayload';
  product: Product;
};

export type StockMovement = {
  __typename?: 'StockMovement';
  createdAt: Scalars['Time']['output'];
  id: Scalars['ID']['output'];
  inventoryItemId: Scalars['ID']['output'];
  note: Scalars['String']['output'];
  quantityDelta: Scalars['Decimal']['output'];
  reason: StockMovementReason;
  recordedBy?: Maybe<Scalars['ID']['output']>;
};

export enum StockMovementReason {
  Adjustment = 'ADJUSTMENT',
  Purchase = 'PURCHASE',
  Return = 'RETURN',
  Sale = 'SALE',
  Waste = 'WASTE'
}

export type Supplier = {
  __typename?: 'Supplier';
  contactName?: Maybe<Scalars['String']['output']>;
  createdAt: Scalars['Time']['output'];
  email?: Maybe<Scalars['String']['output']>;
  id: Scalars['ID']['output'];
  isActive: Scalars['Boolean']['output'];
  name: Scalars['String']['output'];
  notes: Scalars['String']['output'];
  phone?: Maybe<Scalars['String']['output']>;
};

export type TopItem = {
  __typename?: 'TopItem';
  productName: Scalars['String']['output'];
  quantity: Scalars['Int']['output'];
  revenue: Scalars['Decimal']['output'];
};

export type UpdateCategoryInput = {
  description: Scalars['String']['input'];
  id: Scalars['ID']['input'];
  isActive: Scalars['Boolean']['input'];
  name: Scalars['String']['input'];
  sortOrder: Scalars['Int']['input'];
};

export type UpdateCategoryPayload = {
  __typename?: 'UpdateCategoryPayload';
  category: Category;
};

export type UpdateInventoryItemInput = {
  id: Scalars['ID']['input'];
  isActive?: InputMaybe<Scalars['Boolean']['input']>;
  lowStockThreshold?: InputMaybe<Scalars['Decimal']['input']>;
  name?: InputMaybe<Scalars['String']['input']>;
  supplierId?: InputMaybe<Scalars['ID']['input']>;
  unit?: InputMaybe<Scalars['String']['input']>;
  unitCost?: InputMaybe<Scalars['Decimal']['input']>;
};

export type UpdateInventoryItemPayload = {
  __typename?: 'UpdateInventoryItemPayload';
  inventoryItem: InventoryItem;
};

export type UpdateModifierGroupInput = {
  id: Scalars['ID']['input'];
  isRequired: Scalars['Boolean']['input'];
  maxSelections: Scalars['Int']['input'];
  minSelections: Scalars['Int']['input'];
  name: Scalars['String']['input'];
};

export type UpdateModifierGroupPayload = {
  __typename?: 'UpdateModifierGroupPayload';
  modifierGroup: ModifierGroup;
};

export type UpdateModifierInput = {
  id: Scalars['ID']['input'];
  name: Scalars['String']['input'];
  priceDelta: Scalars['Decimal']['input'];
  sortOrder: Scalars['Int']['input'];
};

export type UpdateModifierPayload = {
  __typename?: 'UpdateModifierPayload';
  modifier: Modifier;
};

export type UpdateProductInput = {
  categoryId?: InputMaybe<Scalars['ID']['input']>;
  description: Scalars['String']['input'];
  id: Scalars['ID']['input'];
  isAvailable: Scalars['Boolean']['input'];
  name: Scalars['String']['input'];
  price: Scalars['Decimal']['input'];
  sku: Scalars['String']['input'];
};

export type UpdateProductPayload = {
  __typename?: 'UpdateProductPayload';
  product: Product;
};

export type UpdateProfileInput = {
  displayName?: InputMaybe<Scalars['String']['input']>;
  phone?: InputMaybe<Scalars['String']['input']>;
};

export type UpdatePurchaseOrderInput = {
  id: Scalars['ID']['input'];
  notes?: InputMaybe<Scalars['String']['input']>;
  supplierId?: InputMaybe<Scalars['ID']['input']>;
};

export type UpdatePurchaseOrderLineInput = {
  id: Scalars['ID']['input'];
  purchaseOrderId: Scalars['ID']['input'];
  quantity?: InputMaybe<Scalars['Decimal']['input']>;
  unitCost?: InputMaybe<Scalars['Decimal']['input']>;
};

export type UpdatePurchaseOrderLinePayload = {
  __typename?: 'UpdatePurchaseOrderLinePayload';
  purchaseOrderLine: PurchaseOrderLine;
};

export type UpdatePurchaseOrderPayload = {
  __typename?: 'UpdatePurchaseOrderPayload';
  purchaseOrder: PurchaseOrder;
};

export type UpdateRecipeInput = {
  inventoryItemId: Scalars['ID']['input'];
  preparationInstructions?: InputMaybe<Scalars['String']['input']>;
  productId: Scalars['ID']['input'];
  quantity?: InputMaybe<Scalars['Decimal']['input']>;
  yield?: InputMaybe<Scalars['Decimal']['input']>;
};

export type UpdateRecipePayload = {
  __typename?: 'UpdateRecipePayload';
  recipe: RecipeLine;
};

export type UpdateSupplierInput = {
  contactName?: InputMaybe<Scalars['String']['input']>;
  email?: InputMaybe<Scalars['String']['input']>;
  id: Scalars['ID']['input'];
  isActive?: InputMaybe<Scalars['Boolean']['input']>;
  name?: InputMaybe<Scalars['String']['input']>;
  notes?: InputMaybe<Scalars['String']['input']>;
  phone?: InputMaybe<Scalars['String']['input']>;
};

export type UpdateSupplierPayload = {
  __typename?: 'UpdateSupplierPayload';
  supplier: Supplier;
};

export type Viewer = {
  __typename?: 'Viewer';
  displayName: Scalars['String']['output'];
  email: Scalars['String']['output'];
  id: Scalars['ID']['output'];
  roles: Array<Scalars['String']['output']>;
};
