import {z} from 'zod';

/** ?redirect=/path — where to go after signing in. Only same-app paths are allowed. */
export const authSearchSchema = z.object({
  redirect: z
    .string()
    .refine((v) => v.startsWith('/') && !v.startsWith('//'))
    .optional()
    .catch(undefined),
  /** ?invite=CODE prefills the sign-up invite code. */
  invite: z.string().max(100).optional().catch(undefined)
});
