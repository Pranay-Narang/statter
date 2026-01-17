import { useRef } from 'react';
import { Header } from './components/layout/Header';
import { Navigation } from './components/layout/Navigation';
import { TableListView } from './components/tables/TableListView';
import { ERDiagramView } from './components/tables/ERDiagramView';
import { useTableStore } from './stores/tableStore';

function App() {
  const { viewMode } = useTableStore();
  const tableViewRef = useRef<{ refresh: () => void }>(null);
  const erViewRef = useRef<{ refresh: () => void }>(null);

  const handleRefresh = () => {
    if (viewMode === 'list') {
      tableViewRef.current?.refresh();
    } else {
      erViewRef.current?.refresh();
    }
  };

  return (
    <div className="h-screen flex flex-col">
      <Header />
      <Navigation onRefresh={handleRefresh} />
      <main className="flex-1 overflow-hidden">
        {viewMode === 'list' ? <TableListView ref={tableViewRef} /> : <ERDiagramView ref={erViewRef} />}
      </main>
    </div>
  );
}

export default App;
