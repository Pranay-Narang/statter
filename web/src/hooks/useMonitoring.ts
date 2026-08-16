import { useEffect, useCallback, useRef } from 'react';
import { useMonitoringStore } from '../stores/monitoringStore';
import { api } from '../services/api';

export function useMonitoring() {
  const autoRefresh = useMonitoringStore((state) => state.autoRefresh);
  const setLoading = useMonitoringStore((state) => state.setLoading);
  const setAASDataPoints = useMonitoringStore((state) => state.setAASDataPoints);
  const setTopQueries = useMonitoringStore((state) => state.setTopQueries);
  const setWaitEvents = useMonitoringStore((state) => state.setWaitEvents);
  const setStatus = useMonitoringStore((state) => state.setStatus);
  const setError = useMonitoringStore((state) => state.setError);

  const intervalRef = useRef<number | null>(null);
  const isUnmountedRef = useRef(false);

  const fetchData = useCallback(async () => {
    if (isUnmountedRef.current) return;

    try {
      setLoading(true);

      // Fetch all data in parallel
      const [aasData, queries, waitEvents, status] = await Promise.all([
        api.monitoring.getAAS(),
        api.monitoring.getTopQueries(),
        api.monitoring.getWaitEvents(),
        api.monitoring.getStatus(),
      ]);

      if (isUnmountedRef.current) return;

      setAASDataPoints(aasData.dataPoints);
      setTopQueries(queries.queries);
      setWaitEvents(waitEvents.waitEvents);
      setStatus(status);
      setError(null);
    } catch (error) {
      if (!isUnmountedRef.current) {
        setError(error instanceof Error ? error.message : 'Unknown error');
      }
    } finally {
      if (!isUnmountedRef.current) {
        setLoading(false);
      }
    }
  }, [setLoading, setAASDataPoints, setTopQueries, setWaitEvents, setStatus, setError]);

  useEffect(() => {
    isUnmountedRef.current = false;

    if (autoRefresh) {
      // Fetch immediately on mount
      fetchData();

      // Set up polling interval (10 seconds - data is aggregated in 30s buckets)
      intervalRef.current = setInterval(fetchData, 10000) as unknown as number;
    }

    return () => {
      isUnmountedRef.current = true;
      if (intervalRef.current) {
        clearInterval(intervalRef.current);
        intervalRef.current = null;
      }
    };
  }, [autoRefresh, fetchData]);

  return { fetchData };
}
