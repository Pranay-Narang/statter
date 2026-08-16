import { useMonitoringStore } from '../../stores/monitoringStore';

export function QueryDetailModal() {
  const { selectedQuery, setSelectedQuery, topQueries } = useMonitoringStore();

  const query = topQueries.find((q) => q.query_hash === selectedQuery);

  if (!query) return null;

  return (
    <div className="fixed inset-0 bg-black bg-opacity-50 flex items-center justify-center z-50 p-4">
      <div className="bg-white rounded-lg shadow-xl max-w-4xl w-full max-h-[90vh] overflow-auto">
        {/* Header */}
        <div className="flex items-center justify-between p-6 border-b border-gray-200">
          <h2 className="text-xl font-semibold text-gray-900">Query Details</h2>
          <button
            onClick={() => setSelectedQuery(null)}
            className="text-gray-400 hover:text-gray-600 transition-colors"
          >
            <svg className="w-6 h-6" fill="none" stroke="currentColor" viewBox="0 0 24 24">
              <path strokeLinecap="round" strokeLinejoin="round" strokeWidth={2} d="M6 18L18 6M6 6l12 12" />
            </svg>
          </button>
        </div>

        {/* Content */}
        <div className="p-6 space-y-6">
          {/* Query Text */}
          <div>
            <h3 className="text-sm font-medium text-gray-700 mb-2">Query</h3>
            <pre className="bg-gray-100 p-4 rounded-lg text-sm font-mono text-gray-900 overflow-x-auto whitespace-pre-wrap break-words">
              {query.query_text}
            </pre>
          </div>

          {/* Stats Grid */}
          <div className="grid grid-cols-2 md:grid-cols-4 gap-4">
            <div className="border border-gray-200 rounded-lg p-4">
              <div className="text-sm text-gray-600 mb-1">AAS</div>
              <div className="text-2xl font-semibold text-blue-600">{query.aas.toFixed(2)}</div>
            </div>
            <div className="border border-gray-200 rounded-lg p-4">
              <div className="text-sm text-gray-600 mb-1">Calls</div>
              <div className="text-2xl font-semibold text-gray-900">
                {query.calls > 0 ? query.calls.toLocaleString() : '-'}
              </div>
            </div>
            <div className="border border-gray-200 rounded-lg p-4">
              <div className="text-sm text-gray-600 mb-1">Avg Time</div>
              <div className="text-2xl font-semibold text-gray-900">
                {query.avg_time > 0 ? `${query.avg_time.toFixed(2)} ms` : '-'}
              </div>
            </div>
            <div className="border border-gray-200 rounded-lg p-4">
              <div className="text-sm text-gray-600 mb-1">Total Time</div>
              <div className="text-2xl font-semibold text-gray-900">
                {query.total_time > 0 ? `${query.total_time.toFixed(2)} ms` : '-'}
              </div>
            </div>
          </div>

          {/* Wait Events */}
          {Object.keys(query.wait_events).length > 0 && (
            <div>
              <h3 className="text-sm font-medium text-gray-700 mb-2">Wait Events</h3>
              <div className="bg-gray-50 rounded-lg p-4 space-y-2">
                {Object.entries(query.wait_events)
                  .sort(([, a], [, b]) => b - a)
                  .map(([event, aas]) => (
                    <div key={event} className="flex items-center justify-between">
                      <span className="text-sm text-gray-700">{event}</span>
                      <span className="text-sm font-medium text-blue-600">{aas.toFixed(2)} AAS</span>
                    </div>
                  ))}
              </div>
            </div>
          )}
        </div>

        {/* Footer */}
        <div className="flex items-center justify-end p-6 border-t border-gray-200 bg-gray-50">
          <button
            onClick={() => setSelectedQuery(null)}
            className="bg-blue-600 text-white px-6 py-2 rounded-lg hover:bg-blue-700 transition-colors font-medium"
          >
            Close
          </button>
        </div>
      </div>
    </div>
  );
}
