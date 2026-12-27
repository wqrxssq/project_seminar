import type { Apartment, ApartmentMembersItem } from '@/api/generated/models';

export function callerMember(
  apartment: Apartment,
  userId: string | null,
): ApartmentMembersItem | undefined {
  const members = apartment.members ?? [];
  if (userId) {
    return members.find((member) => member.user_id === userId);
  }
  const sameSide = members.filter((member) => member.role === apartment.role);
  // Test tokens are not JWTs. A single occupant of the caller's role is the caller.
  return sameSide.length === 1 ? sameSide[0] : undefined;
}

export function callerIsOwner(apartment: Apartment, userId: string | null): boolean {
  return callerMember(apartment, userId)?.owner === true;
}

export function sameSideCoMembers(
  apartment: Apartment,
  userId: string | null,
): ApartmentMembersItem[] {
  const me = callerMember(apartment, userId);
  return (apartment.members ?? []).filter(
    (member) => member.role === apartment.role && member.user_id !== me?.user_id,
  );
}

export function hasTenantSide(apartment: Apartment): boolean {
  return (apartment.members ?? []).some((member) => member.role === 'tenant');
}

export function canCloseTenantSide(apartment: Apartment, userId: string | null): boolean {
  return (
    apartment.role === 'landlord' && callerIsOwner(apartment, userId) && hasTenantSide(apartment)
  );
}

export function shortUserId(userId: string): string {
  return userId.slice(-4);
}
