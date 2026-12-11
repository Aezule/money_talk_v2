# money_talk_v2

MoneyTalk : suivi de dépenses et de revenus. Le projet est un monorepo :

- une API REST en Go (Gin + MongoDB) ;
- un front React (Vite + TypeScript) ;
- un contrat OpenAPI partagé entre les deux.

| | URL |
|---|---|
| Application | https://money-talk-front.onrender.com |
| API | https://money-talk-api.onrender.com/transactions |
| Documentation Swagger | https://money-talk-api.onrender.com/docs |
| Contrat OpenAPI | https://money-talk-api.onrender.com/openapi.yaml |

> Hébergement gratuit Render : le premier appel après une période d'inactivité prend environ 30 s.

## Architecture

```
.
├── money_talk_api_go/      API Go : routes /transactions, middlewares de sécurité, Swagger UI
│   ├── openapi.yaml        contrat de référence (source des types du front)
│   ├── transactions/       handler HTTP + Store (Mongo / mémoire pour les tests)
│   └── middleware/         CORS, en-têtes de sécurité, garde CSRF, limite de taille
├── money_talk_front/       front React : liste, ajout, suppression, solde
├── docker/mongo-init/      jeu de données de démo pour Docker Compose
├── docker-compose.yml      stack locale complète (front + API + Mongo)
├── render.yaml             déploiement Render (Blueprint)
└── .github/workflows/ci.yml
```

Le front appelle toujours `/api/*` sur sa propre origine. Render (en production) ou Nginx (en Docker) relaie ces appels vers l'API. Il n'y a donc pas d'appel cross-origin depuis le navigateur.

## Démarrer

### Avec Docker (recommandé)

```sh
docker compose up --build
```

- Front : http://localhost:8080
- Swagger : http://localhost:8081/docs

### Sans Docker

```sh
# API (il faut un MongoDB local, ou MONGODB_URI)
cd money_talk_api_go && go run .

# Front branché sur l'API Go
cd money_talk_front && npm install && API_URL=http://localhost:8080 npm run dev

# … ou sur un mock du contrat (Prism, sans backend)
cd money_talk_front && npm run mock:api & npm run dev
```

Les variables d'environnement de l'API (`PORT`, `MONGODB_URI`, `CORS_ALLOWED_ORIGINS`) sont décrites dans [money_talk_api_go/README.md](money_talk_api_go/README.md).

## Tests et qualité

| | API (Go) | Front (React) |
|---|---|---|
| Unitaires | handler avec un store en mémoire, middlewares, config | logique des montants, client HTTP, formulaire |
| Intégration | store contre un vrai MongoDB (`MONGODB_URI`) | `App` complète contre un backend MSW |
| E2E | — | Playwright + Vite + mock Prism du contrat |
| Lint | `go vet` | ESLint (typescript-eslint, react-hooks) |
| Format | `gofmt` | Prettier |
| Couverture | `go test -coverprofile` → SonarCloud | Vitest v8 → SonarCloud |

Le quality gate SonarCloud exige notamment 80 % de couverture sur le code nouveau.

## CI (GitHub Actions)

```
Gitleaks ─┐
CVE ──────┴─▶ Front · Lint ─▶ Front · Test ─┐
              │             └─▶ Front · E2E ─┤
              └ API · Lint ──▶ API · Test ───┴─▶ SonarCloud · Front · Build · API · Build · Docker · Compose
```

- **Gitleaks** recherche des secrets dans tout l'historique.
- **CVE** lance osv-scanner sur `package-lock.json` et `go.mod`. Les failles High et Critical (CVSS ≥ 7) bloquent la CI.
- **Docker · Compose** construit les images, démarre la stack, puis vérifie le front, `/api`, `/docs` et la CSP.
- Pour merger sur `main`, il faut que `API · Build`, `Front · Build` et `SonarCloud` soient verts. Render ne déploie que si les checks de `main` passent.

## Sécurité

- **CORS** : liste blanche d'origines, sans joker.
- **CSP stricte** sur le front (aucun `unsafe-inline`) et `default-src 'none'` sur l'API.
- **Headers de durcissement** : `nosniff`, `X-Frame-Options`, `Referrer-Policy`, HSTS.
- **CSRF** : les écritures exigent `Content-Type: application/json`, sinon 415.
- **XSS** : React échappe le contenu, il n'y a aucun `dangerouslySetInnerHTML`, et les identifiants sont validés avant d'être placés dans une URL.
- **Images Docker** non-root : `distroless` pour l'API, `nginx-unprivileged` pour le front.

## Contribuer

- Une branche par sujet, avec une PR vers `main` et une CI verte.
- Les commits suivent [Conventional Commits](https://www.conventionalcommits.org/), contrôlés par commitlint via Husky. Le hook pre-commit lance le lint et Prettier.
- Toute évolution d'API commence par `openapi.yaml`. Voir [AGENTS.md](AGENTS.md) pour le déroulé détaillé.
