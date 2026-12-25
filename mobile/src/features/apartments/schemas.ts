import { z } from 'zod';

export const passportNameSchema = z.object({
  name: z.string().trim().min(1).max(200),
});

export const applianceFormSchema = z.object({
  name: z.string().trim().min(1).max(200),
  roomId: z.string().uuid().nullable(),
});

export type PassportNameForm = z.infer<typeof passportNameSchema>;
export type ApplianceFormValues = z.infer<typeof applianceFormSchema>;
