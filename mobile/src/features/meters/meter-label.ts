import type { Meter, MeterKind } from '@/api/generated/models';

export function meterKindKey(
  kind: MeterKind,
):
  | 'meters.kinds.electricity'
  | 'meters.kinds.cold_water'
  | 'meters.kinds.hot_water'
  | 'meters.kinds.gas'
  | 'meters.kinds.custom' {
  switch (kind) {
    case 'electricity':
      return 'meters.kinds.electricity';
    case 'cold_water':
      return 'meters.kinds.cold_water';
    case 'hot_water':
      return 'meters.kinds.hot_water';
    case 'gas':
      return 'meters.kinds.gas';
    case 'custom':
      return 'meters.kinds.custom';
  }
}

export function meterTitle(meter: Meter, kindLabel: string): string {
  if (meter.kind === 'custom' && meter.name) {
    return meter.name;
  }
  return kindLabel;
}
