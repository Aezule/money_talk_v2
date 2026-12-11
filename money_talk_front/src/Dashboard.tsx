import { useEffect, useState } from 'react'
import { isUnauthorized } from './api/http'
import {
  createTransaction,
  deleteTransaction,
  listTransactions,
  type Transaction,
  type TransactionInput,
} from './api/transactions'
import { TransactionForm } from './components/TransactionForm'
import { TransactionList } from './components/TransactionList'
import { balance, formatCents } from './lib/money'

const message = (e: unknown) => (e instanceof Error ? e.message : String(e))

type Props = { onUnauthorized: () => void }

export function Dashboard({ onUnauthorized }: Readonly<Props>) {
  const [items, setItems] = useState<Transaction[]>([])
  const [loading, setLoading] = useState(true)
  const [error, setError] = useState<string | null>(null)

  // Session expirée ou révoquée pendant l'utilisation : retour à l'écran de connexion.
  function fail(e: unknown) {
    if (isUnauthorized(e)) onUnauthorized()
    else setError(message(e))
  }

  useEffect(() => {
    listTransactions()
      .then(setItems)
      .catch(fail)
      .finally(() => setLoading(false))
    // eslint-disable-next-line react-hooks/exhaustive-deps -- chargement initial uniquement
  }, [])

  async function handleCreate(input: TransactionInput) {
    try {
      const created = await createTransaction(input)
      setItems((prev) => [created, ...prev])
      setError(null)
      return true
    } catch (e) {
      fail(e)
      return false
    }
  }

  async function handleDelete(id: string) {
    try {
      await deleteTransaction(id)
      setItems((prev) => prev.filter((t) => t.ID !== id))
      setError(null)
    } catch (e) {
      fail(e)
    }
  }

  return (
    <>
      <p>
        Solde : <strong data-testid="balance">{formatCents(balance(items))}</strong>
      </p>
      <TransactionForm onSubmit={handleCreate} />
      {error && (
        <p role="alert" className="error">
          Erreur : {error}
        </p>
      )}
      {loading ? <p>Chargement…</p> : <TransactionList items={items} onDelete={handleDelete} />}
    </>
  )
}
