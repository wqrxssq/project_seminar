import type { ApartmentRole } from '@/api/generated/models';

export function apartmentRoleKey(
  role: ApartmentRole,
): 'apartments.roles.tenant' | 'apartments.roles.landlord' | 'apartments.roles.resident' {
  switch (role) {
    case 'tenant':
      return 'apartments.roles.tenant';
    case 'landlord':
      return 'apartments.roles.landlord';
    case 'resident':
      return 'apartments.roles.resident';
  }
}

export function apartmentOwnerKey(
  role: ApartmentRole,
): 'apartments.owner.tenant' | 'apartments.owner.landlord' | 'apartments.owner.resident' {
  switch (role) {
    case 'tenant':
      return 'apartments.owner.tenant';
    case 'landlord':
      return 'apartments.owner.landlord';
    case 'resident':
      return 'apartments.owner.resident';
  }
}
