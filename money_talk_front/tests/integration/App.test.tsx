import { render, screen, waitFor, within } from '@testing-library/react'
import userEvent from '@testing-library/user-event'
import { http, HttpResponse } from 'msw'
import { setupServer } from 'msw/node'
import { afterAll, afterEach, beforeAll, beforeEach, describe, expect, it } from 'vitest'
import App from '../../src/App'

const alice = { id: '6b0019506723ec33747c62f0', email: 'alice@example.com', firstName: 'Alice', lastName: 'Martin' }

const transactions = [
  {
    ID: '6b0019506723ec33747c6201',
    description: 'Salaire',
    amount: 250000,
    type: 'income',
    date: '2026-10-28T09:00:00.000Z',
  },
  {
    ID: '6b0019506723ec33747c6202',
    description: 'Loyer',
    amount: 85000,
    type: 'expense',
    date: '2026-10-27T08:00:00.000Z',
  },
]

// Backend en mémoire : la session est simulée par un booléen, comme le ferait le cookie HttpOnly.
let loggedIn = true
const unauthorized = () => HttpResponse.json({ statusCode: 401, message: 'authentication required' }, { status: 401 })

const server = setupServer(
  http.get('*/api/auth/me', () => (loggedIn ? HttpResponse.json(alice) : unauthorized())),
  http.post('*/api/auth/login', async ({ request }) => {
    const body = (await request.json()) as { email: string; password: string }
    if (body.password !== 'azertyuiop') {
      return HttpResponse.json({ statusCode: 401, message: 'invalid email or password' }, { status: 401 })
    }
    loggedIn = true
    return HttpResponse.json(alice)
  }),
  http.post('*/api/auth/register', async ({ request }) => {
    const body = (await request.json()) as typeof alice
    loggedIn = true
    return HttpResponse.json({ ...body, id: '6b0019506723ec33747c62f1' }, { status: 201 })
  }),
  http.post('*/api/auth/logout', () => {
    loggedIn = false
    return new HttpResponse(null, { status: 204 })
  }),
  http.get('*/api/transactions', () => (loggedIn ? HttpResponse.json(transactions) : unauthorized())),
  http.post('*/api/transactions', async ({ request }) => {
    const body = (await request.json()) as object
    return HttpResponse.json({ ID: '6b0019506723ec33747c6203', ...body }, { status: 201 })
  }),
  http.delete('*/api/transactions/:id', () => {
    return new HttpResponse(null, { status: 200 })
  }),
)

beforeAll(() => server.listen())
beforeEach(() => {
  loggedIn = true
})
afterEach(() => server.resetHandlers())
afterAll(() => server.close())

async function loginAsAlice(password = 'azertyuiop') {
  await userEvent.type(await screen.findByLabelText('E-mail'), alice.email)
  await userEvent.type(screen.getByLabelText('Mot de passe'), password)
  await userEvent.click(screen.getByRole('button', { name: 'Se connecter' }))
}

