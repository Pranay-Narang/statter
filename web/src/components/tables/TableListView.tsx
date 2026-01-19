import React, { useEffect, forwardRef, useImperativeHandle } from 'react';
import { useTableStore } from '../../stores/tableStore';
import { api } from '../../services/api';
import { LoadingSpinner } from '../common/LoadingSpinner';
import { ErrorMessage } from '../common/ErrorMessage';
import { CustomSelect } from '../common/CustomSelect';
import type { Table } from '../../types/table';

export const TableListView = forwardRef<{ refresh: () => void }>((_, ref) => {
  const {
    tables,
    selectedTable,
    searchQuery,
    sortBy,
    sortOrder,
    loading,
    error,
    setTables,
    setSelectedTable,
    setSearchQuery,
    setSortBy,
    setSortOrder,
    setLoading,
    setError,
  } = useTableStore();

  useEffect(() => {
    loadTables();
  }, []);

  const loadTables = async () => {
    try {
      setLoading(true);
      setError(null);
      const response = await api.getTables();
      setTables(response.tables || []);

      // Select first table by default if none selected and tables exist
      if (response.tables && response.tables.length > 0 && !selectedTable) {
        const firstTable = response.tables[0];
        setSelectedTable({ schema: firstTable.schema, name: firstTable.name });
      } else if (!response.tables || response.tables.length === 0) {
        // Clear selection if no tables
        setSelectedTable(null);
      }
    } catch (err) {
      console.error('Error loading tables:', err);
      setError(err instanceof Error ? err.message : 'Failed to load tables');
      setTables([]);
      setSelectedTable(null);
    } finally {
      setLoading(false);
    }
  };

  useImperativeHandle(ref, () => ({
    refresh: loadTables,
  }));

  const filteredAndSortedTables = tables
    .filter(table =>
      `${table.schema}.${table.name}`.toLowerCase().includes(searchQuery.toLowerCase())
    )
    .sort((a, b) => {
      let aVal, bVal;
      switch (sortBy) {
        case 'name':
          aVal = `${a.schema}.${a.name}`;
          bVal = `${b.schema}.${b.name}`;
          break;
        case 'size':
          aVal = a.total_size_bytes;
          bVal = b.total_size_bytes;
          break;
        case 'rows':
          aVal = a.estimated_rows;
          bVal = b.estimated_rows;
          break;
      }
      const comparison = aVal < bVal ? -1 : aVal > bVal ? 1 : 0;
      return sortOrder === 'asc' ? comparison : -comparison;
    });

  const handleTableClick = (table: Table) => {
    setSelectedTable({ schema: table.schema, name: table.name });
  };

  if (loading) return <LoadingSpinner />;
  if (error) return <ErrorMessage message={error} />;

  return (
    <div className="flex h-full">
      {/* Table List */}
      <div className={`${selectedTable ? 'w-1/2' : 'w-full'} border-r border-gray-200 overflow-hidden flex flex-col`}>
        {/* Search and controls */}
        <div className="p-4 border-b border-gray-200 space-y-3">
          <input
            type="text"
            placeholder="Search tables..."
            value={searchQuery}
            onChange={(e) => setSearchQuery(e.target.value)}
            className="w-full px-4 py-2 border border-gray-300 rounded-lg focus:outline-none focus:ring-2 focus:ring-blue-500 focus:border-transparent"
          />

          <div className="flex items-center gap-3">
            <div className="flex-1">
              <label className="block text-xs font-medium text-gray-600 mb-1">Sort By</label>
              <CustomSelect
                value={sortBy}
                options={[
                  { value: 'name', label: 'Name' },
                  { value: 'size', label: 'Size' },
                  { value: 'rows', label: 'Rows' },
                ]}
                onChange={(value) => setSortBy(value as any)}
              />
            </div>
            <div>
              <label className="block text-xs font-medium text-gray-600 mb-1">Order</label>
              <button
                onClick={() => setSortOrder(sortOrder === 'asc' ? 'desc' : 'asc')}
                className="w-full px-4 py-2 bg-gray-100 text-gray-700 rounded-lg hover:bg-gray-200 transition-colors flex items-center gap-2 font-medium whitespace-nowrap"
              >
                {sortOrder === 'asc' ? (
                  <>
                    <svg className="w-4 h-4" fill="none" stroke="currentColor" viewBox="0 0 24 24">
                      <path strokeLinecap="round" strokeLinejoin="round" strokeWidth={2} d="M5 15l7-7 7 7" />
                    </svg>
                    Ascending
                  </>
                ) : (
                  <>
                    <svg className="w-4 h-4" fill="none" stroke="currentColor" viewBox="0 0 24 24">
                      <path strokeLinecap="round" strokeLinejoin="round" strokeWidth={2} d="M19 9l-7 7-7-7" />
                    </svg>
                    Descending
                  </>
                )}
              </button>
            </div>
          </div>
        </div>

        {/* Table list */}
        <div className="flex-1 overflow-y-auto">
          {filteredAndSortedTables.length === 0 ? (
            <div className="p-8 text-center text-gray-500">
              {searchQuery ? 'No tables match your search' : 'No tables found'}
            </div>
          ) : (
            filteredAndSortedTables.map((table) => (
              <div
                key={`${table.schema}.${table.name}`}
                onClick={() => handleTableClick(table)}
                className={`p-4 border-b border-gray-100 cursor-pointer hover:bg-gray-50 ${
                  selectedTable?.schema === table.schema && selectedTable?.name === table.name
                    ? 'bg-blue-50'
                    : ''
                }`}
              >
                <div className="flex items-center justify-between">
                  <div className="flex-1 min-w-0">
                    <h3 className="text-sm font-medium text-gray-900 truncate">
                      {table.schema}.{table.name}
                    </h3>
                    <p className="text-xs text-gray-500 mt-1">
                      {table.type} • {table.total_size} • {table.estimated_rows.toLocaleString()} rows
                    </p>
                  </div>
                </div>
              </div>
            ))
          )}
        </div>
      </div>

      {/* Table Detail Panel */}
      {selectedTable && (
        <div className="w-1/2 overflow-y-auto">
          <TableDetailPanel schema={selectedTable.schema} table={selectedTable.name} />
        </div>
      )}
    </div>
  );
});

