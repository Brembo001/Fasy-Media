import { BrowserRouter, Navigate, Route, Routes } from 'react-router-dom'
import { Layout } from './components/Layout'
import { AudioProvider } from './context/AudioContext'
import { AuthProvider, useAuth } from './context/AuthContext'
import { ChangelogPage } from './pages/ChangelogPage'
import { DashboardPage } from './pages/DashboardPage'
import { LibraryPage } from './pages/LibraryPage'
import { LoginPage } from './pages/LoginPage'
import { SettingsPage } from './pages/SettingsPage'
import { YouTubeChannelsPage } from './pages/YouTubeChannelsPage'
import { YouTubeFeedPage } from './pages/YouTubeFeedPage'

function AppRoutes() {
  const { user, loading } = useAuth()

  if (loading) {
    return (
      <div className="flex min-h-screen items-center justify-center bg-[#0b0d10] text-sm text-zinc-500">
        Loading Fasy Media...
      </div>
    )
  }

  if (!user) {
    return <LoginPage />
  }

  return (
    <Routes>
      <Route element={<Layout />}>
        <Route path="/" element={<DashboardPage />} />
        <Route path="/movies" element={<LibraryPage mode="movies" />} />
        <Route path="/shows" element={<LibraryPage mode="shows" />} />
        <Route path="/media-other" element={<LibraryPage mode="other" />} />
        <Route path="/youtube" element={<YouTubeFeedPage />} />
        <Route path="/youtube/channels" element={<YouTubeChannelsPage />} />
        <Route path="/changelog" element={<ChangelogPage />} />
        <Route path="/settings" element={<SettingsPage />} />
        <Route path="*" element={<Navigate to="/" replace />} />
      </Route>
    </Routes>
  )
}

export function App() {
  return (
    <BrowserRouter>
      <AuthProvider>
        <AudioProvider>
          <AppRoutes />
        </AudioProvider>
      </AuthProvider>
    </BrowserRouter>
  )
}

export default App
