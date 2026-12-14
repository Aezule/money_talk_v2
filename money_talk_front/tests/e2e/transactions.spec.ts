import { expect, test } from '@playwright/test'

// Le mock Prism applique la sécurité du contrat : sans cookie mt_session, les routes protégées
// répondent 401. Ces tests partent donc d'une session déjà ouverte.
test.beforeEach(async ({ context }) => {
  await context.addCookies([{ name: 'mt_session', value: 'e2e-session', url: 'http://localhost:5173' }])
})

test('la page affiche les transactions', async ({ page }) => {
  await page.goto('/')

  await expect(page.getByText('Salaire')).toBeVisible()
  await expect(page.getByText('Loyer')).toBeVisible()
  await expect(page.getByRole('listitem')).toHaveCount(5)
})

test('la page affiche l utilisateur connecté', async ({ page }) => {
  await page.goto('/')

  await expect(page.getByRole('banner', { name: 'Utilisateur connecté' })).toContainText('Alice Martin')
})

test('on peut ajouter une transaction', async ({ page }) => {
  await page.goto('/')
  await expect(page.getByRole('listitem')).toHaveCount(5)

  await page.getByLabel('Description').fill('Cinema')
  await page.getByLabel('Montant').fill('12')
  await page.getByText('Ajouter').click()

  await expect(page.getByRole('listitem')).toHaveCount(6)
})

test('on peut supprimer une transaction', async ({ page }) => {
  await page.goto('/')
  await expect(page.getByText('Loyer')).toBeVisible()

  await page.getByLabel('Supprimer Loyer').click()

  await expect(page.getByText('Loyer')).not.toBeVisible()
  await expect(page.getByRole('listitem')).toHaveCount(4)
})
