import { useQuery } from 'react-query'
import { Link } from 'react-router-dom'
import { propertyApi, leaseApi, paymentApi } from '../api'

interface StatCardProps { label: string; value: number | string; color?: string }
function StatCard({ label, value, color = 'text-gray-900' }: StatCardProps) {
  return (
    <div className="bg-white rounded-xl border border-gray-200 p-5">
      <p className="text-sm text-gray-500 mb-1">{label}</p>
      <p className={`text-3xl font-bold ${color}`}>{value}</p>
    </div>
  )
}

export default function Dashboard() {
  const { data: propsData } = useQuery('properties', () => propertyApi.list())
  const { data: leasesData } = useQuery('leases', () => leaseApi.list())
  const { data: overdueData } = useQuery('overdue', () => paymentApi.list({ status: 'overdue' }))
  const { data: recentData } = useQuery('recent-payments', () => paymentApi.list())

  const properties: unknown[] = propsData?.data?.properties ?? []
  const leases: unknown[] = leasesData?.data?.leases ?? []
  const overdue: unknown[] = overdueData?.data?.payments ?? []
  const recentPayments: { id: string; amount: string; status: string; due_date: string; lease_id: string }[] =
    (recentData?.data?.payments ?? []).slice(0, 10)

  return (
    <div>
      <h1 className="text-2xl font-bold text-gray-900 mb-6">Dashboard</h1>

      <div className="grid grid-cols-1 sm:grid-cols-3 gap-4 mb-8">
        <StatCard label="Properties" value={properties.length} />
        <StatCard label="Active leases" value={leases.length} />
        <StatCard label="Overdue payments" value={overdue.length} color="text-red-600" />
      </div>

      <div className="bg-white rounded-xl border border-gray-200">
        <div className="px-5 py-4 border-b border-gray-200 flex justify-between items-center">
          <h2 className="font-semibold text-gray-900">Recent Payments</h2>
          <Link to="/payments" className="text-sm text-blue-600 hover:underline">View all</Link>
        </div>
        <table className="w-full text-sm">
          <thead className="bg-gray-50 border-b border-gray-200">
            <tr>
              <th className="px-5 py-3 text-left text-xs font-medium text-gray-500 uppercase tracking-wide">Amount</th>
              <th className="px-5 py-3 text-left text-xs font-medium text-gray-500 uppercase tracking-wide">Due</th>
              <th className="px-5 py-3 text-left text-xs font-medium text-gray-500 uppercase tracking-wide">Status</th>
            </tr>
          </thead>
          <tbody className="divide-y divide-gray-100">
            {recentPayments.map((p) => (
              <tr key={p.id} className="hover:bg-gray-50">
                <td className="px-5 py-3 font-medium">{p.amount}</td>
                <td className="px-5 py-3 text-gray-500">{p.due_date}</td>
                <td className="px-5 py-3">
                  <StatusBadge status={p.status} />
                </td>
              </tr>
            ))}
            {recentPayments.length === 0 && (
              <tr><td colSpan={3} className="px-5 py-8 text-center text-gray-400">No payments yet</td></tr>
            )}
          </tbody>
        </table>
      </div>
    </div>
  )
}

function StatusBadge({ status }: { status: string }) {
  const colors: Record<string, string> = {
    paid: 'bg-green-100 text-green-700',
    pending: 'bg-yellow-100 text-yellow-700',
    overdue: 'bg-red-100 text-red-700',
  }
  return (
    <span className={`inline-flex px-2 py-0.5 rounded text-xs font-medium ${colors[status] ?? 'bg-gray-100 text-gray-600'}`}>
      {status}
    </span>
  )
}
