import type { Transaction } from '../api/transactions'

export function toCents(input: string): number | null {
  const trimmed = input.trim().replace(',', '.')
  if (!trimmed) return null
  const n = Number(trimmed)
  if (!Number.isFinite(n) || n <= 0) return null
  return Math.round(n * 100)
}

const eur = new Intl.NumberFormat('fr-FR', { style: 'currency', currency: 'EUR' })

export const formatCents = (cents: number) => eur.format(cents / 100)

type Signed = Pick<Transaction, 'amount' | 'type'>

export const signedAmount = (t: Signed) => (t.type === 'expense' ? -t.amount : t.amount)

export const balance = (ts: Signed[]) => ts.reduce((sum, t) => sum + signedAmount(t), 0)
