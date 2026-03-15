import { useQuery, useMutation, useQueryClient } from 'react-query'
import { notifApi } from '../api'

interface Notification {
  id: string
  title: string
  body: string
  type: string
  is_read: boolean
  created_at: string
}

export default function Notifications() {
  const qc = useQueryClient()
  const { data, isLoading } = useQuery('notifications', () => notifApi.list())
  const notifications: Notification[] = data?.data?.notifications ?? []
  const unreadCount: number = data?.data?.unread_count ?? 0

  const markRead = useMutation((id: string) => notifApi.markRead(id), {
    onSuccess: () => qc.invalidateQueries('notifications'),
  })

  return (
    <div>
      <div className="flex items-center gap-3 mb-6">
        <h1 className="text-2xl font-bold text-gray-900">Notifications</h1>
        {unreadCount > 0 && (
          <span className="bg-blue-600 text-white text-xs font-bold px-2 py-0.5 rounded-full">
            {unreadCount}
          </span>
        )}
      </div>

      {isLoading ? (
        <p className="text-gray-400">Loading…</p>
      ) : (
        <div className="space-y-2">
          {notifications.map((n) => (
            <div
              key={n.id}
              className={`bg-white rounded-xl border p-4 transition-colors ${
                n.is_read ? 'border-gray-200' : 'border-blue-200 bg-blue-50'
              }`}
            >
              <div className="flex items-start justify-between gap-4">
                <div className="flex-1">
                  <p className={`text-sm font-medium ${n.is_read ? 'text-gray-700' : 'text-blue-900'}`}>
                    {n.title}
                  </p>
                  {n.body && (
                    <p className="text-sm text-gray-500 mt-0.5">{n.body}</p>
                  )}
                  <p className="text-xs text-gray-400 mt-1">{n.created_at.replace('T', ' ').slice(0, 16)}</p>
                </div>
                {!n.is_read && (
                  <button
                    onClick={() => markRead.mutate(n.id)}
                    className="text-xs text-blue-600 hover:underline shrink-0"
                  >
                    Mark read
                  </button>
                )}
              </div>
            </div>
          ))}
          {notifications.length === 0 && (
            <div className="text-center py-12 text-gray-400">No notifications</div>
          )}
        </div>
      )}
    </div>
  )
}
