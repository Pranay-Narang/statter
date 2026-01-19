import { useEffect, useState, useCallback, useRef, forwardRef, useImperativeHandle } from 'react';
import ReactFlow, {
  type Node,
  type Edge,
  type ReactFlowInstance,
  Background,
  Controls,
  MiniMap,
  useNodesState,
  useEdgesState,
  MarkerType,
  ReactFlowProvider,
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

const ERDiagramViewInner = forwardRef<{ refresh: () => void }>((_, ref) => {
  const { diagram, loading, error, setDiagram, setLoading, setError } = useERStore();
  const [nodes, setNodes, onNodesChange] = useNodesState([]);
  const [edges, setEdges, onEdgesChange] = useEdgesState([]);
  const [modalTable, setModalTable] = useState<{ schema: string; name: string } | null>(null);
  const [hoveredTable, setHoveredTable] = useState<string | null>(null);
  const [loadingMore, setLoadingMore] = useState(false);
  const [totalTables, setTotalTables] = useState(0);
  const [loadedTables, setLoadedTables] = useState(0);
  const [reactFlowInstance, setReactFlowInstance] = useState<ReactFlowInstance | null>(null);
  const [hasZoomed, setHasZoomed] = useState(false);

  // Use refs for callbacks to avoid triggering node recreation
  const handleNodeClickRef = useRef<((schema: string, name: string) => void) | undefined>(undefined);
  const handleNodeHoverRef = useRef<((tableId: string | null) => void) | undefined>(undefined);
  const handleFKClickRef = useRef<((schema: string, table: string, column: string) => void) | undefined>(undefined);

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

    if (relationship && reactFlowInstance) {
      // Navigate/focus on the target table node using ReactFlow's viewport
      const targetNodeId = `${relationship.to_schema}.${relationship.to_table}`;

      // Get current nodes from ReactFlow to avoid dependency loop
      const currentNodes = reactFlowInstance.getNodes();
      const targetNode = currentNodes.find((n) => n.id === targetNodeId);

      if (targetNode) {
        // Clear hover state so arrows disappear when navigating
        setHoveredTable(null);
        // Use ReactFlow's setCenter to pan to the target node
        reactFlowInstance.setCenter(targetNode.position.x + 125, targetNode.position.y + 150, { duration: 800, zoom: 0.8 });
      }
    }
  }, [diagram, reactFlowInstance]);

  // Update refs whenever callbacks change
  useEffect(() => {
    handleNodeClickRef.current = handleNodeClick;
    handleNodeHoverRef.current = handleNodeHover;
    handleFKClickRef.current = handleFKClick;
  }, [handleNodeClick, handleNodeHover, handleFKClick]);

  useEffect(() => {
    loadDiagram();
  }, []);

  const loadDiagram = async () => {
    try {
      setLoading(true);
      setError(null);
      setLoadedTables(0);
      setTotalTables(0);
      setHasZoomed(false);

      // Load first batch (smaller batch for faster initial render)
      const data = await api.getERDiagramPaginated(0, 30);
      console.log('Loaded first batch:', data.nodes.length, 'of', data.total_tables, 'total. Limited:', data.limited);
      setDiagram(data);
      setTotalTables(data.total_tables);
      setLoadedTables(data.nodes.length);
      setLoading(false);

      // Load remaining batches in the background after first batch is rendered
      if (data.total_tables > data.nodes.length) {
        console.log('Starting to load more batches...');
        // Use setTimeout to ensure this runs after the first render
        setTimeout(() => {
          loadMoreBatches(30, data.total_tables);
        }, 100);
      }
    } catch (err) {
      console.error('Error loading ER diagram:', err);
      setError(err instanceof Error ? err.message : 'Failed to load ER diagram');
      setDiagram({ nodes: [], relationships: [], total_tables: 0, limited: false });
      setLoading(false);
    }
  };

  const loadMoreBatches = async (offset: number, total: number) => {
    setLoadingMore(true);
    try {
      while (offset < total) {
        console.log('Loading batch at offset:', offset);
        const batch = await api.getERDiagramPaginated(offset, 30);
        console.log('Loaded batch with', batch.nodes.length, 'nodes');

        if (batch.nodes.length === 0) {
          console.log('No more nodes to load');
          break;
        }

        // Merge with existing diagram
        setDiagram((prev: any) => ({
          nodes: [...(prev?.nodes || []), ...(batch.nodes || [])],
          relationships: [...(prev?.relationships || []), ...(batch.relationships || [])],
          total_tables: batch.total_tables,
          limited: batch.limited,
        }) as any);

        setLoadedTables((prev) => prev + batch.nodes.length);
        offset += 30;

        // Small delay to prevent overwhelming the server and UI
        await new Promise(resolve => setTimeout(resolve, 200));
      }
      console.log('Finished loading all batches');
    } catch (err) {
      console.error('Error loading more tables:', err);
    } finally {
      setLoadingMore(false);
    }
  };

  useImperativeHandle(ref, () => ({
    refresh: async () => {
      await api.refreshERDiagram();
      await loadDiagram();
    },
  }));

  // Simple hash function to generate consistent "random" offsets based on table name
  const hashString = useCallback((str: string): number => {
    let hash = 0;
    for (let i = 0; i < str.length; i++) {
      hash = ((hash << 5) - hash) + str.charCodeAt(i);
      hash = hash & hash; // Convert to 32-bit integer
    }
    return Math.abs(hash);
  }, []);

  // Create base nodes only when diagram changes, not on every hover
  useEffect(() => {
    if (!diagram || !diagram.nodes) return;

    // Convert ER nodes to React Flow nodes with deterministic layout for zero overlap
    const flowNodes: Node[] = (diagram.nodes || []).map((node, index) => {
      // Grid position based on index
      const gridCols = 10;
      const gridX = (index % gridCols) * 800; // 800px horizontal spacing
      const gridY = Math.floor(index / gridCols) * 600; // 600px vertical spacing

      // Deterministic offset based on table name (always same for same table)
      const tableId = `${node.schema}.${node.name}`;
      const hash = hashString(tableId);
      const randomOffsetX = (hash % 200) - 100; // -100 to +100
      const randomOffsetY = ((hash >> 8) % 200) - 100; // -100 to +100

      const x = gridX + randomOffsetX;
      const y = gridY + randomOffsetY;

      return {
        id: tableId,
        type: 'tableNode',
        position: { x, y },
        data: {
          table: node,
          // Use wrapper functions that call the latest refs
          onNodeClick: (schema: string, name: string) => handleNodeClickRef.current?.(schema, name),
          onFKClick: (schema: string, table: string, column: string) => handleFKClickRef.current?.(schema, table, column),
          onNodeHover: (tableId: string | null) => handleNodeHoverRef.current?.(tableId),
          isHovered: false, // Will be updated separately
        },
      };
    });

    setNodes(flowNodes);
  }, [diagram, hashString]);

  // Update only the isHovered state when hoveredTable changes
  useEffect(() => {
    setNodes((nds) =>
      nds.map((node) => ({
        ...node,
        data: {
          ...node.data,
          isHovered: hoveredTable === node.id,
        },
      }))
    );
  }, [hoveredTable]);

  // Update edges separately
  useEffect(() => {
    if (!diagram || !diagram.nodes) return;

    // Convert relationships to React Flow edges
    // Only show when all tables are loaded AND only show outgoing FKs from hovered table
    const flowEdges: Edge[] = (!loadingMore && diagram.relationships)
      ? (diagram.relationships || [])
        .filter((rel) => {
          if (!hoveredTable) return false;
          // Only show FKs FROM the hovered table (outgoing), not TO it (incoming)
          const fromTableId = `${rel.from_schema}.${rel.from_table}`;
          return fromTableId === hoveredTable;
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
        })
      : [];

    setEdges(flowEdges);
  }, [diagram, hoveredTable, loadingMore]);

  // Store ReactFlow instance when initialized
  const onInit = useCallback((instance: ReactFlowInstance) => {
    console.log('ReactFlow initialized');
    setReactFlowInstance(instance);
  }, []);

  // Zoom to first node when it becomes available (only once)
  useEffect(() => {
    if (reactFlowInstance && nodes.length > 0 && !loading && !hasZoomed) {
      console.log('Zooming to first node with', nodes.length, 'total nodes');
      // Set hasZoomed immediately to prevent re-triggering
      setHasZoomed(true);
      setTimeout(() => {
        reactFlowInstance.fitView({
          nodes: [nodes[0]],
          duration: 800,
          padding: 0.5,
          maxZoom: 0.8,
          minZoom: 0.5,
        });
      }, 500);
    }
  }, [reactFlowInstance, nodes.length, loading, hasZoomed]);

  if (loading) return <LoadingSpinner />;
  if (error) return <ErrorMessage message={error} />;
  if (!diagram) return <div className="p-8 text-center text-gray-500">No diagram data</div>;

  return (
    <div className="h-full flex flex-col">
      <div className="p-4 border-b border-gray-200">
        <div className="flex items-center justify-between">
          <div>
            <h2 className="text-lg font-semibold text-gray-900">ER Diagram</h2>
            <p className="text-sm text-gray-600 mt-1">
              {loadedTables} of {totalTables} tables • {diagram.relationships.length} relationships
            </p>
          </div>
          {loadingMore && (
            <div className="flex items-center space-x-2 text-blue-600">
              <svg className="animate-spin h-5 w-5" xmlns="http://www.w3.org/2000/svg" fill="none" viewBox="0 0 24 24">
                <circle className="opacity-25" cx="12" cy="12" r="10" stroke="currentColor" strokeWidth="4"></circle>
                <path className="opacity-75" fill="currentColor" d="M4 12a8 8 0 018-8V0C5.373 0 0 5.373 0 12h4zm2 5.291A7.962 7.962 0 014 12H0c0 3.042 1.135 5.824 3 7.938l3-2.647z"></path>
              </svg>
              <span className="text-sm font-medium">Loading all tables...</span>
            </div>
          )}
        </div>
      </div>

      <div className="flex-1">
        <ReactFlow
          nodes={nodes}
          edges={edges}
          onNodesChange={onNodesChange}
          onEdgesChange={onEdgesChange}
          nodeTypes={nodeTypes}
          onInit={onInit}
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

ERDiagramViewInner.displayName = 'ERDiagramViewInner';

// Wrapper with ReactFlowProvider
export const ERDiagramView = forwardRef<{ refresh: () => void }>((props, ref) => {
  return (
    <ReactFlowProvider>
      <ERDiagramViewInner ref={ref} {...props} />
    </ReactFlowProvider>
  );
});

ERDiagramView.displayName = 'ERDiagramView';
