import { expect, test } from '@playwright/test'

// Parcours sans session : le mock Prism répond 401 tant que le cookie n'est pas posé, puis
// /auth/login pose le cookie HttpOnly (Set-Cookie du contrat).
test('sans session, la connexion ouvre le tableau de bord', async ({ page, context }) => {
  await page.goto('/')
  await expect(page.getByRole('heading', { name: 'Connexion' })).toBeVisible()
  await expect(page.getByText('Salaire')).toHaveCount(0)

  await page.getByLabel('E-mail').fill('alice@example.com')
  await page.getByLabel('Mot de passe').fill('azertyuiop')
  await page.getByRole('button', { name: 'Se connecter' }).click()

  await expect(page.getByRole('banner', { name: 'Utilisateur connecté' })).toContainText('Alice Martin')
  await expect(page.getByText('Salaire')).toBeVisible()

  const session = (await context.cookies()).find((c) => c.name === 'mt_session')
  expect(session?.httpOnly).toBe(true)
  expect(session?.sameSite).toBe('Strict')
  expect(await page.evaluate(() => document.cookie)).not.toContain('mt_session')
})
