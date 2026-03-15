import { useState } from 'react'
import { useQuery, useMutation, useQueryClient } from 'react-query'
import { paymentApi } from '../api'

type Tab = 'all' | 'pending' | 'paid' | 'overdue'

const TABS: Tab[] = ['all', 'pending', 'paid', 'overdue']

interface Payment {
  id: string
  lease_id: string
  amount: string
  type: string
  status: string
  due_date: string
  paid_at?: string
}

export default function Payments() {
  const [tab, setTab] = useState<Tab>('all')
  const qc = useQueryClient()

  const { data, isLoading } = useQuery(['payments', tab], () =>
    paymentApi.list(tab === 'all' ? undefined : { status: tab }),
  )
  const payments: Payment[] = data?.data?.payments ?? []

  const markPaid = useMutation(
    (id: string) => paymentApi.updateStatus(id, { status: 'paid' }),
    { onSuccess: () => qc.invalidateQueries('payments') },
  )

  return (
    <div>
      <h1 className="text-2xl font-bold text-gray-900 mb-6">Payments</h1>

      {/* Tabs */}
      <div className="flex gap-1 mb-5 bg-gray-100 rounded-lg p-1 w-fit">
        {TABS.map((t) => (
          <button
            key={t}
            onClick={() => setTab(t)}
            className={`px-4 py-1.5 rounded-md text-sm font-medium transition-colors ${
              tab === t ? 'bg-white shadow-sm text-gray-900' : 'text-gray-500 hover:text-gray-700'
            }`}
          >
            {t.charAt(0).toUpperCase() + t.slice(1)}
          </button>
        ))}
      </div>

      <div className="bg-white rounded-xl border border-gray-200">
        {isLoading ? (
          <p className="px-5 py-8 text-center text-gray-400">Loading…</p>
        ) : (
          <table className="w-full text-sm">
            <thead className="bg-gray-50 border-b border-gray-200">
              <tr>
                <th className="px-5 py-3 text-left text-xs font-medium text-gray-500 uppercase">Amount</th>
                <th className="px-5 py-3 text-left text-xs font-medium text-gray-500 uppercase">Type</th>
                <th className="px-5 py-3 text-left text-xs font-medium text-gray-500 uppercase">Due</th>
                <th className="px-5 py-3 text-left text-xs font-medium text-gray-500 uppercase">Status</th>
                <th className="px-5 py-3" />
              </tr>
            </thead>
            <tbody className="divide-y divide-gray-100">
              {payments.map((p) => (
                <tr key={p.id} className="hover:bg-gray-50">
                  <td className="px-5 py-3 font-medium">{p.amount}</td>
                  <td className="px-5 py-3 capitalize text-gray-500">{p.type}</td>
                  <td className="px-5 py-3 text-gray-500">{p.due_date}</td>
                  <td className="px-5 py-3">
                    <StatusBadge status={p.status} />
                  </td>
                  <td className="px-5 py-3 text-right">
                    {p.status !== 'paid' && (
                      <button
                        onClick={() => markPaid.mutate(p.id)}
                        disabled={markPaid.isLoading}
                        className="text-xs text-blue-600 hover:underline disabled:opacity-50"
                      >
                        Mark paid
                      </button>
                    )}
                  </td>
                </tr>
              ))}
              {payments.length === 0 && (
                <tr><td colSpan={5} className="px-5 py-8 text-center text-gray-400">No payments</td></tr>
              )}
            </tbody>
          </table>
        )}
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
