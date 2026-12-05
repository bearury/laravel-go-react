import { Link } from '@inertiajs/react';
import type { ReactNode } from 'react';
import sky from '../../images/sky.webp';

interface AuthLayoutProps {
    title: string;
    subtitle: string;
    children: ReactNode;
    footer: ReactNode;
}

export default function AuthLayout({ title, subtitle, children, footer }: AuthLayoutProps) {
    return (
        <div className="relative flex min-h-screen items-center justify-center overflow-hidden bg-[#fdfcfb] px-6 text-[#706f6c]">
            <div
                className="absolute inset-0 -z-10 bg-cover bg-top bg-no-repeat opacity-20"
                style={{ backgroundImage: `url(${sky})` }}
            />
            <main className="w-full max-w-md">
                <Link href="/" className="mb-8 block text-center text-xl font-semibold text-[#1b1b18]">
                    Мой проект
                </Link>

                <div className="rounded-2xl border border-[#1b1b18]/10 bg-white/90 p-8 shadow-sm backdrop-blur-sm">
                    <h1 className="text-2xl font-semibold text-[#1b1b18]">{title}</h1>
                    <p className="mt-2 text-sm">{subtitle}</p>

                    <div className="mt-6">{children}</div>
                </div>

                <p className="mt-6 text-center text-sm">{footer}</p>
            </main>
        </div>
    );
}
