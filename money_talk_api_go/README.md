# money_talk_api_go

API REST de MoneyTalk en Go (Gin + MongoDB). Le contrat de référence est [`openapi.yaml`](openapi.yaml).

## Routes

| Méthode | Route | Description |
|---|---|---|
| GET | `/transactions` | Liste des transactions (plus récentes d'abord) |
| POST | `/transactions` | Création (`amount` en centimes, `type`, `date` obligatoires) |
| GET | `/transactions/recurring` | Transactions récurrentes |
| GET | `/transactions/{id}` | Détail |
| PUT | `/transactions/{id}` | Mise à jour |
| DELETE | `/transactions/{id}` | Suppression |

Les erreurs suivent le schéma `Error` du contrat : `{"statusCode": 404, "message": "transaction not found"}`.

## Configuration

| Variable | Défaut | Rôle |
|---|---|---|
| `PORT` | `8080` | Port d'écoute |
| `MONGODB_URI` | `mongodb://[::1]:27017` | Connexion MongoDB (base `moneytalks`) |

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
