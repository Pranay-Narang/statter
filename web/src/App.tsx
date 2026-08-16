import { useRef } from 'react';
import { Header } from './components/layout/Header';
import { Navigation } from './components/layout/Navigation';
import { TableListView } from './components/tables/TableListView';
import { ERDiagramView } from './components/tables/ERDiagramView';
import { MonitoringView } from './components/monitoring/MonitoringView';
import { useTableStore } from './stores/tableStore';

function App() {
  const { viewMode } = useTableStore();
  const tableViewRef = useRef<{ refresh: () => void }>(null);
  const erViewRef = useRef<{ refresh: () => void }>(null);

  const handleRefresh = () => {
    if (viewMode === 'list') {
      tableViewRef.current?.refresh();
    } else if (viewMode === 'er-diagram') {
      erViewRef.current?.refresh();
    }
    // Monitoring view has auto-refresh, no manual refresh needed
  };

  const renderView = () => {
    switch (viewMode) {
      case 'list':
        return <TableListView ref={tableViewRef} />;
      case 'er-diagram':
        return <ERDiagramView ref={erViewRef} />;
      case 'monitoring':
        return <MonitoringView />;
      default:
        return <TableListView ref={tableViewRef} />;
    }
  };

  return (
    <div className="h-screen flex flex-col">
      <Header />
      <Navigation onRefresh={viewMode !== 'monitoring' ? handleRefresh : undefined} />
      <main className="flex-1 overflow-hidden">
        {renderView()}
      </main>
    </div>
  );
}

export default App;
