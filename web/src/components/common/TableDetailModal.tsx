import { useEffect, useState } from 'react';
import { api } from '../../services/api';
import { LoadingSpinner } from './LoadingSpinner';

interface TableDetailModalProps {
  schema: string;
  table: string;
  isOpen: boolean;
  onClose: () => void;
}

export function TableDetailModal({ schema, table, isOpen, onClose }: TableDetailModalProps) {
  const [activeTab, setActiveTab] = useState<'columns' | 'indexes' | 'constraints' | 'stats'>('columns');
  const [columns, setColumns] = useState<any[]>([]);
  const [indexes, setIndexes] = useState<any[]>([]);
  const [constraints, setConstraints] = useState<any[]>([]);
  const [stats, setStats] = useState<any>(null);
  const [tableDetails, setTableDetails] = useState<any>(null);
  const [loading, setLoading] = useState(false);

  useEffect(() => {
    if (isOpen) {
      loadTabData();
    }
  }, [schema, table, activeTab, isOpen]);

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

  if (!isOpen) return null;

  return (
    <div className="fixed inset-0 z-50 flex items-center justify-center backdrop-blur-sm bg-black bg-opacity-30" onClick={onClose}>
      <div
        className="bg-white rounded-lg shadow-xl w-full max-w-4xl max-h-[80vh] flex flex-col"
        onClick={(e) => e.stopPropagation()}
      >
        {/* Header */}
        <div className="px-6 py-4 border-b border-gray-200 flex items-center justify-between">
          <h2 className="text-xl font-semibold text-gray-900">
            {schema}.{table}
          </h2>
          <button
            onClick={onClose}
            className="text-gray-400 hover:text-gray-600 transition-colors"
          >
            <svg className="w-6 h-6" fill="none" stroke="currentColor" viewBox="0 0 24 24">
              <path strokeLinecap="round" strokeLinejoin="round" strokeWidth={2} d="M6 18L18 6M6 6l12 12" />
            </svg>
          </button>
        </div>

        {/* Tabs */}
        <div className="flex border-b border-gray-200 px-6">
          {(['columns', 'indexes', 'constraints', 'stats'] as const).map((tab) => (
            <button
              key={tab}
              onClick={() => setActiveTab(tab)}
              className={`px-4 py-3 text-sm font-medium border-b-2 transition-colors ${
                activeTab === tab
                  ? 'border-blue-600 text-blue-600'
                  : 'border-transparent text-gray-600 hover:text-gray-900 hover:border-gray-300'
              }`}
            >
              {tab.charAt(0).toUpperCase() + tab.slice(1)}
            </button>
          ))}
        </div>

        {/* Tab content */}
        <div className="flex-1 overflow-y-auto p-6">
          {loading ? (
            <LoadingSpinner />
          ) : activeTab === 'columns' ? (
            <div className="space-y-2">
              {columns.map((col) => (
                <div key={col.name} className="p-4 bg-gray-50 rounded-lg border border-gray-200">
                  <div className="flex items-center justify-between">
                    <span className="font-medium text-gray-900">{col.name}</span>
                    <span className="text-sm text-gray-600">{col.data_type}</span>
                  </div>
                  <div className="mt-2 flex gap-2 flex-wrap">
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
                <div key={idx.name} className="p-4 bg-gray-50 rounded-lg border border-gray-200">
                  <div className="font-medium text-gray-900">{idx.name}</div>
                  <div className="text-sm text-gray-600 mt-1">{idx.type} • {idx.size}</div>
                  <div className="text-xs text-gray-500 mt-1">Columns: {idx.columns.join(', ')}</div>
                </div>
              ))}
            </div>
          ) : activeTab === 'constraints' ? (
            <div className="space-y-2">
              {constraints.map((cons) => (
                <div key={cons.name} className="p-4 bg-gray-50 rounded-lg border border-gray-200">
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
                      <div className="text-2xl font-semibold">{stats.live_tuples?.toLocaleString()}</div>
                    </div>
                    <div className="p-3 bg-gray-50 rounded border border-gray-200">
                      <div className="text-sm text-gray-600">Dead Tuples</div>
                      <div className="text-2xl font-semibold">{stats.dead_tuples?.toLocaleString()}</div>
                    </div>
                    <div className="p-3 bg-gray-50 rounded border border-gray-200">
                      <div className="text-sm text-gray-600">Sequential Scans</div>
                      <div className="text-2xl font-semibold">{stats.seq_scans?.toLocaleString()}</div>
                    </div>
                    <div className="p-3 bg-gray-50 rounded border border-gray-200">
                      <div className="text-sm text-gray-600">Index Scans</div>
                      <div className="text-2xl font-semibold">{stats.idx_scans?.toLocaleString()}</div>
                    </div>
                  </div>
                </div>
              </div>
            )
          )}
        </div>
      </div>
    </div>
  );
}
