import { ApiError, request } from './http'
import type { components } from './schema'

export { ApiError } from './http'

export type Transaction = components['schemas']['Transaction']
export type TransactionInput = components['schemas']['TransactionInput']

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
