import { readdirSync, readFileSync } from 'node:fs'
import { join, relative } from 'node:path'
import { describe, expect, it } from 'vitest'

// Garde-fous statiques : ces motifs ouvrent la porte au XSS ou exposent des secrets au
// JavaScript. Un ajout accidentel dans src/ fait échouer la CI.

const root = join(__dirname, '..', '..')
const srcDir = join(root, 'src')

function sourceFiles(dir: string): string[] {
  return readdirSync(dir, { withFileTypes: true }).flatMap((entry) => {
    const path = join(dir, entry.name)
    if (entry.isDirectory()) return sourceFiles(path)
    return /\.(ts|tsx)$/.test(entry.name) && !entry.name.endsWith('.d.ts') ? [path] : []
  })
}

const files = sourceFiles(srcDir).map((path) => ({
  path: relative(root, path),
  code: readFileSync(path, 'utf8'),
}))

const forbidden: [string, RegExp, string][] = [
  ['dangerouslySetInnerHTML', /dangerouslySetInnerHTML/, 'injection de HTML brut (XSS)'],
  ['innerHTML / outerHTML', /\.(inner|outer)HTML\s*=/, 'injection de HTML brut (XSS)'],
  ['insertAdjacentHTML', /insertAdjacentHTML/, 'injection de HTML brut (XSS)'],
  ['document.write', /document\.write/, 'injection de HTML brut (XSS)'],
  ['eval / new Function', /\beval\s*\(|new\s+Function\s*\(/, 'exécution de code arbitraire'],
  ['setTimeout(string)', /set(Timeout|Interval)\s*\(\s*['"`]/, 'exécution de code arbitraire'],
  ['javascript: URL', /javascript:/i, 'exécution de code via une URL'],
  ['localStorage / sessionStorage', /\b(localStorage|sessionStorage)\b/, 'stockage lisible par un XSS'],
  ['document.cookie', /document\.cookie/, 'la session doit rester HttpOnly'],
  ['en-tête Authorization', /Authorization/, 'aucun jeton ne doit transiter par le JavaScript'],
  ['target=_blank', /target=["']_blank["']/, 'tabnabbing sans rel="noopener"'],
]

describe('analyse statique des sources du front', () => {
  it('trouve bien des fichiers à analyser', () => {
    expect(files.length).toBeGreaterThan(5)
  })

  it.each(forbidden)('aucun usage de %s (%s)', (_name, pattern) => {
    const offenders = files.filter((f) => pattern.test(f.code)).map((f) => f.path)
    expect(offenders).toEqual([])
  })

  it('tous les appels réseau passent par le client HTTP central', () => {
    const offenders = files.filter((f) => /\bfetch\s*\(/.test(f.code) && !f.path.endsWith('http.ts')).map((f) => f.path)
    expect(offenders).toEqual([])
  })

  it('le client HTTP reste sur la même origine', () => {
    const http = files.find((f) => f.path.endsWith('http.ts'))!.code
    expect(http).toContain("credentials: 'same-origin'")
    expect(http).toContain('window.location.origin')
    expect(http).not.toMatch(/credentials:\s*'include'/)
  })
})
