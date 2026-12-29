import { Component, DestroyRef, OnInit, computed, inject, signal } from '@angular/core';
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
import { createDelayedLoading } from '../../utils/delayed-loading';
import { reportPeriod, type ReportRange } from '../../utils/report-period';

type Section = 'sales' | 'inventory' | 'financial';
type Range = ReportRange;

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
  private readonly skeleton = createDelayedLoading(inject(DestroyRef));

  protected readonly formatMoney = formatMoney;

  protected readonly dashboard = signal<Dashboard | null>(null);
  protected readonly summary = signal<SalesSummary | null>(null);
  protected readonly salesReport = signal<SalesReport | null>(null);
  protected readonly inventoryReport = signal<InventoryReport | null>(null);
  protected readonly financialReport = signal<FinancialReport | null>(null);

  protected readonly loading = this.skeleton.showSkeleton;
  protected readonly error = signal<string | null>(null);

  protected readonly section = signal<Section>('sales');
  protected readonly range = signal<Range>('today');
  // Shop timezone from the sales summary (or a sales report); bounds are
  // computed in it, never in the browser's timezone. UTC only until the
  // first summary arrives.
  protected readonly shopTimezone = signal<string>('UTC');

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
    this.skeleton.start();
    this.error.set(null);
    try {
      this.dashboard.set(await this.reports.dashboard());
      if (this.authState.hasPermission('report.sales.read')) {
        const summary = await this.reports.salesSummary();
        this.shopTimezone.set(summary.timezone);
        this.summary.set(summary);
      }
      await this.loadSection();
    } catch {
      this.error.set('Unable to load the reports.');
    } finally {
      await this.skeleton.finish();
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
        case 'sales': {
          const report = await this.reports.salesReport(start, end);
          if (report.timezone) {
            this.shopTimezone.set(report.timezone);
          }
          this.salesReport.set(report);
          break;
        }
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

  /** The selected range as [start, end) ISO instants at shop-local midnights. */
  protected period(now: Date = new Date()): [string, string] {
    return reportPeriod(this.range(), now, this.shopTimezone());
  }

  /** Exports the currently selected section for the selected period. */
  protected async export(): Promise<void> {
    const [start, end] = this.period();
    try {
      const exports: Record<Section, () => Promise<string>> = {
        sales: () => this.reports.exportSalesReport(start, end),
        inventory: () => this.reports.exportInventoryReport(start, end),
        financial: () => this.reports.exportFinancialReport(start, end),
      };
      const csv = await exports[this.section()]();
      const blob = new Blob([csv], { type: 'text/csv;charset=utf-8' });
      const url = URL.createObjectURL(blob);
      const link = document.createElement('a');
      link.href = url;
      link.download = `${this.section()}-report-${start.slice(0, 10)}.csv`;
      link.click();
      URL.revokeObjectURL(url);
    } catch {
      this.error.set('Unable to export the report.');
    }
  }
}
