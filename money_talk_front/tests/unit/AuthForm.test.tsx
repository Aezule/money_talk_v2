import { render, screen } from '@testing-library/react'
import userEvent from '@testing-library/user-event'
import { afterEach, describe, expect, it, vi } from 'vitest'
import { AuthForm } from '../../src/components/AuthForm'

const alice = { id: '1', email: 'alice@example.com', firstName: 'Alice', lastName: 'Martin' }
const json = (body: unknown, status = 200) => new Response(JSON.stringify(body), { status })

afterEach(() => {
  vi.unstubAllGlobals()
})

async function submitLogin() {
  await userEvent.type(screen.getByLabelText('E-mail'), alice.email)
  await userEvent.type(screen.getByLabelText('Mot de passe'), 'azertyuiop')
  await userEvent.click(screen.getByRole('button', { name: 'Se connecter' }))
}

describe('AuthForm', () => {
  it('connecte et transmet l utilisateur', async () => {
    vi.stubGlobal('fetch', vi.fn().mockResolvedValue(json(alice)))
    const onAuthenticated = vi.fn()
    render(<AuthForm onAuthenticated={onAuthenticated} />)

    await submitLogin()

    expect(onAuthenticated).toHaveBeenCalledWith(alice)
  })

  it('le mot de passe n est jamais affiché en clair', () => {
    render(<AuthForm onAuthenticated={vi.fn()} />)

    expect(screen.getByLabelText('Mot de passe')).toHaveAttribute('type', 'password')
    expect(screen.getByLabelText('Mot de passe')).toHaveAttribute('autocomplete', 'current-password')
  })

  it.each([
    [401, 'E-mail ou mot de passe incorrect.'],
    [429, 'Trop de tentatives, réessayez dans quelques minutes.'],
    [400, 'Vérifiez les champs (mot de passe : 8 à 72 caractères).'],
    [418, 'teapot'],
  ])('affiche un message pour une réponse %i', async (status, expected) => {
    vi.stubGlobal('fetch', vi.fn().mockResolvedValue(json({ statusCode: status, message: 'teapot' }, status)))
    const onAuthenticated = vi.fn()
    render(<AuthForm onAuthenticated={onAuthenticated} />)

    await submitLogin()

    expect(await screen.findByRole('alert')).toHaveTextContent(expected)
    expect(onAuthenticated).not.toHaveBeenCalled()
  })

  it('affiche un message si le service est injoignable', async () => {
    vi.stubGlobal('fetch', vi.fn().mockRejectedValue(new TypeError('Failed to fetch')))
    render(<AuthForm onAuthenticated={vi.fn()} />)

    await submitLogin()

    expect(await screen.findByRole('alert')).toHaveTextContent('Service indisponible')
  })

  it('bascule vers l inscription et signale un e-mail déjà pris', async () => {
    vi.stubGlobal('fetch', vi.fn().mockResolvedValue(json({ statusCode: 409, message: 'taken' }, 409)))
    render(<AuthForm onAuthenticated={vi.fn()} />)

    await userEvent.click(screen.getByRole('button', { name: 'Créer un compte' }))
    expect(screen.getByLabelText('Mot de passe')).toHaveAttribute('autocomplete', 'new-password')
    await userEvent.type(screen.getByLabelText('Prénom'), 'Alice')
    await userEvent.type(screen.getByLabelText('Nom'), 'Martin')
    await userEvent.type(screen.getByLabelText('E-mail'), alice.email)
    await userEvent.type(screen.getByLabelText('Mot de passe'), 'azertyuiop')
    await userEvent.click(screen.getByRole('button', { name: 'Créer mon compte' }))

    expect(await screen.findByRole('alert')).toHaveTextContent('Un compte existe déjà avec cet e-mail.')

    await userEvent.click(screen.getByRole('button', { name: 'J’ai déjà un compte' }))
    expect(screen.getByRole('heading', { name: 'Connexion' })).toBeInTheDocument()
    expect(screen.queryByRole('alert')).toBeNull()
  })
})
