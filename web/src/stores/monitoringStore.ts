import { create } from 'zustand';
import type { AASDataPoint, QueryAASData, WaitEventData, MonitoringStatus } from '../types/monitoring';

interface MonitoringState {
  aasDataPoints: AASDataPoint[];
  topQueries: QueryAASData[];
  waitEvents: WaitEventData[];
  status: MonitoringStatus | null;
  autoRefresh: boolean;
  selectedQuery: string | null;
  loading: boolean;
  error: string | null;

  setAASDataPoints: (points: AASDataPoint[]) => void;
  setTopQueries: (queries: QueryAASData[]) => void;
  setWaitEvents: (events: WaitEventData[]) => void;
  setStatus: (status: MonitoringStatus) => void;
  toggleAutoRefresh: () => void;
  setSelectedQuery: (hash: string | null) => void;
  setLoading: (loading: boolean) => void;
  setError: (error: string | null) => void;
}

export const useMonitoringStore = create<MonitoringState>((set) => ({
  aasDataPoints: [],
  topQueries: [],
  waitEvents: [],
  status: null,
  autoRefresh: true,
  selectedQuery: null,
  loading: false,
  error: null,

  setAASDataPoints: (points) => set({ aasDataPoints: points }),
  setTopQueries: (queries) => set({ topQueries: queries }),
  setWaitEvents: (events) => set({ waitEvents: events }),
  setStatus: (status) => set({ status }),
  toggleAutoRefresh: () => set((state) => ({ autoRefresh: !state.autoRefresh })),
  setSelectedQuery: (hash) => set({ selectedQuery: hash }),
  setLoading: (loading) => set({ loading }),
  setError: (error) => set({ error }),
}));
