import type { User } from '../api/auth'

type Props = { user: User; onLogout: () => void }

// Les informations de l'utilisateur sont rendues comme du texte : React les échappe, aucune
// donnée venant de l'API n'est jamais interprétée comme du HTML.
export function UserBar({ user, onLogout }: Readonly<Props>) {
  return (
    <header className="user-bar" aria-label="Utilisateur connecté">
      <span>
        Connecté : <strong>{`${user.firstName} ${user.lastName}`}</strong> <small>({user.email})</small>
      </span>
      <button type="button" onClick={onLogout}>
        Se déconnecter
      </button>
    </header>
  )
}
