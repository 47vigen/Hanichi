import {zodResolver} from '@hookform/resolvers/zod';
import {createFileRoute, Link} from '@tanstack/react-router';
import {Controller, useForm} from 'react-hook-form';
import type {z} from 'zod';

import {useRegister} from '@API/Proxy/endpoints/auth/auth';
import {RegisterBody} from '@API/Proxy/zod/auth/auth.zod';
import {authSearchSchema} from '@Login/constants';
import {useAuthSuccess} from '@Login/hooks';

import {Button} from '@components/ui/Button';
import {Card} from '@components/ui/Card';
import {TextField} from '@components/ui/TextField';

export const Route = createFileRoute('/_auth/register')({
  validateSearch: authSearchSchema,
  component: RegisterPage
});

type RegisterForm = z.infer<typeof RegisterBody>;

function RegisterPage() {
  const {redirect} = Route.useSearch();
  const onSuccess = useAuthSuccess(redirect);
  const register = useRegister({mutation: {onSuccess}});
  const {control, handleSubmit} = useForm<RegisterForm>({
    resolver: zodResolver(RegisterBody),
    defaultValues: {name: '', email: '', password: ''}
  });

  return (
    <Card className="p-8">
      <h2 className="mb-6 text-2xl font-bold">ساخت حساب</h2>
      <form
        className="flex flex-col gap-5"
        onSubmit={handleSubmit((data) => register.mutate({data}))}
        noValidate
      >
        <Controller
          control={control}
          name="name"
          render={({field, fieldState}) => (
            <TextField {...field} label="اسمت" autoComplete="name" errorMessage={fieldState.error?.message} />
          )}
        />
        <Controller
          control={control}
          name="email"
          render={({field, fieldState}) => (
            <TextField
              {...field}
              label="ایمیل"
              type="email"
              autoComplete="email"
              ltr
              errorMessage={fieldState.error?.message}
            />
          )}
        />
        <Controller
          control={control}
          name="password"
          render={({field, fieldState}) => (
            <TextField
              {...field}
              label="رمز عبور (حداقل ۸ حرف)"
              type="password"
              autoComplete="new-password"
              ltr
              errorMessage={fieldState.error?.message}
            />
          )}
        />
        {register.error && <p className="text-sm text-danger">{register.error.message}</p>}
        <Button type="submit" size="lg" block isPending={register.isPending}>
          شروع کن
        </Button>
      </form>
      <p className="mt-6 text-center text-sm text-ink-soft">
        حساب داری؟{' '}
        <Link
          to="/login"
          search={{redirect}}
          className="font-bold text-ink underline-offset-4 hover:underline"
        >
          وارد شو
        </Link>
      </p>
    </Card>
  );
}
