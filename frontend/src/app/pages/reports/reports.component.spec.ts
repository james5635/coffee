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
  timezone: 'UTC',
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
  timezone: 'UTC',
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

  it('exports the sales report', async () => {
    const { fixture } = await setup();
    URL.createObjectURL = vi.fn().mockReturnValue('blob:report');
    URL.revokeObjectURL = vi.fn();
    fireEvent.click(screen.getByRole('button', { name: /Export/ }));
    await waitFor(() => expect(reports['exportSalesReport']).toHaveBeenCalled());
  });
});
