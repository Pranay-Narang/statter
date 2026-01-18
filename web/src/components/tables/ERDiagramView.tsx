import { useEffect, useState, useCallback, forwardRef, useImperativeHandle } from 'react';
import ReactFlow, {
  type Node,
  type Edge,
  Background,
  Controls,
  MiniMap,
  useNodesState,
  useEdgesState,
  MarkerType,
} from 'reactflow';
import 'reactflow/dist/style.css';
import { useERStore } from '../../stores/erStore';
import { api } from '../../services/api';
import { LoadingSpinner } from '../common/LoadingSpinner';
import { ErrorMessage } from '../common/ErrorMessage';
import { ERTableNode } from './ERTableNode';
import { TableDetailModal } from '../common/TableDetailModal';

const nodeTypes = {
  tableNode: ERTableNode,
};

export const ERDiagramView = forwardRef<{ refresh: () => void }>((_, ref) => {
  const { diagram, loading, error, setDiagram, setLoading, setError } = useERStore();
  const [nodes, setNodes, onNodesChange] = useNodesState([]);
  const [edges, setEdges, onEdgesChange] = useEdgesState([]);
  const [modalTable, setModalTable] = useState<{ schema: string; name: string } | null>(null);
  const [hoveredTable, setHoveredTable] = useState<string | null>(null);

  const handleNodeClick = useCallback((schema: string, name: string) => {
    setModalTable({ schema, name });
  }, []);

  const handleNodeHover = useCallback((tableId: string | null) => {
    setHoveredTable(tableId);
  }, []);

  const handleFKClick = useCallback((schema: string, table: string, column: string) => {
    // Find the target table for this FK
    const relationship = diagram?.relationships.find(
      (rel) => rel.from_schema === schema && rel.from_table === table && rel.from_column === column
    );

    if (relationship) {
      // Navigate/focus on the target table node
      const targetNodeId = `${relationship.to_schema}.${relationship.to_table}`;
      const targetNode = document.getElementById(targetNodeId);
      if (targetNode) {
        targetNode.scrollIntoView({ behavior: 'smooth', block: 'center' });
        // Briefly highlight the target table
        setHoveredTable(targetNodeId);
        setTimeout(() => setHoveredTable(null), 2000);
      }
    }
  }, [diagram]);

  useEffect(() => {
    loadDiagram();
  }, []);

  const loadDiagram = async () => {
    try {
      setLoading(true);
      setError(null);
      const data = await api.getERDiagram();
      setDiagram(data);
    } catch (err) {
      console.error('Error loading ER diagram:', err);
      setError(err instanceof Error ? err.message : 'Failed to load ER diagram');
      // Set empty diagram on error
      setDiagram({ nodes: [], relationships: [], total_tables: 0, limited: false });
    } finally {
      setLoading(false);
    }
  };

  useImperativeHandle(ref, () => ({
    refresh: async () => {
      await api.refreshERDiagram();
      await loadDiagram();
    },
  }));

  useEffect(() => {
    if (!diagram || !diagram.nodes) return;

    // Convert ER nodes to React Flow nodes
    const flowNodes: Node[] = (diagram.nodes || []).map((node, index) => {
      const x = (index % 4) * 400;
      const y = Math.floor(index / 4) * 500;

      return {
        id: `${node.schema}.${node.name}`,
        type: 'tableNode',
        position: { x, y },
        data: {
          table: node,
          onNodeClick: handleNodeClick,
          onFKClick: handleFKClick,
          onNodeHover: handleNodeHover,
          isHovered: hoveredTable === `${node.schema}.${node.name}`,
        },
      };
    });

    // Convert relationships to React Flow edges - only show for hovered tables
    const flowEdges: Edge[] = (diagram.relationships || [])
      .filter((rel) => {
        if (!hoveredTable) return false;
        const fromTableId = `${rel.from_schema}.${rel.from_table}`;
        const toTableId = `${rel.to_schema}.${rel.to_table}`;
        return fromTableId === hoveredTable || toTableId === hoveredTable;
      })
      .map((rel) => {
        return {
          id: rel.constraint_name,
          source: `${rel.from_schema}.${rel.from_table}`,
          target: `${rel.to_schema}.${rel.to_table}`,
          sourceHandle: `${rel.from_schema}.${rel.from_table}.${rel.from_column}`,
          targetHandle: `${rel.to_schema}.${rel.to_table}.${rel.to_column}`,
          type: 'smoothstep',
          animated: true,
          style: {
            stroke: '#3b82f6',
            strokeWidth: 2,
          },
          markerEnd: {
            type: MarkerType.ArrowClosed,
            color: '#3b82f6',
            width: 20,
            height: 20,
          },
          label: `${rel.from_column} → ${rel.to_column}`,
          labelStyle: {
            fill: '#1f2937',
            fontSize: 11,
            fontWeight: 500,
            background: 'white',
            padding: '2px 6px',
            borderRadius: '4px',
          },
          labelBgStyle: {
            fill: 'white',
            fillOpacity: 0.9,
          },
        };
      });

    setNodes(flowNodes);
    setEdges(flowEdges);
  }, [diagram, handleNodeClick, handleFKClick, handleNodeHover, hoveredTable]);

  if (loading) return <LoadingSpinner />;
  if (error) return <ErrorMessage message={error} />;
  if (!diagram) return <div className="p-8 text-center text-gray-500">No diagram data</div>;

  return (
    <div className="h-full flex flex-col">
      <div className="p-4 border-b border-gray-200">
        <h2 className="text-lg font-semibold text-gray-900">ER Diagram</h2>
        <p className="text-sm text-gray-600 mt-1">
          {diagram.nodes.length} tables • {diagram.relationships.length} relationships
          {diagram.limited && <span className="ml-2 text-orange-600">(limited to 300 tables)</span>}
        </p>
      </div>

      <div className="flex-1">
        <ReactFlow
          nodes={nodes}
          edges={edges}
          onNodesChange={onNodesChange}
          onEdgesChange={onEdgesChange}
          nodeTypes={nodeTypes}
          fitView
          minZoom={0.1}
          maxZoom={1.5}
        >
          <Background />
          <Controls />
          <MiniMap nodeStrokeWidth={3} />
        </ReactFlow>
      </div>

      {/* Table Detail Modal */}
      {modalTable && (
        <TableDetailModal
          schema={modalTable.schema}
          table={modalTable.name}
          isOpen={true}
          onClose={() => setModalTable(null)}
        />
      )}
    </div>
  );
});

ERDiagramView.displayName = 'ERDiagramView';
