// Phone stays in memory between sign-in screens so it never lands in the URL.
let pendingPhone: string | null = null;

export function setPendingPhone(phone: string): void {
  pendingPhone = phone;
}

export function getPendingPhone(): string | null {
  return pendingPhone;
}

export function clearPendingPhone(): void {
  pendingPhone = null;
}
