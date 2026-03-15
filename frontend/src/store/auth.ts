import { create } from 'zustand'
import { persist } from 'zustand/middleware'

interface User {
  id?: string
  email?: string
  role: 'landlord' | 'tenant'
}

interface AuthState {
  user: User | null
  accessToken: string | null
  refreshToken: string | null
  login: (tokens: { accessToken: string; refreshToken: string }, user?: User) => void
  setTokens: (tokens: { accessToken: string; refreshToken: string }) => void
  logout: () => void
}

export const useAuthStore = create<AuthState>()(
  persist(
    (set) => ({
      user: null,
      accessToken: null,
      refreshToken: null,
      login: (tokens, user) =>
        set({ accessToken: tokens.accessToken, refreshToken: tokens.refreshToken, user: user ?? null }),
      setTokens: (tokens) =>
        set({ accessToken: tokens.accessToken, refreshToken: tokens.refreshToken }),
      logout: () => set({ user: null, accessToken: null, refreshToken: null }),
    }),
    { name: 'rentflow-auth' },
  ),
)
