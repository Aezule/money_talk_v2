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
│   ├── auth/               comptes, sessions (cookie HttpOnly), RequireAuth
│   ├── transactions/       handler HTTP + Store (Mongo / mémoire pour les tests)
│   └── middleware/         CORS, en-têtes de sécurité, contrôle d'origine, garde CSRF, limite de taille
├── money_talk_front/       front React : connexion/inscription, liste, ajout, suppression, solde
├── docker/mongo-init/      index Mongo créés au premier démarrage de Docker Compose
├── docker-compose.yml      stack locale complète (front + API + Mongo)
├── render.yaml             déploiement Render (Blueprint)
└── .github/workflows/ci.yml
```

Le front appelle toujours `/api/*` sur sa propre origine. Render (en production) ou Nginx (en Docker) relaie ces appels vers l'API. Il n'y a donc pas d'appel cross-origin depuis le navigateur, et le cookie de session reste first-party.

Chaque utilisateur crée son compte depuis l'écran « Créer un compte » et ne voit que ses propres transactions.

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

| Sujet | Mesure |
|---|---|
| **Authentification** | Comptes e-mail + mot de passe : bcrypt (coût 12), 8 à 72 caractères. Même message et même temps de réponse que l'e-mail existe ou non. Blocage 15 min après 5 échecs. |
| **Session / cookie** | Jeton aléatoire de 256 bits dans le cookie `mt_session`, `HttpOnly` (illisible en JavaScript), `Secure`, `SameSite=Strict`, 7 jours. Seule son empreinte SHA-256 est stockée en base, avec expiration TTL. Nouveau jeton à chaque connexion (pas de fixation), session supprimée côté serveur à la déconnexion. |
| **Autorisation** | Toutes les routes `/transactions` et `/auth/me` exigent une session. Chaque requête est filtrée par l'utilisateur connecté : la transaction d'un autre renvoie 404 (pas d'IDOR). |
| **SOP / CORS** | Le front et l'API sont servis sur la même origine via `/api`. Le CORS est en liste blanche, sans joker et sans `Access-Control-Allow-Credentials` : une page d'un autre site ne peut ni lire les réponses ni utiliser la session. |
| **CSRF** | Le cookie `SameSite=Strict` n'est jamais envoyé depuis un autre site. Les écritures exigent `Content-Type: application/json` (sinon 415), donc un preflight CORS en cross-origin. Le contrôle `Origin` / `Sec-Fetch-Site` renvoie 403 sur toute écriture venant d'une origine non autorisée. |
| **XSS** | React échappe tout contenu (y compris nom et prénom), sans `dangerouslySetInnerHTML`. CSP stricte sans `unsafe-inline` sur le front, `default-src 'none'` sur l'API. Le jeton de session est inaccessible au JavaScript. Les identifiants sont validés avant d'être placés dans une URL. |
| **Headers** | `nosniff`, `X-Frame-Options: DENY` et `frame-ancestors 'none'` (anti-clickjacking), `Referrer-Policy`, `Permissions-Policy`, HSTS, `Cache-Control: no-store` sur l'API. |
| **Divers** | Corps de requête limités à 1 Mo. Erreurs internes jamais détaillées. Images Docker non-root (`distroless`, `nginx-unprivileged`). Secrets et CVE contrôlés en CI. |


### Tests de sécurité

| Niveau | Où | Ce qui est vérifié |
|---|---|---|
| API, bout en bout | `money_talk_api_go/security_test.go` | Toutes les routes non publiques exigent une session, IDOR, mass assignment, cookie durci, révocation à la déconnexion, rotation du jeton, jeton falsifié, énumération de comptes, bruteforce, CSRF (Origin, Sec-Fetch-Site, formulaires), CORS, injection NoSQL, XSS stockée, en-têtes, taille des corps. |
| Front | `money_talk_front/tests/security/` (`npm run test:security`) | Payloads XSS rendus en texte, interdiction statique de `dangerouslySetInnerHTML`, `innerHTML`, `eval`, `localStorage`, `document.cookie`…, CSP et en-têtes identiques entre `render.yaml` et `nginx.conf`. |
| E2E | `money_talk_front/tests/e2e/auth.spec.ts` | Cookie `HttpOnly` et `SameSite=Strict`, absent de `document.cookie`. |
| DAST | CI, job Docker · Compose | OWASP ZAP : scan passif du front et scan actif de l'API à partir du contrat. Les règles critiques (`.zap/rules.tsv`) bloquent la CI. Rapports en artefact `zap-reports`. |
## Contribuer

- Une branche par sujet, avec une PR vers `main` et une CI verte.
- Les commits suivent [Conventional Commits](https://www.conventionalcommits.org/), contrôlés par commitlint via Husky. Le hook pre-commit lance le lint et Prettier.
- Toute évolution d'API commence par `openapi.yaml`. Voir [AGENTS.md](AGENTS.md) pour le déroulé détaillé.
