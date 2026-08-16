import { useTableStore } from '../../stores/tableStore';

interface NavigationProps {
  onRefresh?: () => void;
}

export function Navigation({ onRefresh }: NavigationProps) {
  const { viewMode, setViewMode, tables } = useTableStore();
  const tableCount = tables.length;

  return (
    <nav className="bg-gray-50 border-b border-gray-200 px-6 py-3">
      <div className="flex items-center justify-between">
        <div className="flex space-x-4">
          <button
            onClick={() => setViewMode('list')}
            className={`px-4 py-2 rounded-md font-medium transition-colors ${
              viewMode === 'list'
                ? 'bg-blue-600 text-white'
                : 'text-gray-700 hover:bg-gray-200'
            }`}
          >
            Tables {tableCount > 0 && <span className="ml-1">({tableCount})</span>}
          </button>
          <button
            onClick={() => setViewMode('er-diagram')}
            className={`px-4 py-2 rounded-md font-medium transition-colors ${
              viewMode === 'er-diagram'
                ? 'bg-blue-600 text-white'
                : 'text-gray-700 hover:bg-gray-200'
            }`}
          >
            ER Diagram
          </button>
          <button
            onClick={() => setViewMode('monitoring')}
            className={`px-4 py-2 rounded-md font-medium transition-colors ${
              viewMode === 'monitoring'
                ? 'bg-blue-600 text-white'
                : 'text-gray-700 hover:bg-gray-200'
            }`}
          >
            Monitoring
          </button>
        </div>

        {onRefresh && (
          <button
            onClick={onRefresh}
            className="px-4 py-2 bg-blue-600 text-white rounded-lg hover:bg-blue-700 transition-colors flex items-center gap-2"
            title="Refresh current view"
          >
            <svg className="w-4 h-4" fill="none" stroke="currentColor" viewBox="0 0 24 24">
              <path strokeLinecap="round" strokeLinejoin="round" strokeWidth={2} d="M4 4v5h.582m15.356 2A8.001 8.001 0 004.582 9m0 0H9m11 11v-5h-.581m0 0a8.003 8.003 0 01-15.357-2m15.357 2H15" />
            </svg>
            Refresh
          </button>
        )}
      </div>
    </nav>
  );
}
