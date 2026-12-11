import { useEffect, useState } from 'react'
import { getCurrentUser, logout, type User } from './api/auth'
import { AuthForm } from './components/AuthForm'
import { UserBar } from './components/UserBar'
import { Dashboard } from './Dashboard'

const message = (e: unknown) => (e instanceof Error ? e.message : String(e))

export default function App() {
  // undefined : session en cours de vérification ; null : personne n'est connecté.
  const [user, setUser] = useState<User | null | undefined>(undefined)
  const [error, setError] = useState<string | null>(null)

  useEffect(() => {
    getCurrentUser()
      .then(setUser)
      .catch((e) => {
        setUser(null)
        setError(message(e))
      })
  }, [])

  async function handleLogout() {
    try {
      await logout()
    } catch (e) {
      setError(message(e))
    } finally {
      setUser(null)
    }
  }

  return (
    <>
      {/* Hors de <main> pour garder le rôle « banner » (repère d'accessibilité). */}
      {user && <UserBar user={user} onLogout={handleLogout} />}
      <main>
        <h1>Money Talk</h1>
        {error && (
          <p role="alert" className="error">
            Erreur : {error}
          </p>
        )}
        {user === undefined && <p>Chargement…</p>}
        {user === null && (
          <AuthForm
            onAuthenticated={(u) => {
              setError(null)
              setUser(u)
            }}
          />
        )}
        {user && <Dashboard onUnauthorized={() => setUser(null)} />}
      </main>
    </>
  )
}
