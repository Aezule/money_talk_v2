export class ApiError extends Error {
  constructor(
    public status: number,
    message: string,
  ) {
    super(message)
  }
}

const baseUrl = () => `${window.location.origin}/api`

// Toutes les requêtes partent vers la même origine (/api, relayé vers l'API) : le cookie de
// session HttpOnly est joint automatiquement par le navigateur, sans jamais être lu en JavaScript.
export async function request<T>(path: string, init?: RequestInit): Promise<T> {
  const res = await fetch(baseUrl() + path, {
    ...init,
    credentials: 'same-origin',
    headers: { 'Content-Type': 'application/json', ...init?.headers },
  })
  const text = await res.text()
  const body = text ? JSON.parse(text) : undefined
  if (!res.ok) throw new ApiError(res.status, body?.message ?? `HTTP ${res.status}`)
  return body as T
}

export const isUnauthorized = (e: unknown) => e instanceof ApiError && e.status === 401
