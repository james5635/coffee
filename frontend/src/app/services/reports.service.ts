import { inject, Injectable } from '@angular/core';
import {
  DashboardDocument,
  DashboardQuery,
  ExportFinancialReportDocument,
  ExportFinancialReportQuery,
  ExportInventoryReportDocument,
  ExportInventoryReportQuery,
  ExportSalesReportDocument,
  ExportSalesReportQuery,
  FinancialReportDocument,
  FinancialReportQuery,
  InventoryReportDocument,
  InventoryReportQuery,
  SalesReportDocument,
  SalesReportQuery,
  SalesSummaryDocument,
  SalesSummaryQuery,
} from '../../graphql/generated/graphql';
import { AuthService } from './auth.service';
import { GraphQLResponse, graphQLErrorCode } from './graphql.service';

/** The role-shaped dashboard payload. */
export type Dashboard = DashboardQuery['dashboard'];

/** A period sales report. */
export type SalesReport = SalesReportQuery['salesReport'];

/** A period inventory report. */
export type InventoryReport = InventoryReportQuery['inventoryReport'];

/** A period financial report. */
export type FinancialReport = FinancialReportQuery['financialReport'];

/** The sales summary shown on the reports screen. */
export type SalesSummary = SalesSummaryQuery['salesSummary'];

/**
 * Reporting reads. The backend enforces the access matrix: admin full,
 * cashier today's sales only, barista and customer none.
 */
@Injectable({ providedIn: 'root' })
export class ReportsService {
  private readonly auth = inject(AuthService);

  async salesSummary(): Promise<SalesSummary> {
    const response = await this.auth.query<SalesSummaryQuery>({ query: SalesSummaryDocument });
    return this.unwrap(response, response.data?.salesSummary, 'load the sales summary');
  }

  async dashboard(): Promise<Dashboard> {
    const response = await this.auth.query<DashboardQuery>({ query: DashboardDocument });
    return this.unwrap(response, response.data?.dashboard, 'load the dashboard');
  }

  async salesReport(start: string, end: string): Promise<SalesReport> {
    const response = await this.auth.query<SalesReportQuery>({
      query: SalesReportDocument,
      variables: { start, end },
    });
    return this.unwrap(response, response.data?.salesReport, 'load the sales report');
  }

  async inventoryReport(start: string, end: string): Promise<InventoryReport> {
    const response = await this.auth.query<InventoryReportQuery>({
      query: InventoryReportDocument,
      variables: { start, end },
    });
    return this.unwrap(response, response.data?.inventoryReport, 'load the inventory report');
  }

  async financialReport(start: string, end: string): Promise<FinancialReport> {
    const response = await this.auth.query<FinancialReportQuery>({
      query: FinancialReportDocument,
      variables: { start, end },
    });
    return this.unwrap(response, response.data?.financialReport, 'load the financial report');
  }

  async exportSalesReport(start: string, end: string): Promise<string> {
    const response = await this.auth.query<ExportSalesReportQuery>({
      query: ExportSalesReportDocument,
      variables: { start, end },
    });
    return this.unwrap(response, response.data?.exportSalesReport, 'export the sales report');
  }

  async exportInventoryReport(start: string, end: string): Promise<string> {
    const response = await this.auth.query<ExportInventoryReportQuery>({
      query: ExportInventoryReportDocument,
      variables: { start, end },
    });
    return this.unwrap(response, response.data?.exportInventoryReport, 'export the inventory report');
  }

  async exportFinancialReport(start: string, end: string): Promise<string> {
    const response = await this.auth.query<ExportFinancialReportQuery>({
      query: ExportFinancialReportDocument,
      variables: { start, end },
    });
    return this.unwrap(response, response.data?.exportFinancialReport, 'export the financial report');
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
