import { useMonitoringStore } from '../../stores/monitoringStore';

export function TopQueriesTable() {
  const { topQueries, setSelectedQuery } = useMonitoringStore();

  if (topQueries.length === 0) {
    return (
      <div className="flex items-center justify-center h-64 text-gray-500">
        No active queries
      </div>
    );
  }

  return (
    <div className="overflow-auto" style={{ maxHeight: '400px' }}>
      <table className="min-w-full divide-y divide-gray-200">
        <thead className="bg-gray-50 sticky top-0">
          <tr>
            <th className="px-4 py-3 text-left text-xs font-medium text-gray-500 uppercase tracking-wider">
              Query
            </th>
            <th className="px-4 py-3 text-left text-xs font-medium text-gray-500 uppercase tracking-wider">
              AAS
            </th>
            <th className="px-4 py-3 text-left text-xs font-medium text-gray-500 uppercase tracking-wider">
              Calls
            </th>
            <th className="px-4 py-3 text-left text-xs font-medium text-gray-500 uppercase tracking-wider">
              Avg Time (ms)
            </th>
          </tr>
        </thead>
        <tbody className="bg-white divide-y divide-gray-200">
          {topQueries.map((query) => (
            <tr
              key={query.query_hash}
              onClick={() => setSelectedQuery(query.query_hash)}
              className="cursor-pointer hover:bg-gray-50 transition-colors"
            >
              <td className="px-4 py-3">
                <div className="text-sm text-gray-900 font-mono truncate" style={{ maxWidth: '400px' }}>
                  {query.query_truncated}
                </div>
              </td>
              <td className="px-4 py-3 whitespace-nowrap">
                <div className="text-sm font-semibold text-blue-600">
                  {query.aas.toFixed(2)}
                </div>
              </td>
              <td className="px-4 py-3 whitespace-nowrap">
                <div className="text-sm text-gray-900">
                  {query.calls > 0 ? query.calls.toLocaleString() : '-'}
                </div>
              </td>
              <td className="px-4 py-3 whitespace-nowrap">
                <div className="text-sm text-gray-900">
                  {query.avg_time > 0 ? query.avg_time.toFixed(2) : '-'}
                </div>
              </td>
            </tr>
          ))}
        </tbody>
      </table>
    </div>
  );
}
