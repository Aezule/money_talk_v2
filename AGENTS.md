# AGENTS.md

Ce fichier donne le contexte de travail aux agents de code (et aux humains) qui interviennent sur ce dépôt. La présentation générale du projet est dans [README.md](README.md).

## Carte du dépôt

| Chemin | Rôle |
|---|---|
| `money_talk_api_go/openapi.yaml` | **Contrat de référence.** Toute évolution d'API commence ici. |
| `money_talk_api_go/router.go` | Configuration (`PORT`, `CORS_ALLOWED_ORIGINS`) et assemblage des middlewares et routes. |
| `money_talk_api_go/server.go` | Point d'entrée `main()` uniquement, exclu de la couverture. |
| `money_talk_api_go/docs.go` | `/openapi.yaml` (embarqué) et Swagger UI sur `/docs`. |
| `money_talk_api_go/auth/` | Comptes et sessions : `/auth/*`, `RequireAuth`, `UserID(c)`, limiteur de connexion. |
| `money_talk_api_go/transactions/` | `Handler` HTTP, interface `Store` (toujours filtrée par utilisateur), `MongoStore`. |
| `money_talk_api_go/middleware/` | CORS, en-têtes de sécurité, `CheckOrigin`, `RequireJSON`, `LimitBody`. |
| `money_talk_api_go/domain/` | Modèles (`Transaction`, `TransactionInput` + validation, `User`, `Session`). |
| `money_talk_front/src/api/` | Client HTTP (`http.ts`), `auth.ts`, `transactions.ts`. `schema.d.ts` est **généré** : ne jamais l'éditer à la main. |
| `money_talk_front/src/App.tsx` | Garde d'authentification : `AuthForm` sans session, sinon `UserBar` et `Dashboard`. |
| `money_talk_front/tests/` | `unit/`, `integration/` (MSW), `e2e/` (Playwright + Prism). |
| `.github/workflows/ci.yml` | Pipeline : sécurité, puis lint/test front et API, puis Sonar, builds et Docker. |
| `render.yaml` | Déploiement Render, avec les en-têtes de sécurité du front. |

## Commandes

```sh
# Front (dans money_talk_front)
npm ci
npm run lint && npm run format:check
npx tsc --noEmit
npm test                  # unit + intégration
npm run test:coverage
npm run test:e2e          # nécessite `npx playwright install chromium`
npm run gen:api           # régénère src/api/schema.d.ts depuis openapi.yaml

# API (dans money_talk_api_go)
gofmt -l . && go vet ./...
go test ./...                                          # unitaires
MONGODB_URI=mongodb://localhost:27017 go test ./...    # + intégration Mongo

# Stack complète
docker compose up --build
```

## Faire évoluer l'API (contract first)

1. Modifier `openapi.yaml` : chemins, schémas, codes d'erreur, exemples. Les ids des exemples font 24 caractères hexadécimaux, car Prism valide le `pattern`.
2. `npm run gen:api` dans le front, puis adapter le code et les tests TypeScript.
3. Implémenter dans `transactions/` :
   - les routes dans `Handler.Register` ;
   - la persistance derrière l'interface `Store` ;
   - les tests unitaires avec `memoryStore` ;
   - les tests d'intégration dans `mongo_store_test.go`.
4. Mettre à jour la liste des routes attendues dans `router_test.go`.
5. Toute nouvelle route métier se monte sur le groupe `protected` (derrière `RequireAuth`) et filtre ses données par `auth.UserID(c)`. Seules les routes de connexion et la documentation sont publiques.

## Règles à respecter

- **Format des erreurs** : `{"statusCode": <code>, "message": "..."}` (schéma `Error`). Ne jamais exposer le détail d'une erreur interne (500 → `internal error`).
- **Identifiants** : la clé publique est le champ `id` (24 caractères hexadécimaux), exposé en JSON sous la forme `ID`. L'`_id` Mongo n'est jamais exposé.
- **Montants** : entiers en centimes, strictement positifs.
- **Écritures** : en `application/json` obligatoirement (le middleware renvoie 415 sinon), et depuis une origine autorisée (403 sinon).
- **À ne jamais affaiblir** :
  - CORS : pas de `*`, pas de `Allow-Credentials` ;
  - CSP : pas de `unsafe-inline` sur le front ;
  - cookie de session : toujours `HttpOnly`, `Secure` et `SameSite=Strict`.
- **Données sensibles** :
  - ne jamais stocker de jeton ni de donnée de session dans `localStorage` ou `sessionStorage` ;
  - ne jamais renvoyer `passwordHash` ;
  - mots de passe : bcrypt uniquement.
- **Front** :
  - aucun `dangerouslySetInnerHTML` ;
  - les appels passent par `request()` dans `src/api/transactions.ts` ;
  - un id issu d'une réponse est validé (`transactionPath`) avant d'être mis dans une URL.
- **Go** :
  - code passé à `gofmt` ;
  - aucun `log.Fatal` ni `panic` dans les handlers ;
  - la configuration est lue via des fonctions testées (`envOr`).
- **Couverture** : le quality gate SonarCloud exige 80 % sur le code nouveau. Tout nouveau code doit donc arriver avec ses tests.
- **Secrets** : aucun dans le dépôt (Gitleaks bloque la CI). `MONGODB_URI` de production n'est configurée que sur Render.
- **Dépendances** : une CVE High ou Critical bloque la CI. Pour la corriger, mettre à jour la dépendance. Ne l'ignorer dans `osv-scanner.toml` qu'avec une justification et une date d'expiration.

## Git

- Une branche par sujet et une PR vers `main`. Il ne faut jamais pousser directement sur `main`.
- Les commits suivent [Conventional Commits](https://www.conventionalcommits.org/) : sujet en minuscules, lignes du corps de 100 caractères maximum (commitlint).
- Le hook pre-commit (Husky) lance `npm run lint` et `npm run format:check`.
