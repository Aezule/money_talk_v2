import { useState, type FormEvent } from 'react'
import { login, register, type User } from '../api/auth'
import { ApiError } from '../api/http'

type Props = { onAuthenticated: (user: User) => void }

const MESSAGES: Record<number, string> = {
  400: 'Vérifiez les champs (mot de passe : 8 à 72 caractères).',
  401: 'E-mail ou mot de passe incorrect.',
  409: 'Un compte existe déjà avec cet e-mail.',
  429: 'Trop de tentatives, réessayez dans quelques minutes.',
}

const describe = (e: unknown) =>
  e instanceof ApiError ? (MESSAGES[e.status] ?? e.message) : 'Service indisponible, réessayez plus tard.'

export function AuthForm({ onAuthenticated }: Readonly<Props>) {
  const [mode, setMode] = useState<'login' | 'register'>('login')
  const [email, setEmail] = useState('')
  const [password, setPassword] = useState('')
  const [firstName, setFirstName] = useState('')
  const [lastName, setLastName] = useState('')
  const [error, setError] = useState<string | null>(null)
  const [pending, setPending] = useState(false)
  const isRegister = mode === 'register'

  async function handleSubmit(e: FormEvent) {
    e.preventDefault()
    setError(null)
    setPending(true)
    try {
      const user = isRegister
        ? await register({ email, password, firstName: firstName.trim(), lastName: lastName.trim() })
        : await login({ email, password })
      setPassword('')
      onAuthenticated(user)
    } catch (err) {
      setError(describe(err))
    } finally {
      setPending(false)
    }
  }

  return (
    <section aria-labelledby="auth-title">
      <h2 id="auth-title">{isRegister ? 'Créer un compte' : 'Connexion'}</h2>
      <form onSubmit={handleSubmit} aria-label={isRegister ? 'Inscription' : 'Connexion'}>
        {isRegister && (
          <>
            <input
              aria-label="Prénom"
              placeholder="Prénom"
              autoComplete="given-name"
              required
              maxLength={100}
              value={firstName}
              onChange={(e) => setFirstName(e.target.value)}
            />
            <input
              aria-label="Nom"
              placeholder="Nom"
              autoComplete="family-name"
              required
              maxLength={100}
              value={lastName}
              onChange={(e) => setLastName(e.target.value)}
            />
          </>
        )}
        <input
          aria-label="E-mail"
          placeholder="E-mail"
          type="email"
          autoComplete="email"
          required
          value={email}
          onChange={(e) => setEmail(e.target.value)}
        />
        <input
          aria-label="Mot de passe"
          placeholder="Mot de passe"
          type="password"
          autoComplete={isRegister ? 'new-password' : 'current-password'}
          required
          minLength={isRegister ? 8 : undefined}
          maxLength={72}
          value={password}
          onChange={(e) => setPassword(e.target.value)}
        />
        <button type="submit" disabled={pending}>
          {isRegister ? 'Créer mon compte' : 'Se connecter'}
        </button>
      </form>
      {error && (
        <p role="alert" className="error">
          {error}
        </p>
      )}
      <button
        type="button"
        className="link"
        onClick={() => {
          setMode(isRegister ? 'login' : 'register')
          setError(null)
        }}
      >
        {isRegister ? 'J’ai déjà un compte' : 'Créer un compte'}
      </button>
    </section>
  )
}
