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

  it('resolves few and many forms without a native Intl.PluralRules, as on Hermes', () => {
    const native = Intl.PluralRules;
    Reflect.deleteProperty(Intl, 'PluralRules');
    try {
      jest.isolateModules(() => {
        // eslint-disable-next-line @typescript-eslint/no-require-imports -- jest-expo does not transform import(), and isolateModules needs a fresh load.
        const isolated: typeof import('@/shared/i18n') = require('@/shared/i18n');
        expect(isolated.i18n.t('apartment.count', { count: 2 })).toBe('2 квартиры');
        expect(isolated.i18n.t('apartment.count', { count: 5 })).toBe('5 квартир');
      });
    } finally {
      Object.defineProperty(Intl, 'PluralRules', {
        value: native,
        writable: true,
        configurable: true,
      });
    }
  });
});
