// Invite code stays in memory between the deep link and sign-in so it never
// has to survive a redirect through the URL of the login screens.
let pendingInvite: string | null = null;

export function setPendingInvite(code: string): void {
  pendingInvite = code;
}

export function getPendingInvite(): string | null {
  return pendingInvite;
}

export function takePendingInvite(): string | null {
  const code = pendingInvite;
  pendingInvite = null;
  return code;
}

export function clearPendingInvite(): void {
  pendingInvite = null;
}
