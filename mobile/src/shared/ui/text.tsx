import { Text as NativeText, type TextProps as NativeTextProps } from 'react-native';

import { colors, typography, type TypographyVariant } from '@/shared/theme/tokens';

export type TextProps = NativeTextProps & {
  variant?: TypographyVariant;
  tone?: 'default' | 'muted';
};

export function Text({ variant = 'body', tone = 'default', style, ...rest }: TextProps) {
  const color = tone === 'muted' ? colors.textMuted : colors.text;
  return <NativeText style={[typography[variant], { color }, style]} {...rest} />;
}
