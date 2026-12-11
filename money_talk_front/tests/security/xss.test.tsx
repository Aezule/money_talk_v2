import { render, screen } from '@testing-library/react'
import { describe, expect, it, vi } from 'vitest'
import { TransactionList } from '../../src/components/TransactionList'
import { UserBar } from '../../src/components/UserBar'

// Vecteurs XSS classiques : venant de l'API (donc potentiellement d'un autre utilisateur ou
// d'une base compromise), ils doivent toujours s'afficher comme du texte inerte.
const payloads = [
  '<script>window.__xss = 1</script>',
  '<img src=x onerror="window.__xss = 1">',
  '<svg/onload=window.__xss=1>',
  '"><iframe src="javascript:window.__xss=1"></iframe>',
  '<a href="javascript:window.__xss=1">clic</a>',
  '{{constructor.constructor("window.__xss=1")()}}',
]

const injectedElements = 'script, img, svg, iframe, a, object, embed'
const xssFired = () => (window as { __xss?: number }).__xss

describe.each(payloads)('payload %s', (payload) => {
  it('reste du texte dans la liste des transactions', () => {
    const { container } = render(
      <TransactionList
        items={[
          { ID: '6b0019506723ec33747c6201', description: payload, amount: 100, type: 'expense', date: '2026-10-29' },
        ]}
        onDelete={vi.fn()}
      />,
    )

    expect(screen.getByText(payload)).toBeInTheDocument()
    expect(container.querySelector(injectedElements)).toBeNull()
    expect(xssFired()).toBeUndefined()
  })

  it('reste du texte dans la barre utilisateur', () => {
    const { container } = render(
      <UserBar
        user={{ id: '1', email: `${payload}@example.com`, firstName: payload, lastName: 'X' }}
        onLogout={vi.fn()}
      />,
    )

    expect(screen.getByText(`${payload} X`)).toBeInTheDocument()
    expect(container.querySelector(injectedElements)).toBeNull()
    expect(xssFired()).toBeUndefined()
  })
})
