import { isUnauthorized, request } from './http'
import type { components } from './schema'

export type User = components['schemas']['User']
export type LoginInput = components['schemas']['LoginInput']
export type RegisterInput = components['schemas']['RegisterInput']

/** Utilisateur de la session courante, ou null si personne n'est connecté. */
export async function getCurrentUser(): Promise<User | null> {
  try {
    return await request<User>('/auth/me')
  } catch (e) {
    if (isUnauthorized(e)) return null
    throw e
  }
}

export const login = (input: LoginInput) =>
  request<User>('/auth/login', { method: 'POST', body: JSON.stringify(input) })

export const register = (input: RegisterInput) =>
  request<User>('/auth/register', { method: 'POST', body: JSON.stringify(input) })

export const logout = () => request<void>('/auth/logout', { method: 'POST' })
