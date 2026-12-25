// https://docs.expo.dev/guides/using-eslint/
const { defineConfig } = require('eslint/config');
const expoConfig = require('eslint-config-expo/flat');
const prettierConfig = require('eslint-config-prettier/flat');

module.exports = defineConfig([
  expoConfig,
  prettierConfig,
  {
    ignores: ['dist/*', 'coverage/*', 'src/api/generated/**'],
  },
  {
    files: ['**/*.{ts,tsx}'],
    rules: { '@typescript-eslint/no-explicit-any': 'error' },
  },
  {
    rules: {
      'no-restricted-syntax': [
        'error',
        {
          selector: 'Literal[value=/^#[0-9a-fA-F]{3,8}$/]',
          message: 'Use colors from src/shared/theme/tokens.ts.',
        },
        {
          selector: 'TemplateElement[value.raw=/^#[0-9a-fA-F]{3,8}$/]',
          message: 'Use colors from src/shared/theme/tokens.ts.',
        },
      ],
    },
  },
  {
    files: ['src/**/*.tsx'],
    ignores: ['**/__tests__/**'],
    rules: {
      // UI text goes through i18n (src/shared/i18n/ru.json).
      'react/jsx-no-literals': 'error',
    },
  },
  {
    files: ['src/shared/theme/tokens.ts'],
    rules: { 'no-restricted-syntax': 'off' },
  },
]);
