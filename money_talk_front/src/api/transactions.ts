import type { components } from './schema'

export type Transaction = components['schemas']['Transaction']
export type TransactionInput = components['schemas']['TransactionInput']

export class ApiError extends Error {
  constructor(
    public status: number,
    message: string,
  ) {
    super(message)
  }
}

const baseUrl = () => `${window.location.origin}/api`

async function request<T>(path: string, init?: RequestInit): Promise<T> {
  const res = await fetch(baseUrl() + path, {
    ...init,
    headers: { 'Content-Type': 'application/json', ...init?.headers },
  })
  const text = await res.text()
  const body = text ? JSON.parse(text) : undefined
  if (!res.ok) throw new ApiError(res.status, body?.message ?? `HTTP ${res.status}`)
  return body as T
}

export const listTransactions = () => request<Transaction[]>('/transactions')

export const createTransaction = (input: TransactionInput) =>
  request<Transaction>('/transactions', { method: 'POST', body: JSON.stringify(input) })

// Identifiant attendu par l'API (contrat OpenAPI) : 24 caractères hexadécimaux.
const TRANSACTION_ID = /^[0-9a-f]{24}$/

export function transactionPath(id: string): string {
  if (!TRANSACTION_ID.test(id)) throw new ApiError(400, 'Identifiant de transaction invalide')
  return `/transactions/${id}`
}

export const deleteTransaction = async (id: string) => request<void>(transactionPath(id), { method: 'DELETE' })
