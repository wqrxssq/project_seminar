import { i18n } from '@/shared/i18n';

describe('russian plurals', () => {
  it.each([
    [1, '1 квартира'],
    [2, '2 квартиры'],
    [5, '5 квартир'],
    [11, '11 квартир'],
    [21, '21 квартира'],
    [22, '22 квартиры'],
    [25, '25 квартир'],
    [1.5, '1.5 квартиры'],
  ])('%p -> %p', (count, expected) => {
    expect(i18n.t('apartment.count', { count })).toBe(expected);
  });
});
