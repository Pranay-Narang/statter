import { memo } from 'react';
import { Handle, Position } from 'reactflow';
import type { ERNode } from '../../types/er-diagram';

interface ERTableNodeProps {
  data: {
    table: ERNode;
    onNodeClick: (schema: string, name: string) => void;
    onFKClick?: (schema: string, table: string, column: string) => void;
    onNodeHover?: (tableId: string | null) => void;
    isHovered?: boolean;
  };
}

export const ERTableNode = memo(({ data }: ERTableNodeProps) => {
  const { table, onNodeClick, onFKClick, onNodeHover, isHovered } = data;

  const tableId = `${table.schema}.${table.name}`;

  return (
    <div
      id={tableId}
      className={`bg-white border rounded-lg shadow-md overflow-hidden transition-all ${
        isHovered ? 'border-blue-500 border-2 shadow-xl ring-2 ring-blue-300' : 'border-gray-300'
      }`}
      style={{ minWidth: '250px', width: 'auto' }}
      onMouseEnter={() => onNodeHover?.(tableId)}
      onMouseLeave={() => onNodeHover?.(null)}
    >
      {/* Table Header */}
      <div
        className={`bg-gradient-to-r text-white px-4 py-3 cursor-pointer transition-all ${
          isHovered
            ? 'from-blue-700 to-blue-800'
            : 'from-blue-600 to-blue-700 hover:from-blue-700 hover:to-blue-800'
        }`}
        onClick={() => onNodeClick(table.schema, table.name)}
      >
        <div className="font-semibold text-sm">{table.name}</div>
        <div className="text-xs opacity-90">{table.schema}</div>
      </div>

      {/* Columns Table */}
      <div className="border-b border-gray-200">
        <table className="w-full text-xs">
          <thead className="bg-gray-50">
            <tr>
              <th className="px-3 py-2 text-left font-medium text-gray-600 border-b border-gray-200">Column</th>
              <th className="px-3 py-2 text-left font-medium text-gray-600 border-b border-gray-200">Type</th>
            </tr>
          </thead>
          <tbody className="bg-white divide-y divide-gray-100">
            {table.columns.map((col) => (
              <tr
                key={col.name}
                className={`hover:bg-gray-50 ${col.is_foreign_key ? 'cursor-pointer' : ''}`}
                onClick={(e) => {
                  if (col.is_foreign_key && onFKClick) {
                    e.stopPropagation();
                    onFKClick(table.schema, table.name, col.name);
                  }
                }}
              >
                <td className="px-3 py-2 relative">
                  <div className="flex items-center gap-1">
                    {col.is_primary_key && (
                      <span className="text-yellow-600" title="Primary Key">🔑</span>
                    )}
                    {col.is_foreign_key && (
                      <span className="text-blue-600" title="Foreign Key - Click to highlight">🔗</span>
                    )}
                    {col.is_unique && !col.is_primary_key && (
                      <span className="text-green-600" title="Unique">⚡</span>
                    )}
                    <span className="truncate font-mono text-gray-900">{col.name}</span>
                  </div>
                  {/* Handle for this specific column */}
                  <Handle
                    type="source"
                    position={Position.Right}
                    id={`${table.schema}.${table.name}.${col.name}`}
                    className="!w-2 !h-2 !bg-blue-500 !border-white !border-2 !opacity-0 hover:!opacity-100"
                    style={{ right: '-8px' }}
                  />
                  <Handle
                    type="target"
                    position={Position.Left}
                    id={`${table.schema}.${table.name}.${col.name}`}
                    className="!w-2 !h-2 !bg-blue-500 !border-white !border-2 !opacity-0 hover:!opacity-100"
                    style={{ left: '-8px' }}
                  />
                </td>
                <td className="px-3 py-2 text-gray-600 font-mono whitespace-nowrap">{col.data_type}</td>
              </tr>
            ))}
          </tbody>
        </table>
      </div>

      {/* Footer with stats */}
      <div className="px-4 py-2 bg-gray-50 text-xs text-gray-600 flex items-center justify-between">
        <span>
          {table.columns.length < table.total_columns && (
            <span className="text-blue-600 mr-2">+{table.total_columns - table.columns.length} more</span>
          )}
          {table.row_count.toLocaleString()} rows
        </span>
        <span>{table.size}</span>
      </div>
    </div>
  );
});

ERTableNode.displayName = 'ERTableNode';
