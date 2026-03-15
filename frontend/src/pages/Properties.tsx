import { useState } from 'react'
import { useQuery, useMutation, useQueryClient } from 'react-query'
import { Link } from 'react-router-dom'
import { propertyApi } from '../api'

interface Property {
  id: string
  title: string
  address: string
  area: number
  rooms: number
  floor: number
  status: string
}

export default function Properties() {
  const qc = useQueryClient()
  const { data, isLoading } = useQuery('properties', () => propertyApi.list())
  const properties: Property[] = data?.data?.properties ?? []

  const [showForm, setShowForm] = useState(false)
  const [form, setForm] = useState({ title: '', address: '', area: 0, rooms: 0, floor: 0, total_floors: 0, description: '' })
  const setF = (k: string, v: unknown) => setForm((f) => ({ ...f, [k]: v }))

  const createMutation = useMutation((body: object) => propertyApi.create(body), {
    onSuccess: () => {
      qc.invalidateQueries('properties')
      setShowForm(false)
      setForm({ title: '', address: '', area: 0, rooms: 0, floor: 0, total_floors: 0, description: '' })
    },
  })

  const handleCreate = (e: React.FormEvent) => {
    e.preventDefault()
    createMutation.mutate(form)
  }

  return (
    <div>
      <div className="flex items-center justify-between mb-6">
        <h1 className="text-2xl font-bold text-gray-900">Properties</h1>
        <button
          onClick={() => setShowForm(!showForm)}
          className="bg-blue-600 text-white px-4 py-2 rounded-md text-sm font-medium hover:bg-blue-700"
        >
          + Add property
        </button>
      </div>

      {showForm && (
        <form onSubmit={handleCreate} className="bg-white rounded-xl border border-gray-200 p-5 mb-6 grid grid-cols-2 gap-4">
          <div className="col-span-2">
            <label className="block text-sm font-medium text-gray-700 mb-1">Title</label>
            <input value={form.title} onChange={(e) => setF('title', e.target.value)} required className="w-full border rounded-md px-3 py-2 text-sm" />
          </div>
          <div className="col-span-2">
            <label className="block text-sm font-medium text-gray-700 mb-1">Address</label>
            <input value={form.address} onChange={(e) => setF('address', e.target.value)} required className="w-full border rounded-md px-3 py-2 text-sm" />
          </div>
          <div>
            <label className="block text-sm font-medium text-gray-700 mb-1">Area (m²)</label>
            <input type="number" value={form.area} onChange={(e) => setF('area', +e.target.value)} className="w-full border rounded-md px-3 py-2 text-sm" />
          </div>
          <div>
            <label className="block text-sm font-medium text-gray-700 mb-1">Rooms</label>
            <input type="number" value={form.rooms} onChange={(e) => setF('rooms', +e.target.value)} className="w-full border rounded-md px-3 py-2 text-sm" />
          </div>
          <div>
            <label className="block text-sm font-medium text-gray-700 mb-1">Floor</label>
            <input type="number" value={form.floor} onChange={(e) => setF('floor', +e.target.value)} className="w-full border rounded-md px-3 py-2 text-sm" />
          </div>
          <div>
            <label className="block text-sm font-medium text-gray-700 mb-1">Total floors</label>
            <input type="number" value={form.total_floors} onChange={(e) => setF('total_floors', +e.target.value)} className="w-full border rounded-md px-3 py-2 text-sm" />
          </div>
          <div className="col-span-2">
            <label className="block text-sm font-medium text-gray-700 mb-1">Description</label>
            <textarea value={form.description} onChange={(e) => setF('description', e.target.value)} rows={2} className="w-full border rounded-md px-3 py-2 text-sm" />
          </div>
          <div className="col-span-2 flex gap-3">
            <button type="submit" disabled={createMutation.isLoading} className="bg-blue-600 text-white px-4 py-2 rounded-md text-sm font-medium hover:bg-blue-700 disabled:opacity-50">
              {createMutation.isLoading ? 'Saving…' : 'Save'}
            </button>
            <button type="button" onClick={() => setShowForm(false)} className="border border-gray-300 px-4 py-2 rounded-md text-sm text-gray-600 hover:bg-gray-50">
              Cancel
            </button>
          </div>
        </form>
      )}

      {isLoading ? (
        <p className="text-gray-400">Loading…</p>
      ) : (
        <div className="grid grid-cols-1 sm:grid-cols-2 lg:grid-cols-3 gap-4">
          {properties.map((p) => (
            <Link key={p.id} to={`/properties/${p.id}`} className="bg-white rounded-xl border border-gray-200 p-5 hover:shadow-sm transition-shadow">
              <div className="flex items-start justify-between mb-2">
                <h3 className="font-semibold text-gray-900 line-clamp-1">{p.title}</h3>
                <StatusBadge status={p.status} />
              </div>
              <p className="text-sm text-gray-500 mb-3 line-clamp-1">{p.address}</p>
              <div className="flex gap-4 text-xs text-gray-400">
                {p.area > 0 && <span>{p.area} m²</span>}
                {p.rooms > 0 && <span>{p.rooms} rooms</span>}
                {p.floor > 0 && <span>Floor {p.floor}</span>}
              </div>
            </Link>
          ))}
          {properties.length === 0 && (
            <p className="col-span-3 text-gray-400 py-8 text-center">No properties yet</p>
          )}
        </div>
      )}
    </div>
  )
}

function StatusBadge({ status }: { status: string }) {
  return (
    <span className={`text-xs font-medium px-2 py-0.5 rounded ${status === 'active' ? 'bg-green-100 text-green-700' : 'bg-gray-100 text-gray-500'}`}>
      {status}
    </span>
  )
}
