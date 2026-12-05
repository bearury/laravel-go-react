import { Form, Link } from '@inertiajs/react';
import AuthLayout from '@/layout/AuthLayout';

export default function SignUp() {
    return (
        <AuthLayout
            title="Регистрация"
            subtitle="Создайте аккаунт с помощью email и пароля."
            footer={
                <>
                    Уже есть аккаунт?{' '}
                    <Link href="/signin" className="font-medium text-[#1b1b18] underline-offset-4 hover:underline">
                        Войти
                    </Link>
                </>
            }
        >
            <Form action="/signup" method="post" className="space-y-5">
                {({ errors, processing }) => (
                    <>
                        <div>
                            <label htmlFor="email" className="mb-1.5 block text-sm font-medium text-[#1b1b18]">
                                Email
                            </label>
                            <input
                                id="email"
                                name="email"
                                type="email"
                                autoComplete="email"
                                required
                                aria-invalid={errors.email ? true : undefined}
                                className="w-full rounded-lg border border-[#1b1b18]/15 bg-white px-3 py-2 text-sm text-[#1b1b18] outline-none transition focus:border-[#1b1b18]/40 focus:ring-2 focus:ring-[#1b1b18]/10"
                            />
                            {errors.email && <p className="mt-1.5 text-sm text-red-600">{errors.email}</p>}
                        </div>

                        <div>
                            <label htmlFor="password" className="mb-1.5 block text-sm font-medium text-[#1b1b18]">
                                Пароль
                            </label>
                            <input
                                id="password"
                                name="password"
                                type="password"
                                autoComplete="new-password"
                                required
                                minLength={8}
                                aria-invalid={errors.password ? true : undefined}
                                className="w-full rounded-lg border border-[#1b1b18]/15 bg-white px-3 py-2 text-sm text-[#1b1b18] outline-none transition focus:border-[#1b1b18]/40 focus:ring-2 focus:ring-[#1b1b18]/10"
                            />
                            {errors.password && <p className="mt-1.5 text-sm text-red-600">{errors.password}</p>}
                            <p className="mt-1.5 text-xs">Минимум 8 символов.</p>
                        </div>

                        <button
                            type="submit"
                            disabled={processing}
                            className="w-full rounded-lg bg-[#1b1b18] px-4 py-2.5 text-sm font-medium text-white transition hover:bg-[#1b1b18]/90 disabled:cursor-not-allowed disabled:opacity-60"
                        >
                            {processing ? 'Создаём аккаунт…' : 'Зарегистрироваться'}
                        </button>
                    </>
                )}
            </Form>
        </AuthLayout>
    );
}
