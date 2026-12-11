import { afterEach, describe, expect, it, vi } from 'vitest'
import { getCurrentUser, login, logout, register } from '../../src/api/auth'

const alice = { id: '1', email: 'alice@example.com', firstName: 'Alice', lastName: 'Martin' }
const json = (body: unknown, status = 200) => new Response(JSON.stringify(body), { status })

afterEach(() => {
  vi.unstubAllGlobals()
})

describe('api auth', () => {
  it('getCurrentUser renvoie l utilisateur de la session', async () => {
    const fakeFetch = vi.fn().mockResolvedValue(json(alice))
    vi.stubGlobal('fetch', fakeFetch)

    expect(await getCurrentUser()).toEqual(alice)
    expect(fakeFetch.mock.calls[0][0]).toBe('http://localhost:3000/api/auth/me')
    expect(fakeFetch.mock.calls[0][1].credentials).toBe('same-origin')
  })

  it('getCurrentUser renvoie null sans session', async () => {
    vi.stubGlobal(
      'fetch',
      vi.fn().mockResolvedValue(json({ statusCode: 401, message: 'authentication required' }, 401)),
    )

    expect(await getCurrentUser()).toBeNull()
  })

  it('getCurrentUser propage les autres erreurs', async () => {
    vi.stubGlobal('fetch', vi.fn().mockResolvedValue(json({ statusCode: 500, message: 'internal error' }, 500)))

    await expect(getCurrentUser()).rejects.toThrow('internal error')
  })

  it('login envoie les identifiants en JSON', async () => {
    const fakeFetch = vi.fn().mockResolvedValue(json(alice))
    vi.stubGlobal('fetch', fakeFetch)

    await login({ email: alice.email, password: 'azertyuiop' })

    const [url, options] = fakeFetch.mock.calls[0]
    expect(url).toBe('http://localhost:3000/api/auth/login')
    expect(options.method).toBe('POST')
    expect(options.headers['Content-Type']).toBe('application/json')
    expect(JSON.parse(options.body)).toEqual({ email: alice.email, password: 'azertyuiop' })
  })

  it('register et logout appellent les bonnes routes', async () => {
    const fakeFetch = vi
      .fn()
      .mockResolvedValueOnce(json(alice, 201))
      .mockResolvedValueOnce(new Response(null, { status: 204 }))
    vi.stubGlobal('fetch', fakeFetch)

    await register({ email: alice.email, password: 'azertyuiop', firstName: 'Alice', lastName: 'Martin' })
    await logout()

    expect(fakeFetch.mock.calls[0][0]).toBe('http://localhost:3000/api/auth/register')
    expect(fakeFetch.mock.calls[1][0]).toBe('http://localhost:3000/api/auth/logout')
    expect(fakeFetch.mock.calls[1][1].method).toBe('POST')
  })
})
