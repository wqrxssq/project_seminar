import type { TextStyle } from 'react-native';

// Palette of one_pager/one-pager.html, so the app matches the product materials.
export const colors = {
  background: '#F4F1EA',
  surface: '#FFFCF8',
  text: '#1C2B2A',
  textMuted: '#3E514E',
  border: '#C9D2CC',
  danger: '#8C2F2F',
  onAccent: '#FFFCF8',
} as const;

export const spacing = {
  xs: 4,
  sm: 8,
  md: 16,
  lg: 24,
  xl: 32,
} as const;

export const radius = {
  md: 12,
} as const;

export const typography = {
  title: { fontSize: 28, lineHeight: 34, fontWeight: '700' },
  body: { fontSize: 16, lineHeight: 22, fontWeight: '400' },
  link: { fontSize: 16, lineHeight: 22, fontWeight: '600', textDecorationLine: 'underline' },
  button: { fontSize: 16, lineHeight: 22, fontWeight: '600' },
} as const satisfies Record<string, TextStyle>;

export type TypographyVariant = keyof typeof typography;

// Apple HIG and Material both ask for at least 44pt/48dp hit areas.
export const minTouchTarget = 44;

export const contentMaxWidth = 640;

export const photoPreviewSize = 240;
