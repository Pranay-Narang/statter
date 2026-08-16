import { useMonitoringStore } from '../../stores/monitoringStore';
import { useMonitoring } from '../../hooks/useMonitoring';
import { AASChart } from './AASChart';
import { TopQueriesTable } from './TopQueriesTable';
import { WaitEventsChart } from './WaitEventsChart';
import { QueryDetailModal } from './QueryDetailModal';
import { LoadingSpinner } from '../common/LoadingSpinner';
import { ErrorMessage } from '../common/ErrorMessage';

export function MonitoringView() {
  const { autoRefresh, toggleAutoRefresh, loading, error, status, selectedQuery } = useMonitoringStore();

  // Start polling
  useMonitoring();

  if (error) {
    return <ErrorMessage message={error} />;
  }

  return (
    <div className="h-full flex flex-col p-6 bg-gray-50">
      {/* Header */}
      <div className="mb-6 flex items-center justify-between">
        <div>
          <h2 className="text-2xl font-semibold text-gray-900">Performance Monitoring</h2>
          <p className="text-sm text-gray-600 mt-1">
            Database performance metrics aggregated in 30-second intervals
          </p>
        </div>
        <div className="flex items-center space-x-4">
          {/* Status indicators */}
          {status && (
            <div className="flex items-center space-x-2 text-sm">
              <div className={`w-2 h-2 rounded-full ${status.running ? 'bg-green-500' : 'bg-red-500'}`} />
              <span className="text-gray-600">
                {status.running ? 'Active' : 'Inactive'}
              </span>
              {status.bufferSize > 0 && (
                <span className="text-gray-500">
                  • {status.bufferSize} snapshots
                </span>
              )}
            </div>
          )}

          {/* Auto-refresh toggle */}
          <button
            onClick={toggleAutoRefresh}
            className={`flex items-center space-x-2 px-4 py-2 rounded-lg font-medium transition-colors ${
              autoRefresh
                ? 'bg-blue-600 text-white hover:bg-blue-700'
                : 'bg-gray-200 text-gray-700 hover:bg-gray-300'
            }`}
          >
            {autoRefresh ? (
              <>
                <svg className="w-4 h-4" fill="none" stroke="currentColor" viewBox="0 0 24 24">
                  <path strokeLinecap="round" strokeLinejoin="round" strokeWidth={2} d="M10 9v6m4-6v6m7-3a9 9 0 11-18 0 9 9 0 0118 0z" />
                </svg>
                <span>Pause</span>
              </>
            ) : (
              <>
                <svg className="w-4 h-4" fill="none" stroke="currentColor" viewBox="0 0 24 24">
                  <path strokeLinecap="round" strokeLinejoin="round" strokeWidth={2} d="M14.752 11.168l-3.197-2.132A1 1 0 0010 9.87v4.263a1 1 0 001.555.832l3.197-2.132a1 1 0 000-1.664z" />
                  <path strokeLinecap="round" strokeLinejoin="round" strokeWidth={2} d="M21 12a9 9 0 11-18 0 9 9 0 0118 0z" />
                </svg>
                <span>Resume</span>
              </>
            )}
          </button>
        </div>
      </div>

      {/* Loading state */}
      {loading && !status && (
        <LoadingSpinner />
      )}

      {/* Main content */}
      {status && (
        <div className="flex-1 space-y-6 overflow-auto">
          {/* AAS Chart */}
          <div className="bg-white rounded-lg shadow p-6">
            <h3 className="text-lg font-medium text-gray-900 mb-4">Average Active Sessions (30-second buckets)</h3>
            <AASChart />
          </div>

          {/* Bottom Section - Queries and Wait Events */}
          <div className="grid grid-cols-1 lg:grid-cols-2 gap-6">
            {/* Top Queries */}
            <div className="bg-white rounded-lg shadow p-6">
              <h3 className="text-lg font-medium text-gray-900 mb-4">Top Queries by AAS</h3>
              <TopQueriesTable />
            </div>

            {/* Wait Events */}
            <div className="bg-white rounded-lg shadow p-6">
              <h3 className="text-lg font-medium text-gray-900 mb-4">Wait Events</h3>
              <WaitEventsChart />
            </div>
          </div>
        </div>
      )}

      {/* Query Detail Modal */}
      {selectedQuery && <QueryDetailModal />}
    </div>
  );
}
