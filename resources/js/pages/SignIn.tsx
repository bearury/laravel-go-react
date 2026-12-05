import { Form, Link } from '@inertiajs/react';
import AuthLayout from '@/layout/AuthLayout';

export default function SignIn() {
    return (
        <AuthLayout
            title="Вход"
            subtitle="Введите email и пароль, чтобы продолжить."
            footer={
                <>
                    Нет аккаунта?{' '}
                    <Link href="/signup" className="font-medium text-[#1b1b18] underline-offset-4 hover:underline">
                        Зарегистрироваться
                    </Link>
                </>
            }
        >
            <Form action="/signin" method="post" className="space-y-5">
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
                                autoComplete="current-password"
                                required
                                aria-invalid={errors.password ? true : undefined}
                                className="w-full rounded-lg border border-[#1b1b18]/15 bg-white px-3 py-2 text-sm text-[#1b1b18] outline-none transition focus:border-[#1b1b18]/40 focus:ring-2 focus:ring-[#1b1b18]/10"
                            />
                            {errors.password && <p className="mt-1.5 text-sm text-red-600">{errors.password}</p>}
                        </div>

                        <button
                            type="submit"
                            disabled={processing}
                            className="w-full rounded-lg bg-[#1b1b18] px-4 py-2.5 text-sm font-medium text-white transition hover:bg-[#1b1b18]/90 disabled:cursor-not-allowed disabled:opacity-60"
                        >
                            {processing ? 'Входим…' : 'Войти'}
                        </button>
                    </>
                )}
            </Form>
        </AuthLayout>
    );
}
