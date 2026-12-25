import type { Apartment, ApartmentMembersItem } from '@/api/generated/models';

// Mirrors metering CanSubmit (FR-10): tenant side while a tenant remains, else resident.
export function canSubmitReadings(
  role: Apartment['role'],
  members: ApartmentMembersItem[] | undefined,
): boolean {
  const list = members ?? [];
  const hasTenant = list.some((member) => member.role === 'tenant');
  const hasResident = list.some((member) => member.role === 'resident');
  if (hasTenant) {
    return role === 'tenant';
  }
  return hasResident && role === 'resident';
}
