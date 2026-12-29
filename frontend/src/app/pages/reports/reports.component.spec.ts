import { fireEvent, render, screen, waitFor } from '@testing-library/angular';
import { beforeEach, describe, expect, it, vi } from 'vitest';
import { AuthStateService } from '../../services/auth-state.service';
import { ReportsService } from '../../services/reports.service';
import { ReportsComponent } from './reports.component';

// Chart.js needs a real canvas; the report mapping is what the spec asserts.
vi.mock('chart.js/auto', () => ({
  default: class ChartStub {
    destroy() {}
    update() {}
    resize() {}
  },
}));

const snapshot = {
  netSales: '12.50',
  grossSales: '15.00',
  orderCount: 3,
  averageOrderValue: '4.17',
  refundCount: 0,
  refundTotal: '0.00',
};

const dashboard = {
  role: 'admin',
  today: snapshot,
  orderCounts: [{ status: 'COMPLETED', count: 2 }],
  lowStock: [],
  refundsToday: { count: 0, total: '0.00', recent: [] },
  expensesToday: '0.00',
  recentOrders: [],
  openOrders: 1,
  queueSize: 0,
  oldestWaitingOrder: null,
  split: [],
};

const summary = {
  currency: 'USD',
  timezone: 'Asia/Phnom_Penh',
  today: snapshot,
  yesterday: snapshot,
  trend: [{ day: '2026-12-17', netSales: '12.50', orderCount: 3 }],
  topItems: [],
  hours: [],
  split: [],
  refunds: { count: 0, total: '0.00', recent: [] },
};

const salesReport = {
  currency: 'USD',
  timezone: 'Asia/Phnom_Penh',
  start: '2026-12-18T00:00:00Z',
  end: '2026-12-18T12:00:00Z',
  grossSales: '15.00',
  refunds: '0.00',
  netSales: '12.50',
  discounts: '0.00',
  orderCount: 3,
  averageOrderValue: '4.17',
  topItems: [],
  split: [],
  trend: [],
};

const inventoryReport = {
  lowStock: [],
  stock: [],
  movements: [],
  consumption: [],
};

const financialReport = {
  currency: 'USD',
  start: '',
  end: '',
  revenue: '15.00',
  refunds: '0.00',
  netSales: '12.50',
  expenses: '2.00',
  purchaseCosts: '1.00',
  profit: '9.50',
};

describe('ReportsComponent', () => {
  let reports: Record<string, ReturnType<typeof vi.fn>>;

  beforeEach(() => {
    reports = {
      dashboard: vi.fn().mockResolvedValue(dashboard),
      salesSummary: vi.fn().mockResolvedValue(summary),
      salesReport: vi.fn().mockResolvedValue(salesReport),
      inventoryReport: vi.fn().mockResolvedValue(inventoryReport),
      financialReport: vi.fn().mockResolvedValue(financialReport),
      exportSalesReport: vi.fn().mockResolvedValue('metric,value\n'),
      exportInventoryReport: vi.fn().mockResolvedValue('low_stock,name\n'),
      exportFinancialReport: vi.fn().mockResolvedValue('metric,value\n'),
    };
  });

  async function setup() {
    return render(ReportsComponent, {
      providers: [
        { provide: ReportsService, useValue: reports },
        {
          provide: AuthStateService,
          useValue: {
            hasPermission: (permission: string) =>
              ['report.sales.read', 'report.inventory.read', 'report.financial.read'].includes(permission),
          },
        },
      ],
    });
  }

  it('renders the role-shaped dashboard', async () => {
    await setup();
    expect(await screen.findByText('Today · net sales')).toBeTruthy();
    expect(screen.getAllByText('$12.50').length).toBeGreaterThan(0);
    expect(screen.getByText('1')).toBeTruthy(); // open orders
  });

  it('loads a different report section on demand', async () => {
    const { fixture } = await setup();
    (fixture.componentInstance as unknown as { changeSection: (s: string) => Promise<void> }).changeSection('financial');
    await waitFor(() => expect(reports['financialReport']).toHaveBeenCalled());
  });

  it('computes the period in the shop timezone from the sales summary, not the browser timezone', async () => {
    const { fixture } = await setup();
    const period = (
      fixture.componentInstance as unknown as { period: (now: Date) => [string, string] }
    ).period.bind(fixture.componentInstance);
    // 2026-12-17T18:30Z is already Dec 18 in Asia/Phnom_Penh (UTC+7):
    // the shop's today starts at Dec 18 00:00 +07:00, not at the UTC
    // date's midnight.
    expect(period(new Date('2026-12-17T18:30:00Z'))).toEqual([
      '2026-12-17T17:00:00.000Z',
      '2026-12-18T17:00:00.000Z',
    ]);
  });

  it('bounds a 7-day range at shop-local midnights', async () => {
    const { fixture } = await setup();
    reports['salesReport'].mockClear();
    await (
      fixture.componentInstance as unknown as { changeRange: (range: string) => Promise<void> }
    ).changeRange('7');
    const [start, end] = reports['salesReport'].mock.calls.at(-1) as [string, string];
    expect(start.endsWith('T17:00:00.000Z')).toBe(true); // midnight +07:00
    expect(end.endsWith('T17:00:00.000Z')).toBe(true);
    expect(Date.parse(end) - Date.parse(start)).toBe(7 * 24 * 60 * 60 * 1000);
  });

  it('exports the sales report', async () => {
    const { fixture } = await setup();
    URL.createObjectURL = vi.fn().mockReturnValue('blob:report');
    URL.revokeObjectURL = vi.fn();
    fireEvent.click(screen.getByRole('button', { name: /Export/ }));
    await waitFor(() => expect(reports['exportSalesReport']).toHaveBeenCalled());
  });

  it('exports the inventory report when the inventory section is selected', async () => {
    const { fixture } = await setup();
    URL.createObjectURL = vi.fn().mockReturnValue('blob:report');
    URL.revokeObjectURL = vi.fn();
    await (
      fixture.componentInstance as unknown as { changeSection: (s: string) => Promise<void> }
    ).changeSection('inventory');
    await waitFor(() => expect(reports['inventoryReport']).toHaveBeenCalled());
    reports['exportSalesReport'].mockClear();
    fireEvent.click(screen.getByRole('button', { name: /Export/ }));
    await waitFor(() => expect(reports['exportInventoryReport']).toHaveBeenCalled());
    expect(reports['exportSalesReport']).not.toHaveBeenCalled();
  });

  it('exports the financial report when the financial section is selected', async () => {
    const { fixture } = await setup();
    URL.createObjectURL = vi.fn().mockReturnValue('blob:report');
    URL.revokeObjectURL = vi.fn();
    await (
      fixture.componentInstance as unknown as { changeSection: (s: string) => Promise<void> }
    ).changeSection('financial');
    await waitFor(() => expect(reports['financialReport']).toHaveBeenCalled());
    reports['exportSalesReport'].mockClear();
    fireEvent.click(screen.getByRole('button', { name: /Export/ }));
    await waitFor(() => expect(reports['exportFinancialReport']).toHaveBeenCalled());
    expect(reports['exportSalesReport']).not.toHaveBeenCalled();
  });
});
