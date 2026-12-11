// Jeu de données de démonstration, chargé au premier démarrage du conteneur Mongo.
const moneytalks = db.getSiblingDB('moneytalks')
const now = new Date()
const tx = (description, amount, type, day, isRecurring) => {
  const _id = new ObjectId()
  return {
    _id,
    id: _id.toHexString(),
    userId: 'demo-user',
    amount,
    type,
    date: new Date(Date.UTC(now.getUTCFullYear(), now.getUTCMonth(), day, 12)),
    description,
    isRecurring,
    createdAt: now,
    updatedAt: now,
  }
}
moneytalks.transactions.insertMany([
  tx('Salaire', 250000, 'income', 1, true),
  tx('Loyer', 85000, 'expense', 3, true),
  tx('Forfait mobile', 1599, 'expense', 5, true),
  tx('Courses', 6420, 'expense', 8, false),
  tx('Restaurant', 4250, 'expense', 10, false),
])
moneytalks.transactions.createIndex({ id: 1 }, { unique: true })
