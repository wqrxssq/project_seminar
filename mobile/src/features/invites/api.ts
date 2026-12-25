import {
  acceptInvite,
  closeTenantSide,
  createInvite,
  getEntitlement,
  getInvite,
  removeMember,
  transferOwnership,
} from '@/api/generated';
import type {
  AcceptInviteResult,
  CreateInviteBodyKind,
  Entitlement,
  Invite,
  InvitePreview,
} from '@/api/generated/models';

export class InvitesRequestError extends Error {
  readonly status: number;
  readonly code: string | undefined;

  constructor(status: number, code?: string) {
    super(`invites request failed: ${status}`);
    this.name = 'InvitesRequestError';
    this.status = status;
    this.code = code;
  }
}

const inviteCodePattern = /^[A-Za-z0-9._~-]+$/;

export function parseInviteCode(value: string | string[] | undefined): string | null {
  const raw = Array.isArray(value) ? value[0] : value;
  if (typeof raw !== 'string') {
    return null;
  }
  const trimmed = raw.trim();
  if (trimmed.length === 0) {
    return null;
  }
  const fromDeepLink = trimmed.match(/(?:kvartirnik:\/\/invites\/|\/invites\/)([^/?#]+)/i);
  const code = fromDeepLink?.[1] ?? trimmed;
  if (!inviteCodePattern.test(code)) {
    return null;
  }
  return code;
}

function errorCode(data: unknown): string | undefined {
  if (typeof data !== 'object' || data === null || !('error' in data)) {
    return undefined;
  }
  const error = data.error;
  if (typeof error !== 'object' || error === null || !('code' in error)) {
    return undefined;
  }
  return typeof error.code === 'string' ? error.code : undefined;
}

export async function createApartmentInvite(
  apartmentId: string,
  kind: CreateInviteBodyKind,
): Promise<Invite> {
  const result = await createInvite(apartmentId, { kind });
  if (result.status !== 201) {
    throw new InvitesRequestError(result.status, errorCode(result.data));
  }
  return result.data;
}

export async function fetchInvitePreview(code: string): Promise<InvitePreview> {
  const result = await getInvite(code);
  if (result.status !== 200) {
    throw new InvitesRequestError(result.status, errorCode(result.data));
  }
  return result.data;
}

export async function acceptApartmentInvite(code: string): Promise<AcceptInviteResult> {
  const result = await acceptInvite(code);
  if (result.status !== 200) {
    throw new InvitesRequestError(result.status, errorCode(result.data));
  }
  return result.data;
}

export async function transferApartmentOwnership(
  apartmentId: string,
  userId: string,
): Promise<void> {
  const result = await transferOwnership(apartmentId, { user_id: userId });
  if (result.status !== 204) {
    throw new InvitesRequestError(result.status, errorCode(result.data));
  }
}

export async function removeApartmentMember(apartmentId: string, userId: string): Promise<void> {
  const result = await removeMember(apartmentId, userId);
  if (result.status !== 204) {
    throw new InvitesRequestError(result.status, errorCode(result.data));
  }
}

export async function closeApartmentTenantSide(apartmentId: string): Promise<void> {
  const result = await closeTenantSide(apartmentId);
  if (result.status !== 204) {
    throw new InvitesRequestError(result.status, errorCode(result.data));
  }
}

export async function fetchEntitlement(): Promise<Entitlement> {
  const result = await getEntitlement();
  if (result.status !== 200) {
    throw new InvitesRequestError(result.status, errorCode(result.data));
  }
  return result.data;
}

export function formatInviteExpiry(expiresAt: string): string {
  return new Intl.DateTimeFormat('ru-RU', {
    dateStyle: 'short',
    timeStyle: 'short',
  }).format(new Date(expiresAt));
}
