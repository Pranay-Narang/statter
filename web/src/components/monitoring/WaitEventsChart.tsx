import { BarChart, Bar, XAxis, YAxis, CartesianGrid, Tooltip, Legend, ResponsiveContainer } from 'recharts';
import { useMonitoringStore } from '../../stores/monitoringStore';

export function WaitEventsChart() {
  const { waitEvents } = useMonitoringStore();

  // Transform data for Recharts
  const chartData = waitEvents.slice(0, 10).map((event) => ({
    name: event.event_name,
    AAS: event.aas,
    Percentage: event.percentage,
  }));

  if (chartData.length === 0) {
    return (
      <div className="flex items-center justify-center h-64 text-gray-500">
        No wait events
      </div>
    );
  }

  return (
    <ResponsiveContainer width="100%" height={300}>
      <BarChart data={chartData}>
        <CartesianGrid strokeDasharray="3 3" stroke="#e5e7eb" />
        <XAxis
          dataKey="name"
          stroke="#6b7280"
          style={{ fontSize: '12px' }}
          angle={-45}
          textAnchor="end"
          height={80}
        />
        <YAxis
          label={{ value: 'AAS', angle: -90, position: 'insideLeft', style: { fill: '#6b7280' } }}
          stroke="#6b7280"
          style={{ fontSize: '12px' }}
        />
        <Tooltip
          contentStyle={{
            backgroundColor: 'white',
            border: '1px solid #e5e7eb',
            borderRadius: '6px',
          }}
          formatter={(value: number | undefined, name: string | undefined) => {
            if (value === undefined) return '';
            if (name === 'AAS') {
              return value.toFixed(2);
            }
            return `${value.toFixed(1)}%`;
          }}
        />
        <Legend />
        <Bar dataKey="AAS" fill="#3b82f6" name="Average Active Sessions" />
      </BarChart>
    </ResponsiveContainer>
  );
}
