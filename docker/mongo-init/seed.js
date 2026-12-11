// Exécuté au premier démarrage du conteneur Mongo : index des transactions.
// Les comptes se créent depuis l'application (écran « Créer un compte ») ; l'API crée elle-même
// les index des collections users et sessions au démarrage.
const moneytalks = db.getSiblingDB('moneytalks')
moneytalks.transactions.createIndex({ id: 1 }, { unique: true })
moneytalks.transactions.createIndex({ userId: 1, date: -1 })
