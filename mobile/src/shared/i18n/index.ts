// Hermes lacks Intl.PluralRules; without it i18next only knows _one and _other.
import 'intl-pluralrules';

import { createInstance } from 'i18next';
import { initReactI18next } from 'react-i18next';

import ru from './ru.json';

export const resources = { ru: { translation: ru } } as const;

export const i18n = createInstance();

// The product is Russian-only, so the device locale is not consulted.
void i18n.use(initReactI18next).init({
  lng: 'ru',
  fallbackLng: 'ru',
  resources,
  initAsync: false,
  interpolation: { escapeValue: false },
});
