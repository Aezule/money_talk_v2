# money_talk_api_go

API REST de MoneyTalk en Go (Gin + MongoDB). Le contrat de référence est [`openapi.yaml`](openapi.yaml).

## Routes

| Méthode | Route | Description |
|---|---|---|
| POST | `/auth/register` | Création de compte + ouverture de session (public) |
| POST | `/auth/login` | Connexion : pose le cookie `mt_session` (public) |
| POST | `/auth/logout` | Déconnexion : supprime la session (public) |
| GET | `/auth/me` | Utilisateur connecté |
| GET | `/transactions` | Liste des transactions (plus récentes d'abord) |
| POST | `/transactions` | Création (`amount` en centimes, `type`, `date` obligatoires) |
| GET | `/transactions/recurring` | Transactions récurrentes |
| GET | `/transactions/{id}` | Détail |
| PUT | `/transactions/{id}` | Mise à jour |
| DELETE | `/transactions/{id}` | Suppression |

Toutes les routes `/transactions` exigent une session et ne portent que sur les transactions de l'utilisateur connecté. Documentation interactive : `/docs`, contrat brut : `/openapi.yaml`.

Les erreurs suivent le schéma `Error` du contrat : `{"statusCode": 404, "message": "transaction not found"}`.

## Configuration

| Variable | Défaut | Rôle |
|---|---|---|
| `PORT` | `8080` | Port d'écoute |
| `MONGODB_URI` | `mongodb://[::1]:27017` | Connexion MongoDB (base `moneytalks`) |
| `CORS_ALLOWED_ORIGINS` | `http://localhost:5173` | Origines autorisées (CORS et contrôle d'origine des écritures), séparées par des virgules |

## Lancer

```sh
go run .
```

Mock du contrat sans backend : `npx prism mock openapi.yaml -p 4010`.

## Tests

```sh
go test ./...                                          # unitaires (handler testé avec un store en mémoire)
MONGODB_URI=mongodb://localhost:27017 go test ./...    # + intégration du store MongoDB
```

Les tests d'intégration Mongo sont ignorés si `MONGODB_URI` n'est pas défini ; la CI les lance contre un service `mongo:8`.
