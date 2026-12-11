import { afterEach, describe, expect, it, vi } from 'vitest'
import { createTransaction, deleteTransaction, listTransactions, transactionPath } from '../../src/api/transactions'

const VALID_ID = '6b0019506723ec33747c6296'

afterEach(() => {
  vi.unstubAllGlobals()
})

describe('api transactions', () => {
  it('listTransactions appelle GET /api/transactions', async () => {
    const fakeData = [{ ID: '1', description: 'Courses', amount: 1200, type: 'expense' }]
    const fakeFetch = vi.fn().mockResolvedValue(new Response(JSON.stringify(fakeData)))
    vi.stubGlobal('fetch', fakeFetch)

    const result = await listTransactions()

    expect(result).toEqual(fakeData)
    expect(fakeFetch.mock.calls[0][0]).toBe('http://localhost:3000/api/transactions')
  })

  it('createTransaction envoie un POST avec la transaction', async () => {
    const fakeFetch = vi.fn().mockResolvedValue(new Response(JSON.stringify({ ID: '1' }), { status: 201 }))
    vi.stubGlobal('fetch', fakeFetch)

    await createTransaction({ description: 'Courses', amount: 1200, type: 'expense', date: '2026-10-29T12:00:00.000Z' })

    const options = fakeFetch.mock.calls[0][1]
    expect(options.method).toBe('POST')
    expect(options.body).toBe(
      '{"description":"Courses","amount":1200,"type":"expense","date":"2026-10-29T12:00:00.000Z"}',
    )
  })

  it('deleteTransaction envoie un DELETE', async () => {
    const fakeFetch = vi.fn().mockResolvedValue(new Response(null, { status: 200 }))
    vi.stubGlobal('fetch', fakeFetch)

    await deleteTransaction(VALID_ID)

    expect(fakeFetch.mock.calls[0][0]).toBe(`http://localhost:3000/api/transactions/${VALID_ID}`)
    expect(fakeFetch.mock.calls[0][1].method).toBe('DELETE')
  })

  it('renvoie une erreur si l api repond 404', async () => {
    const body = JSON.stringify({ statusCode: 404, message: 'Transaction not found' })
    vi.stubGlobal('fetch', vi.fn().mockResolvedValue(new Response(body, { status: 404 })))

    await expect(deleteTransaction(VALID_ID)).rejects.toThrow('Transaction not found')
  })

  it('refuse un identifiant invalide sans appeler l api', async () => {
    const fakeFetch = vi.fn()
    vi.stubGlobal('fetch', fakeFetch)

    for (const id of ['123', '../admin', 'https://evil.example', `${VALID_ID}?x=1`]) {
      expect(() => transactionPath(id)).toThrow('Identifiant de transaction invalide')
    }
    await expect(deleteTransaction('../admin')).rejects.toThrow('Identifiant de transaction invalide')
    expect(fakeFetch).not.toHaveBeenCalled()
  })
})
