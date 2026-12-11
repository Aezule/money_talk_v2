# money_talk_front

Front minimaliste (Vite + React + TS) pour l'API décrite dans `../money_talk_api_go/openapi.yaml`.

```sh
npm install
npm run mock:api
npm run dev
API_URL=http://localhost:8080 npm run dev
```

Les types de l'API sont générés depuis l'OpenAPI : `npm run gen:api` (→ `src/api/schema.d.ts`).

## Authentification

Sans session, l'app affiche l'écran de connexion ou d'inscription. Une fois connecté, une barre affiche le nom et l'e-mail de l'utilisateur, avec un bouton de déconnexion.

La session est un cookie `HttpOnly` posé par l'API : le front ne le lit ni ne le stocke jamais. Une réponse 401 (session expirée) ramène à l'écran de connexion.

## Lint & commits

- `npm run lint` / `npm run lint:fix` (ESLint + typescript-eslint + react-hooks)
- `npm run format` / `npm run format:check` (Prettier, vérifié en CI)
- Husky (installé par `npm install`) :
  - `pre-commit` : lance `npm run lint` et `npm run format:check`
  - `commit-msg` : vérifie le format [Conventional Commits](https://www.conventionalcommits.org/) via commitlint, ex. `feat(front): ajout du formulaire`

## Tests

| Commande                   | Contenu                                                                                     |
| -------------------------- | ------------------------------------------------------------------------------------------- |
| `npm run test:unit`        | `tests/unit` – logique montants, client HTTP (fetch mocké), formulaire                      |
| `npm run test:integration` | `tests/integration` – `App` complète contre un backend MSW en mémoire                       |
| `npm run test:e2e`         | `tests/e2e` – Playwright + Vite + mock Prism (1re fois : `npx playwright install chromium`) |
| `npm test`                 | unit + intégration                                                                          |
