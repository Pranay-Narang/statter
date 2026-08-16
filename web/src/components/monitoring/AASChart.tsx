import { BarChart, Bar, XAxis, YAxis, CartesianGrid, Tooltip, Legend, ResponsiveContainer, ReferenceLine } from 'recharts';
import { useMonitoringStore } from '../../stores/monitoringStore';
import { useMemo } from 'react';

// Color palette for different wait event types
const WAIT_EVENT_COLORS: Record<string, string> = {
  // Client events
  'Client:ClientRead': '#3b82f6',
  'Client:ClientWrite': '#60a5fa',

  // IO events
  'IO:DataFileRead': '#10b981',
  'IO:DataFileWrite': '#34d399',
  'IO:DataFileExtend': '#6ee7b7',
  'IO:WALWrite': '#059669',
  'IO:WALSync': '#047857',

  // Lock events
  'Lock:relation': '#ef4444',
  'Lock:tuple': '#f87171',
  'Lock:transactionid': '#dc2626',

  // LWLock events
  'LWLock:buffer_content': '#f59e0b',
  'LWLock:WALInsert': '#fbbf24',
  'LWLock:lock_manager': '#fb923c',

  // Timeout events
  'Timeout:PgSleep': '#8b5cf6',
  'Timeout:VacuumDelay': '#a78bfa',

  // CPU
  'CPU:CPU': '#eab308',

  // IPC
  'IPC:MessageQueueReceive': '#06b6d4',
  'IPC:MessageQueueSend': '#22d3ee',

  // Activity
  'Activity:LogicalLauncherMain': '#ec4899',
  'Activity:AutoVacuumMain': '#f472b6',

  // Default fallback colors
  'default': '#6b7280',
};

function getWaitEventColor(waitEvent: string, index: number): string {
  if (WAIT_EVENT_COLORS[waitEvent]) {
    return WAIT_EVENT_COLORS[waitEvent];
  }

  // Generate a color based on index for unknown events
  const colors = ['#3b82f6', '#10b981', '#f59e0b', '#ef4444', '#8b5cf6', '#06b6d4', '#ec4899'];
  return colors[index % colors.length];
}

export function AASChart() {
  const { aasDataPoints, status } = useMonitoringStore();

  // Transform data for stacked bar chart
  const { chartData, waitEvents } = useMemo(() => {
    const waitEventSet = new Set<string>();

    // Collect all unique wait events across all data points
    aasDataPoints.forEach((point) => {
      Object.keys(point.by_wait_event).forEach((event) => {
        waitEventSet.add(event);
      });
    });

    const waitEvents = Array.from(waitEventSet).sort();

    // Transform data points to include all wait events
    const chartData = aasDataPoints.map((point) => {
      const dataPoint: Record<string, any> = {
        time: new Date(point.timestamp).toLocaleTimeString(),
        timestamp: point.timestamp,
      };

      // Add each wait event as a separate key
      waitEvents.forEach((event) => {
        dataPoint[event] = point.by_wait_event[event] || 0;
      });

      return dataPoint;
    });

    return { chartData, waitEvents };
  }, [aasDataPoints]);

  if (chartData.length === 0) {
    return (
      <div className="flex items-center justify-center h-64 text-gray-500">
        No data available
      </div>
    );
  }

  // Custom tooltip to show wait event breakdown
  const CustomTooltip = ({ active, payload, label }: any) => {
    if (!active || !payload || payload.length === 0) return null;

    const total = payload.reduce((sum: number, entry: any) => sum + (entry.value || 0), 0);

    return (
      <div className="bg-white border border-gray-200 rounded-lg shadow-lg p-3">
        <p className="font-semibold text-gray-900 mb-2">{label}</p>
        <div className="space-y-1">
          {payload
            .filter((entry: any) => entry.value > 0)
            .sort((a: any, b: any) => b.value - a.value)
            .map((entry: any, index: number) => (
              <div key={index} className="flex items-center justify-between gap-4 text-sm">
                <div className="flex items-center gap-2">
                  <div
                    className="w-3 h-3 rounded-sm"
                    style={{ backgroundColor: entry.color }}
                  />
                  <span className="text-gray-700">{entry.name}</span>
                </div>
                <span className="font-medium text-gray-900">{entry.value.toFixed(3)}</span>
              </div>
            ))}
          <div className="border-t border-gray-200 mt-2 pt-2 flex justify-between font-semibold">
            <span>Total AAS</span>
            <span>{total.toFixed(3)}</span>
          </div>
        </div>
      </div>
    );
  };

  // Calculate Y-axis domain to ensure max AAS line is visible
  const maxDataValue = Math.max(...chartData.map(d => {
    const total = waitEvents.reduce((sum, event) => sum + (d[event] || 0), 0);
    return total;
  }), 0);

  const yAxisMax = status?.maxAAS
    ? Math.max(status.maxAAS * 1.2, maxDataValue * 1.1)
    : maxDataValue * 1.1 || 10;

  return (
    <ResponsiveContainer width="100%" height={300}>
      <BarChart data={chartData} barGap={1} barCategoryGap="15%">
        <CartesianGrid strokeDasharray="3 3" stroke="#e5e7eb" />
        <XAxis
          dataKey="time"
          stroke="#6b7280"
          style={{ fontSize: '12px' }}
        />
        <YAxis
          label={{ value: 'AAS', angle: -90, position: 'insideLeft', style: { fill: '#6b7280' } }}
          stroke="#6b7280"
          style={{ fontSize: '12px' }}
          domain={[0, yAxisMax]}
        />
        <Tooltip content={<CustomTooltip />} />
        <Legend
          wrapperStyle={{ fontSize: '12px' }}
          iconType="rect"
        />
        {/* Max AAS Reference Line (CPU Cores) */}
        {status?.maxAAS && (
          <ReferenceLine
            y={status.maxAAS}
            stroke="#ef4444"
            strokeDasharray="5 5"
            strokeWidth={2}
            label={{
              value: `Max AAS (${status.maxAAS} vCPUs)`,
              position: 'right',
              fill: '#ef4444',
              fontSize: 12,
              fontWeight: 600,
            }}
          />
        )}
        {waitEvents.map((event, index) => (
          <Bar
            key={event}
            dataKey={event}
            stackId="aas"
            fill={getWaitEventColor(event, index)}
            name={event}
            maxBarSize={40}
          />
        ))}
      </BarChart>
    </ResponsiveContainer>
  );
}
