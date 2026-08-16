import type { DatabasesResponse } from '../types/database';
import type {
  Table,
  Column,
  Index,
  Constraint,
  TableStats,
  Dependency,
  PartitionInfo,
} from '../types/table';
import type { ERDiagram } from '../types/er-diagram';
import type {
  AASDataPoint,
  QueryAASData,
  WaitEventData,
  ActivitySnapshot,
  MonitoringStatus,
} from '../types/monitoring';

const API_BASE = '/api';

async function fetchAPI<T>(endpoint: string, options?: RequestInit): Promise<T> {
  const response = await fetch(`${API_BASE}${endpoint}`, {
    ...options,
    headers: {
      'Content-Type': 'application/json',
      ...options?.headers,
    },
  });

  if (!response.ok) {
    const error = await response.json().catch(() => ({ error: 'Unknown error' }));
    throw new Error(error.error || `HTTP ${response.status}`);
  }

  return response.json();
}

export const api = {
  // Health
  async health() {
    return fetchAPI<{ status: string; database: string; version: string }>('/health');
  },

  // Databases
  async getDatabases() {
    return fetchAPI<DatabasesResponse>('/databases');
  },

  async switchDatabase(database: string) {
    return fetchAPI<{ success: boolean; database: string; message: string }>(
      '/databases/switch',
      {
        method: 'POST',
        body: JSON.stringify({ database }),
      }
    );
  },

  // Tables
  async getTables(includeViews = true) {
    return fetchAPI<{ tables: Table[]; total: number }>(
      `/tables?include_views=${includeViews}`
    );
  },

  async getTableDetails(schema: string, table: string) {
    return fetchAPI<Table>(`/tables/${schema}/${table}`);
  },

  async getTableColumns(schema: string, table: string) {
    return fetchAPI<{ columns: Column[] }>(`/tables/${schema}/${table}/columns`);
  },

  async getTableIndexes(schema: string, table: string) {
    return fetchAPI<{ indexes: Index[] }>(`/tables/${schema}/${table}/indexes`);
  },

  async getTableConstraints(schema: string, table: string) {
    return fetchAPI<{ constraints: Constraint[] }>(`/tables/${schema}/${table}/constraints`);
  },

  async getTableStats(schema: string, table: string) {
    return fetchAPI<TableStats>(`/tables/${schema}/${table}/stats`);
  },

  async getTableDependencies(schema: string, table: string) {
    return fetchAPI<{ dependencies: Dependency[] }>(
      `/tables/${schema}/${table}/dependencies`
    );
  },

  async getTablePartitions(schema: string, table: string) {
    return fetchAPI<PartitionInfo>(`/tables/${schema}/${table}/partitions`);
  },

  // ER Diagram
  async getERDiagram() {
    return fetchAPI<ERDiagram>('/er-diagram');
  },

  async getERDiagramPaginated(offset: number, limit: number) {
    return fetchAPI<ERDiagram>(`/er-diagram?offset=${offset}&limit=${limit}`);
  },

  async refreshERDiagram() {
    return fetchAPI<{ success: boolean; message: string }>('/er-diagram/refresh', {
      method: 'POST',
    });
  },

  // Monitoring
  monitoring: {
    async getAAS() {
      return fetchAPI<{ dataPoints: AASDataPoint[]; total: number }>('/monitoring/aas');
    },

    async getTopQueries(limit = 20) {
      return fetchAPI<{ queries: QueryAASData[]; total: number; limited: boolean }>(
        `/monitoring/queries?limit=${limit}`
      );
    },

    async getWaitEvents() {
      return fetchAPI<{ waitEvents: WaitEventData[]; total: number }>('/monitoring/wait-events');
    },

    async getCurrent() {
      return fetchAPI<{ snapshot: ActivitySnapshot | null; activeSessions: number; timestamp?: string }>(
        '/monitoring/current'
      );
    },

    async getStatus() {
      return fetchAPI<MonitoringStatus>('/monitoring/status');
    },
  },
};
