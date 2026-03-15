import { useParams } from 'react-router-dom'
import { useQuery } from 'react-query'
import { propertyApi, leaseApi, paymentApi, meterApi } from '../api'

export default function PropertyDetail() {
  const { id } = useParams<{ id: string }>()
  const { data: propData } = useQuery(['property', id], () => propertyApi.get(id!))
  const { data: leasesData } = useQuery(['leases', id], () => leaseApi.list(id))
  const property = propData?.data?.property
  const leases: { id: string; tenant_id: string; rent_amount: string; status: string; start_date: string }[] =
    leasesData?.data?.leases ?? []

  const activeLease = leases.find((l) => l.status === 'active')

  const { data: paymentsData } = useQuery(
    ['payments', activeLease?.id],
    () => paymentApi.list({ lease_id: activeLease?.id }),
    { enabled: !!activeLease },
  )
  const { data: readingsData } = useQuery(
    ['readings', activeLease?.id],
    () => meterApi.list(activeLease!.id),
    { enabled: !!activeLease },
  )

  const payments: { id: string; amount: string; status: string; due_date: string }[] =
    paymentsData?.data?.payments ?? []
  const readings: { id: string; type: string; value: number; period: string }[] =
    readingsData?.data?.readings ?? []

  if (!property) return <p className="text-gray-400">Loading…</p>

  return (
    <div className="space-y-6">
      <div>
        <h1 className="text-2xl font-bold text-gray-900">{property.title}</h1>
        <p className="text-gray-500 mt-1">{property.address}</p>
      </div>

      {/* Property info */}
      <div className="bg-white rounded-xl border border-gray-200 p-5 grid grid-cols-2 sm:grid-cols-4 gap-4 text-sm">
        {property.area > 0 && <Stat label="Area" value={`${property.area} m²`} />}
        {property.rooms > 0 && <Stat label="Rooms" value={property.rooms} />}
        {property.floor > 0 && <Stat label="Floor" value={`${property.floor}/${property.total_floors}`} />}
        <Stat label="Status" value={property.status} />
      </div>

      {/* Active lease */}
      {activeLease && (
        <div className="bg-white rounded-xl border border-gray-200 p-5">
          <h2 className="font-semibold text-gray-900 mb-3">Active Lease</h2>
          <div className="grid grid-cols-3 gap-4 text-sm">
            <Stat label="Rent" value={activeLease.rent_amount} />
            <Stat label="Since" value={activeLease.start_date} />
            <Stat label="Status" value={activeLease.status} />
          </div>
        </div>
      )}

      {/* Payment history */}
      <div className="bg-white rounded-xl border border-gray-200">
        <div className="px-5 py-4 border-b border-gray-200">
          <h2 className="font-semibold text-gray-900">Payment History</h2>
        </div>
        <table className="w-full text-sm">
          <thead className="bg-gray-50 border-b border-gray-200">
            <tr>
              <th className="px-5 py-3 text-left text-xs font-medium text-gray-500 uppercase">Amount</th>
              <th className="px-5 py-3 text-left text-xs font-medium text-gray-500 uppercase">Due</th>
              <th className="px-5 py-3 text-left text-xs font-medium text-gray-500 uppercase">Status</th>
            </tr>
          </thead>
          <tbody className="divide-y divide-gray-100">
            {payments.map((p) => (
              <tr key={p.id}>
                <td className="px-5 py-3 font-medium">{p.amount}</td>
                <td className="px-5 py-3 text-gray-500">{p.due_date}</td>
                <td className="px-5 py-3"><Badge status={p.status} /></td>
              </tr>
            ))}
            {payments.length === 0 && (
              <tr><td colSpan={3} className="px-5 py-6 text-center text-gray-400">No payments</td></tr>
            )}
          </tbody>
        </table>
      </div>

      {/* Meter readings */}
      <div className="bg-white rounded-xl border border-gray-200">
        <div className="px-5 py-4 border-b border-gray-200">
          <h2 className="font-semibold text-gray-900">Meter Readings</h2>
        </div>
        <table className="w-full text-sm">
          <thead className="bg-gray-50 border-b border-gray-200">
            <tr>
              <th className="px-5 py-3 text-left text-xs font-medium text-gray-500 uppercase">Type</th>
              <th className="px-5 py-3 text-left text-xs font-medium text-gray-500 uppercase">Value</th>
              <th className="px-5 py-3 text-left text-xs font-medium text-gray-500 uppercase">Period</th>
            </tr>
          </thead>
          <tbody className="divide-y divide-gray-100">
            {readings.map((r) => (
              <tr key={r.id}>
                <td className="px-5 py-3 capitalize">{r.type}</td>
                <td className="px-5 py-3">{r.value}</td>
                <td className="px-5 py-3 text-gray-500">{r.period}</td>
              </tr>
            ))}
            {readings.length === 0 && (
              <tr><td colSpan={3} className="px-5 py-6 text-center text-gray-400">No readings</td></tr>
            )}
          </tbody>
        </table>
      </div>
    </div>
  )
}

function Stat({ label, value }: { label: string; value: unknown }) {
  return (
    <div>
      <p className="text-xs text-gray-500 mb-0.5">{label}</p>
      <p className="font-medium text-gray-900">{String(value)}</p>
    </div>
  )
}

function Badge({ status }: { status: string }) {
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
