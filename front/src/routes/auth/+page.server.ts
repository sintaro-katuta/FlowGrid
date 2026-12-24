import { fail } from '@sveltejs/kit';
import { z } from 'zod';
import { authSchema } from '../../lib/schemas/authSchema.js';

async function validate({ request }: { request: Request }) {
  const data = Object.fromEntries(await request.formData());
  const result = authSchema.safeParse(data);
  if (!result.success) {
    return fail(400, { errors: z.flattenError(result.error).fieldErrors });
  }
  // 入力確認のみ。ここではセッションを発行しない。
  return { validated: true };
}

export const actions = {
  login: validate,
  signup: validate
};
