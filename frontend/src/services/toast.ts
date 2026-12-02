import { ApiError } from './api'

// showToast pops the Dashboard toast from anywhere in the app.
export function showToast(message: string, type: 'warning' | 'info' = 'warning') {
  window.dispatchEvent(new CustomEvent('velocity:toast', { detail: { message, type } }))
}

// refusalReason is YouTrack's own reason for refusing a change (a workflow rule,
// e.g. "Add a comment on ARD-1 ... no comment, no move."), or null for other errors.
export function refusalReason(err: unknown): string | null {
  return err instanceof ApiError && err.status === 422 ? err.message : null
}
