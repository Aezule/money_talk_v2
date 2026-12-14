import { readFileSync } from 'node:fs'
import { join } from 'node:path'
import { parse } from 'yaml'
import { describe, expect, it } from 'vitest'

// Les en-têtes de sécurité du front sont déclarés deux fois : render.yaml (production) et
// nginx.conf (Docker). Ces tests vérifient qu'ils restent stricts et identiques.

const root = join(__dirname, '..', '..')
const read = (path: string) => readFileSync(join(root, path), 'utf8')

type Header = { path: string; name: string; value: string }
const render = parse(read('../render.yaml')) as { services: { name: string; headers?: Header[] }[] }
const renderHeaders = Object.fromEntries(
  (render.services.find((s) => s.name === 'money-talk-front')?.headers ?? []).map((h) => [h.name, h.value]),
)
const nginxHeaders = Object.fromEntries(
  [...read('nginx.conf').matchAll(/add_header\s+([\w-]+)\s+"([^"]+)"\s+always;/g)].map((m) => [m[1], m[2]]),
)

const directives = (csp: string) =>
  Object.fromEntries(
    csp
      .split(';')
      .map((d) => d.trim().split(/\s+/))
      .filter((parts) => parts[0])
      .map(([name, ...values]) => [name, values]),
  )

describe.each([
  ['render.yaml (production)', renderHeaders],
  ['nginx.conf (Docker)', nginxHeaders],
])('en-têtes de sécurité de %s', (_source, headers) => {
  const csp = directives(headers['Content-Security-Policy'] ?? '')

  it('déclare une CSP', () => {
    expect(headers['Content-Security-Policy']).toBeTruthy()
  })

  it('interdit le code inline et eval (XSS)', () => {
    const all = Object.values(csp).flat()
    expect(all).not.toContain("'unsafe-inline'")
    expect(all).not.toContain("'unsafe-eval'")
    expect(all).not.toContain('*')
    expect(csp['script-src']).toEqual(["'self'"])
  })

  it('restreint les sources par défaut, les plugins, la base et les formulaires', () => {
    expect(csp['default-src']).toEqual(["'self'"])
    expect(csp['object-src']).toEqual(["'none'"])
    expect(csp['base-uri']).toEqual(["'self'"])
    expect(csp['form-action']).toEqual(["'self'"])
    expect(csp['connect-src']).toEqual(["'self'"])
  })

  it('empêche l intégration dans une iframe (clickjacking)', () => {
    expect(csp['frame-ancestors']).toEqual(["'none'"])
    expect(headers['X-Frame-Options']).toBe('DENY')
  })

  it('pose les autres en-têtes de durcissement', () => {
    expect(headers['Referrer-Policy']).toBe('strict-origin-when-cross-origin')
    expect(headers['Permissions-Policy']).toContain('camera=()')
  })
})

describe('cohérence production / Docker', () => {
  it('la CSP est la même, à upgrade-insecure-requests près (HTTPS uniquement en production)', () => {
    const prod = directives(renderHeaders['Content-Security-Policy'])
    delete prod['upgrade-insecure-requests']
    expect(directives(nginxHeaders['Content-Security-Policy'])).toEqual(prod)
  })

  it('nginx force nosniff et masque sa version', () => {
    expect(nginxHeaders['X-Content-Type-Options']).toBe('nosniff')
    expect(read('nginx.conf')).toMatch(/server_tokens off;/)
  })

  it('index.html ne contient aucun script inline (compatible avec la CSP)', () => {
    const html = read('index.html')
    const scripts = [...html.matchAll(/<script\b([^>]*)>([\s\S]*?)<\/script>/g)]
    expect(scripts.length).toBeGreaterThan(0)
    for (const [, attributes, body] of scripts) {
      expect(attributes).toMatch(/\bsrc=/)
      expect(body.trim()).toBe('')
    }
    expect(html).not.toMatch(/\son\w+=/i)
  })
})
