import { Component, OnInit, computed, inject, signal } from '@angular/core';
import { FormsModule } from '@angular/forms';
import { ButtonModule } from '@openng/optimus-ui/button';
import { CardModule } from '@openng/optimus-ui/card';
import { ChartModule } from '@openng/optimus-ui/chart';
import { MessageModule } from '@openng/optimus-ui/message';
import { SelectButtonModule } from '@openng/optimus-ui/selectbutton';
import { SkeletonModule } from '@openng/optimus-ui/skeleton';
import { TableModule } from '@openng/optimus-ui/table';
import { TagModule } from '@openng/optimus-ui/tag';
import { AuthStateService } from '../../services/auth-state.service';
import {
  Dashboard,
  FinancialReport,
  InventoryReport,
  ReportsService,
  SalesReport,
  SalesSummary,
} from '../../services/reports.service';
import { formatMoney } from '../../utils/money';

type Section = 'sales' | 'inventory' | 'financial';
type Range = 'today' | '7' | '30';

/**
 * Sales dashboard and period reports. Sections the caller cannot read are not
 * offered; the backend enforces the access matrix regardless.
 */
@Component({
  selector: 'app-reports',
  imports: [
    FormsModule,
    ButtonModule,
    CardModule,
    ChartModule,
    MessageModule,
    SelectButtonModule,
    SkeletonModule,
    TableModule,
    TagModule,
  ],
  templateUrl: './reports.component.html',
})
export class ReportsComponent implements OnInit {
  private readonly reports = inject(ReportsService);
  private readonly authState = inject(AuthStateService);

  protected readonly formatMoney = formatMoney;

  protected readonly dashboard = signal<Dashboard | null>(null);
  protected readonly summary = signal<SalesSummary | null>(null);
  protected readonly salesReport = signal<SalesReport | null>(null);
  protected readonly inventoryReport = signal<InventoryReport | null>(null);
  protected readonly financialReport = signal<FinancialReport | null>(null);

  protected readonly loading = signal(true);
  protected readonly error = signal<string | null>(null);

  protected readonly section = signal<Section>('sales');
  protected readonly range = signal<Range>('today');

  protected readonly rangeOptions = [
    { label: 'Today', value: 'today' },
    { label: '7 days', value: '7' },
    { label: '30 days', value: '30' },
  ];

  protected readonly sectionOptions = computed(() => {
    const options = [{ label: 'Sales', value: 'sales' }];
    if (this.authState.hasPermission('report.inventory.read')) {
      options.push({ label: 'Inventory', value: 'inventory' });
    }
    if (this.authState.hasPermission('report.financial.read')) {
      options.push({ label: 'Financial', value: 'financial' });
    }
    return options;
  });

  protected readonly trendChart = computed(() => {
    const trend = this.summary()?.trend ?? [];
    return {
      labels: trend.map((point) => point.day),
      datasets: [
        {
          label: 'Net sales',
          data: trend.map((point) => Number(point.netSales)),
          borderColor: '#c98a2b',
          backgroundColor: 'rgba(201, 138, 43, 0.18)',
          fill: true,
          tension: 0.35,
        },
      ],
    };
  });

  protected readonly splitChart = computed(() => {
    const split = this.summary()?.split ?? [];
    return {
      labels: split.map((point) => point.method),
      datasets: [
        {
          data: split.map((point) => Number(point.amount)),
          backgroundColor: ['#c98a2b', '#4b3b2a', '#8a6d4b'],
        },
      ],
    };
  });

  protected readonly hoursChart = computed(() => {
    const hours = this.summary()?.hours ?? [];
    return {
      labels: hours.map((point) => `${point.hour}:00`),
      datasets: [
        {
          label: 'Orders',
          data: hours.map((point) => point.orderCount),
          backgroundColor: '#c98a2b',
        },
      ],
    };
  });

  async ngOnInit(): Promise<void> {
    await this.load();
  }

  protected async load(): Promise<void> {
    this.loading.set(true);
    this.error.set(null);
    try {
      this.dashboard.set(await this.reports.dashboard());
      if (this.authState.hasPermission('report.sales.read')) {
        this.summary.set(await this.reports.salesSummary());
      }
      await this.loadSection();
    } catch {
      this.error.set('Unable to load the reports.');
    } finally {
      this.loading.set(false);
    }
  }

  protected async changeSection(section: Section): Promise<void> {
    this.section.set(section);
    await this.loadSection();
  }

  protected async changeRange(range: Range): Promise<void> {
    this.range.set(range);
    await this.loadSection();
  }

  private async loadSection(): Promise<void> {
    const [start, end] = this.period();
    try {
      switch (this.section()) {
        case 'sales':
          this.salesReport.set(await this.reports.salesReport(start, end));
          break;
        case 'inventory':
          this.inventoryReport.set(await this.reports.inventoryReport(start, end));
          break;
        case 'financial':
          this.financialReport.set(await this.reports.financialReport(start, end));
          break;
      }
    } catch {
      this.error.set('Unable to load this report.');
    }
  }

  /** The selected range as [start, end) ISO instants. */
  protected period(): [string, string] {
    const end = new Date();
    const start = new Date(end);
    switch (this.range()) {
      case '7':
        start.setDate(start.getDate() - 6);
        break;
      case '30':
        start.setDate(start.getDate() - 29);
        break;
      default:
        start.setHours(0, 0, 0, 0);
    }
    start.setHours(0, 0, 0, 0);
    return [start.toISOString(), end.toISOString()];
  }

  protected async exportSales(): Promise<void> {
    const [start, end] = this.period();
    try {
      const csv = await this.reports.exportSalesReport(start, end);
      const blob = new Blob([csv], { type: 'text/csv;charset=utf-8' });
      const url = URL.createObjectURL(blob);
      const link = document.createElement('a');
      link.href = url;
      link.download = `sales-report-${start.slice(0, 10)}.csv`;
      link.click();
      URL.revokeObjectURL(url);
    } catch {
      this.error.set('Unable to export the report.');
    }
  }
}