describe('App', () => {
  it('affiche la liste des transactions', async () => {
    render(<App />)

    expect(await screen.findByText('Salaire')).toBeInTheDocument()
    expect(screen.getByText('Loyer')).toBeInTheDocument()
  })

  it('affiche les informations de l utilisateur connecté', async () => {
    render(<App />)

    const bar = await screen.findByRole('banner', { name: 'Utilisateur connecté' })
    expect(within(bar).getByText('Alice Martin')).toBeInTheDocument()
    expect(within(bar).getByText('(alice@example.com)')).toBeInTheDocument()
  })

  it('affiche le solde', async () => {
    render(<App />)
    await screen.findByText('Salaire')

    expect(screen.getByTestId('balance').textContent).toContain('650,00')
  })

  it('ajoute une transaction', async () => {
    render(<App />)
    await screen.findByText('Salaire')

    await userEvent.type(screen.getByLabelText('Description'), 'Cinema')
    await userEvent.type(screen.getByLabelText('Montant'), '10')
    await userEvent.click(screen.getByText('Ajouter'))

    expect(await screen.findByText('Cinema')).toBeInTheDocument()
  })

  it('supprime une transaction', async () => {
    render(<App />)
    await screen.findByText('Loyer')

    await userEvent.click(screen.getByLabelText('Supprimer Loyer'))

    await waitFor(() => {
      expect(screen.queryByText('Loyer')).toBeNull()
    })
    expect(screen.getByText('Salaire')).toBeInTheDocument()
  })

  it('affiche une erreur si l api plante', async () => {
    server.use(
      http.get('*/api/transactions', () => {
        return HttpResponse.json({ statusCode: 500, message: 'internal error' }, { status: 500 })
      }),
    )
    render(<App />)

    expect(await screen.findByText('Erreur : internal error')).toBeInTheDocument()
  })

  it('affiche un message quand il n y a pas de transaction', async () => {
    server.use(
      http.get('*/api/transactions', () => {
        return HttpResponse.json([])
      }),
    )
    render(<App />)

    expect(await screen.findByText('Aucune transaction.')).toBeInTheDocument()
  })

  it('demande la connexion quand il n y a pas de session', async () => {
    loggedIn = false
    render(<App />)

    expect(await screen.findByRole('heading', { name: 'Connexion' })).toBeInTheDocument()
    expect(screen.queryByText('Salaire')).toBeNull()
  })

  it('connecte l utilisateur puis affiche ses transactions', async () => {
    loggedIn = false
    render(<App />)

    await loginAsAlice()

    expect(await screen.findByText('Salaire')).toBeInTheDocument()
    expect(screen.getByText('Alice Martin')).toBeInTheDocument()
  })

  it('refuse un mauvais mot de passe', async () => {
    loggedIn = false
    render(<App />)

    await loginAsAlice('mauvais-mdp')

    expect(await screen.findByText('E-mail ou mot de passe incorrect.')).toBeInTheDocument()
    expect(screen.queryByText('Salaire')).toBeNull()
  })

  it('crée un compte', async () => {
    loggedIn = false
    render(<App />)

    await userEvent.click(await screen.findByRole('button', { name: 'Créer un compte' }))
    await userEvent.type(screen.getByLabelText('Prénom'), 'Bob')
    await userEvent.type(screen.getByLabelText('Nom'), 'Durand')
    await userEvent.type(screen.getByLabelText('E-mail'), 'bob@example.com')
    await userEvent.type(screen.getByLabelText('Mot de passe'), 'azertyuiop')
    await userEvent.click(screen.getByRole('button', { name: 'Créer mon compte' }))

    expect(await screen.findByText('Bob Durand')).toBeInTheDocument()
  })

  it('déconnecte l utilisateur', async () => {
    render(<App />)
    await screen.findByText('Salaire')

    await userEvent.click(screen.getByRole('button', { name: 'Se déconnecter' }))

    expect(await screen.findByRole('heading', { name: 'Connexion' })).toBeInTheDocument()
    expect(screen.queryByText('Salaire')).toBeNull()
  })

  it('revient à la connexion quand la session expire', async () => {
    server.use(http.get('*/api/transactions', unauthorized))
    render(<App />)

    expect(await screen.findByRole('heading', { name: 'Connexion' })).toBeInTheDocument()
  })

  it('affiche le contenu venant de l api comme du texte (pas de XSS)', async () => {
    const payload = '<img src=x onerror="window.__xss=1">'
    server.use(
      http.get('*/api/auth/me', () => HttpResponse.json({ ...alice, firstName: '<b>Alice</b>' })),
      http.get('*/api/transactions', () => HttpResponse.json([{ ...transactions[0], description: payload }])),
    )
    const { container } = render(<App />)

    expect(await screen.findByText(payload)).toBeInTheDocument()
    expect(screen.getByText('<b>Alice</b> Martin')).toBeInTheDocument()
    expect(container.querySelector('img')).toBeNull()
    expect(container.querySelector('b')).toBeNull()
    expect((window as { __xss?: number }).__xss).toBeUndefined()
  })

  it('affiche une erreur et le formulaire si la vérification de session échoue', async () => {
    server.use(http.get('*/api/auth/me', () => HttpResponse.json({ message: 'internal error' }, { status: 500 })))
    render(<App />)

    expect(await screen.findByText('Erreur : internal error')).toBeInTheDocument()
    expect(screen.getByRole('heading', { name: 'Connexion' })).toBeInTheDocument()
  })

  it('termine la session locale même si la déconnexion échoue', async () => {
    server.use(http.post('*/api/auth/logout', () => HttpResponse.json({ message: 'internal error' }, { status: 500 })))
    render(<App />)
    await screen.findByText('Salaire')

    await userEvent.click(screen.getByRole('button', { name: 'Se déconnecter' }))

    expect(await screen.findByRole('heading', { name: 'Connexion' })).toBeInTheDocument()
    expect(screen.getByText('Erreur : internal error')).toBeInTheDocument()
  })

  it('affiche une erreur si l ajout ou la suppression échoue', async () => {
    const failure = () => HttpResponse.json({ message: 'internal error' }, { status: 500 })
    server.use(http.post('*/api/transactions', failure), http.delete('*/api/transactions/:id', failure))
    render(<App />)
    await screen.findByText('Loyer')

    await userEvent.type(screen.getByLabelText('Description'), 'Cinema')
    await userEvent.type(screen.getByLabelText('Montant'), '10')
    await userEvent.click(screen.getByText('Ajouter'))
    expect(await screen.findByText('Erreur : internal error')).toBeInTheDocument()

    await userEvent.click(screen.getByLabelText('Supprimer Loyer'))
    expect(await screen.findByText('Erreur : internal error')).toBeInTheDocument()
    expect(screen.getByText('Loyer')).toBeInTheDocument()
  })
})