TableListView.displayName = 'TableListView';

function TableDetailPanel({ schema, table }: { schema: string; table: string }) {
  const [activeTab, setActiveTab] = React.useState<'columns' | 'indexes' | 'constraints' | 'stats'>('columns');
  const [columns, setColumns] = React.useState<any[]>([]);
  const [indexes, setIndexes] = React.useState<any[]>([]);
  const [constraints, setConstraints] = React.useState<any[]>([]);
  const [stats, setStats] = React.useState<any>(null);
  const [tableDetails, setTableDetails] = React.useState<any>(null);
  const [loading, setLoading] = React.useState(false);

  useEffect(() => {
    loadTabData();
  }, [schema, table, activeTab]);

  const loadTabData = async () => {
    try {
      setLoading(true);
      switch (activeTab) {
        case 'columns':
          const colsRes = await api.getTableColumns(schema, table);
          setColumns(colsRes.columns);
          break;
        case 'indexes':
          const idxRes = await api.getTableIndexes(schema, table);
          setIndexes(idxRes.indexes);
          break;
        case 'constraints':
          const consRes = await api.getTableConstraints(schema, table);
          setConstraints(consRes.constraints);
          break;
        case 'stats':
          const [statsRes, detailsRes] = await Promise.all([
            api.getTableStats(schema, table),
            api.getTableDetails(schema, table),
          ]);
          setStats(statsRes);
          setTableDetails(detailsRes);
          break;
      }
    } catch (err) {
      console.error('Failed to load tab data:', err);
    } finally {
      setLoading(false);
    }
  };

  return (
    <div className="h-full flex flex-col">
      <div className="p-4 border-b border-gray-200">
        <h2 className="text-lg font-semibold text-gray-900">
          {schema}.{table}
        </h2>
      </div>

      {/* Tabs */}
      <div className="flex border-b border-gray-200">
        {(['columns', 'indexes', 'constraints', 'stats'] as const).map((tab) => (
          <button
            key={tab}
            onClick={() => setActiveTab(tab)}
            className={`px-4 py-2 text-sm font-medium ${
              activeTab === tab
                ? 'border-b-2 border-blue-600 text-blue-600'
                : 'text-gray-600 hover:text-gray-900'
            }`}
          >
            {tab.charAt(0).toUpperCase() + tab.slice(1)}
          </button>
        ))}
      </div>

      {/* Tab content */}
      <div className="flex-1 overflow-y-auto p-4">
        {loading ? (
          <LoadingSpinner />
        ) : activeTab === 'columns' ? (
          <div className="space-y-2">
            {columns.map((col) => (
              <div key={col.name} className="p-3 bg-gray-50 rounded border border-gray-200">
                <div className="flex items-center justify-between">
                  <span className="font-medium text-gray-900">{col.name}</span>
                  <span className="text-sm text-gray-600">{col.data_type}</span>
                </div>
                <div className="mt-1 flex gap-2">
                  {col.is_primary_key && <span className="text-xs bg-blue-100 text-blue-800 px-2 py-1 rounded">PK</span>}
                  {col.is_foreign_key && <span className="text-xs bg-purple-100 text-purple-800 px-2 py-1 rounded">FK</span>}
                  {col.is_unique && <span className="text-xs bg-green-100 text-green-800 px-2 py-1 rounded">UNIQUE</span>}
                  {!col.is_nullable && <span className="text-xs bg-gray-100 text-gray-800 px-2 py-1 rounded">NOT NULL</span>}
                </div>
              </div>
            ))}
          </div>
        ) : activeTab === 'indexes' ? (
          <div className="space-y-2">
            {indexes.map((idx) => (
              <div key={idx.name} className="p-3 bg-gray-50 rounded border border-gray-200">
                <div className="font-medium text-gray-900">{idx.name}</div>
                <div className="text-sm text-gray-600 mt-1">{idx.type} • {idx.size}</div>
                <div className="text-xs text-gray-500 mt-1">Columns: {idx.columns.join(', ')}</div>
              </div>
            ))}
          </div>
        ) : activeTab === 'constraints' ? (
          <div className="space-y-2">
            {constraints.map((cons) => (
              <div key={cons.name} className="p-3 bg-gray-50 rounded border border-gray-200">
                <div className="font-medium text-gray-900">{cons.name}</div>
                <div className="text-sm text-gray-600 mt-1">{cons.type}</div>
                <div className="text-xs text-gray-500 mt-1">{cons.definition}</div>
              </div>
            ))}
          </div>
        ) : (
          stats && tableDetails && (
            <div className="space-y-4">
              {/* Size Information */}
              <div>
                <h3 className="text-sm font-semibold text-gray-700 mb-3">Size Information</h3>
                <div className="grid grid-cols-2 gap-4">
                  <div className="p-3 bg-blue-50 rounded border border-blue-200">
                    <div className="text-sm text-blue-700">Total Size</div>
                    <div className="text-2xl font-semibold text-blue-900">{tableDetails.total_size}</div>
                  </div>
                  <div className="p-3 bg-gray-50 rounded border border-gray-200">
                    <div className="text-sm text-gray-600">Table Size</div>
                    <div className="text-xl font-semibold">{tableDetails.table_size}</div>
                  </div>
                  <div className="p-3 bg-gray-50 rounded border border-gray-200">
                    <div className="text-sm text-gray-600">Indexes Size</div>
                    <div className="text-xl font-semibold">{tableDetails.indexes_size}</div>
                  </div>
                  <div className="p-3 bg-gray-50 rounded border border-gray-200">
                    <div className="text-sm text-gray-600">TOAST Size</div>
                    <div className="text-xl font-semibold">{tableDetails.toast_size}</div>
                  </div>
                </div>
              </div>

              {/* Table Statistics */}
              <div>
                <h3 className="text-sm font-semibold text-gray-700 mb-3">Table Statistics</h3>
                <div className="grid grid-cols-2 gap-4">
                  <div className="p-3 bg-gray-50 rounded border border-gray-200">
                    <div className="text-sm text-gray-600">Live Tuples</div>
                    <div className="text-2xl font-semibold">{stats.live_tuples.toLocaleString()}</div>
                  </div>
                  <div className="p-3 bg-gray-50 rounded border border-gray-200">
                    <div className="text-sm text-gray-600">Dead Tuples</div>
                    <div className="text-2xl font-semibold">{stats.dead_tuples.toLocaleString()}</div>
                  </div>
                  <div className="p-3 bg-gray-50 rounded border border-gray-200">
                    <div className="text-sm text-gray-600">Average Row Size</div>
                    <div className="text-2xl font-semibold">{stats.avg_row_size.toLocaleString()} bytes</div>
                  </div>
                  <div className="p-3 bg-gray-50 rounded border border-gray-200">
                    <div className="text-sm text-gray-600">Dead Tuple %</div>
                    <div className="text-2xl font-semibold">{stats.dead_tuple_percent}%</div>
                  </div>
                  <div className="p-3 bg-gray-50 rounded border border-gray-200">
                    <div className="text-sm text-gray-600">Sequential Scans</div>
                    <div className="text-2xl font-semibold">{stats.seq_scans.toLocaleString()}</div>
                  </div>
                  <div className="p-3 bg-gray-50 rounded border border-gray-200">
                    <div className="text-sm text-gray-600">Index Scans</div>
                    <div className="text-2xl font-semibold">{stats.idx_scans.toLocaleString()}</div>
                  </div>
                </div>
              </div>
            </div>
          )
        )}
      </div>
    </div>
  );
}
