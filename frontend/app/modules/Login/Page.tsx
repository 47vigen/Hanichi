import {zodResolver} from '@hookform/resolvers/zod';
import {createFileRoute, Link} from '@tanstack/react-router';
import {Controller, useForm} from 'react-hook-form';
import type {z} from 'zod';

import {useLogin} from '@API/Proxy/endpoints/auth/auth';
import {LoginBody} from '@API/Proxy/zod/auth/auth.zod';

import {Button} from '@components/ui/Button';
import {Card} from '@components/ui/Card';
import {TextField} from '@components/ui/TextField';
import {SUPPORT_TELEGRAM_URL} from '@constants/app';

import {authSearchSchema} from './constants';
import {useAuthSuccess} from './hooks';

export const Route = createFileRoute('/_auth/login')({
  validateSearch: authSearchSchema,
  component: LoginPage
});

type LoginForm = z.infer<typeof LoginBody>;

function LoginPage() {
  const {redirect} = Route.useSearch();
  const onSuccess = useAuthSuccess(redirect);
  const login = useLogin({mutation: {onSuccess}});
  const {control, handleSubmit} = useForm<LoginForm>({
    resolver: zodResolver(LoginBody),
    defaultValues: {email: '', password: ''}
  });

  return (
    <Card className="p-8">
      <h2 className="mb-6 text-2xl font-bold">ورود</h2>
      <form
        className="flex flex-col gap-5"
        onSubmit={handleSubmit((data) => login.mutate({data}))}
        noValidate
      >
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
              label="رمز عبور"
              type="password"
              autoComplete="current-password"
              ltr
              errorMessage={fieldState.error?.message}
            />
          )}
        />
        {login.error && <p className="text-sm text-danger">{login.error.message}</p>}
        <Button type="submit" size="lg" block isPending={login.isPending}>
          ورود
        </Button>
      </form>
      <p className="mt-6 text-center text-sm text-ink-soft">
        حساب نداری؟{' '}
        <Link
          to="/register"
          search={{redirect}}
          className="font-bold text-ink underline-offset-4 hover:underline"
        >
          ثبت‌نام کن
        </Link>
      </p>
      <p className="mt-3 text-center text-xs text-ink-soft">
        مشکلی داری؟{' '}
        <a
          href={SUPPORT_TELEGRAM_URL}
          target="_blank"
          rel="noreferrer"
          className="font-bold text-ink underline-offset-4 hover:underline"
        >
          پشتیبانی در تلگرام
        </a>
      </p>
    </Card>
  );
}
