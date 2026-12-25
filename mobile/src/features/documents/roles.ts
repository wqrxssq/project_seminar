import type { Apartment } from '@/api/generated/models';

// FR-14: a landlord-side member deletes any apartment document.
export function canDeleteAnyDocument(role: Apartment['role']): boolean {
  return role === 'landlord' || role === 'resident';
}
