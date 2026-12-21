import React, { createContext, useContext, useEffect, useState } from 'react'
import { api, getToken, setToken } from '../api/client'
import type { HealthResponse, User } from '../types'

interface AuthContextValue {
  user: User | null
  health: HealthResponse | null
  loading: boolean
  login: (username: string, password: string) => Promise<void>
  setup: (username: string, displayName: string, password: string) => Promise<void>
  logout: () => void
  refreshUser: () => Promise<void>
}

const AuthContext = createContext<AuthContextValue | null>(null)

export function AuthProvider({ children }: { children: React.ReactNode }) {
  const [user, setUser] = useState<User | null>(null)
  const [health, setHealth] = useState<HealthResponse | null>(null)
  const [loading, setLoading] = useState(true)

  const refreshUser = async () => {
    try {
      const h = await api.health()
      setHealth(h)
      if (!h.needs_setup && getToken()) {
        const me = await api.me()
        setUser(me)
      } else {
        setUser(null)
      }
    } catch {
      setToken(null)
      setUser(null)
    } finally {
      setLoading(false)
    }
  }

  useEffect(() => {
    refreshUser()
  }, [])

  const login = async (username: string, password: string) => {
    const res = await api.login({ username, password })
    setToken(res.token)
    setUser(res.user)
  }

  const setup = async (username: string, displayName: string, password: string) => {
    const res = await api.setup({ username, display_name: displayName, password })
    setToken(res.token)
    setUser(res.user)
    const h = await api.health()
    setHealth(h)
  }

  const logout = () => {
    setToken(null)
    setUser(null)
  }

  return (
    <AuthContext.Provider value={{ user, health, loading, login, setup, logout, refreshUser }}>
      {children}
    </AuthContext.Provider>
  )
}

export function useAuth() {
  const ctx = useContext(AuthContext)
  if (!ctx) throw new Error('useAuth must be used inside AuthProvider')
  return ctx
}
