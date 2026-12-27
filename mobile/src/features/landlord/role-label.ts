import type { LandlordApartmentRole } from '@/api/generated/models';

export function landlordRoleKey(
  role: LandlordApartmentRole,
): 'apartments.roles.landlord' | 'apartments.roles.resident' {
  switch (role) {
    case 'landlord':
      return 'apartments.roles.landlord';
    case 'resident':
      return 'apartments.roles.resident';
  }
}
