import type { Apartment, ApartmentMembersItem } from '@/api/generated/models';

// Mirrors payments TwoSides: a tenant and a landlord/resident side.
export function apartmentHasTwoSides(members: ApartmentMembersItem[] | undefined): boolean {
  const list = members ?? [];
  const hasTenant = list.some((member) => member.role === 'tenant');
  const hasLandlordSide = list.some(
    (member) => member.role === 'landlord' || member.role === 'resident',
  );
  return hasTenant && hasLandlordSide;
}

export function canSubmitPayment(members: ApartmentMembersItem[] | undefined): boolean {
  return !apartmentHasTwoSides(members);
}

export function canConfirmPayment(
  role: Apartment['role'],
  members: ApartmentMembersItem[] | undefined,
): boolean {
  return apartmentHasTwoSides(members) && (role === 'landlord' || role === 'resident');
}

// US-12: a tenant with a live landlord may record payment; the month stays open.
export function canAttemptTenantSubmit(
  role: Apartment['role'],
  members: ApartmentMembersItem[] | undefined,
): boolean {
  return apartmentHasTwoSides(members) && role === 'tenant';
}
