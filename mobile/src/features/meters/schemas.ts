import { z } from 'zod';

const datePattern = /^\d{4}-(0[1-9]|1[0-2])-(0[1-9]|[12]\d|3[01])$/;

function isCalendarDate(raw: string): boolean {
  if (!datePattern.test(raw)) {
    return false;
  }
  const year = Number(raw.slice(0, 4));
  const month = Number(raw.slice(5, 7));
  const day = Number(raw.slice(8, 10));
  const date = new Date(year, month - 1, day);
  return date.getFullYear() === year && date.getMonth() === month - 1 && date.getDate() === day;
}

function parseReadingValue(raw: string): number | null {
  const normalized = raw.trim().replace(',', '.');
  if (normalized === '') {
    return null;
  }
  const value = Number(normalized);
  return Number.isFinite(value) ? value : null;
}

export const customMeterSchema = z.object({
  name: z.string().trim().min(1).max(200),
});

export const readingFormSchema = z.object({
  value: z
    .string()
    .trim()
    .min(1)
    .refine((raw) => parseReadingValue(raw) !== null),
  readOn: z.string().refine(isCalendarDate),
});

export type CustomMeterForm = z.infer<typeof customMeterSchema>;
export type ReadingFormValues = z.infer<typeof readingFormSchema>;

export function readingValueOf(raw: string): number {
  const value = parseReadingValue(raw);
  if (value === null) {
    throw new Error('invalid reading value');
  }
  return value;
}
