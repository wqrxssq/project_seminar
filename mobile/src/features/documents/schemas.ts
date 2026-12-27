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

export const documentFormSchema = z.object({
  title: z.string().trim().min(1).max(200),
  type: z.enum(['contract', 'receipt', 'warranty', 'manual']),
  visibility: z.enum(['both_sides', 'own_side']),
  expiresOn: z.string().refine((value) => value.trim() === '' || isCalendarDate(value.trim())),
});

export type DocumentFormValues = z.infer<typeof documentFormSchema>;
