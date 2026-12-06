import { Form, Link, usePage } from '@inertiajs/react';
import type { ReactNode } from 'react';
import sky from '../../images/sky.webp';

interface MainLayoutProps {
    children: ReactNode;
}


interface SharedProps {
    auth?: {
        user: { id: number; name: string; email: string } | null;
    };
    [key: string]: unknown;
}

export default function MainLayout({ children }: MainLayoutProps) {
    const { auth } = usePage<SharedProps>().props;
    const user = auth?.user;



    return (
        <div className="relative flex min-h-screen flex-col overflow-hidden text-[#706f6c]">
            <div
                className="absolute inset-0 -z-10 h-screen w-screen bg-cover bg-top bg-no-repeat opacity-20"
                style={{ backgroundImage: `url(${sky})` }}
            />
            <header className="mx-auto w-full max-w-7xl p-4">
                <nav className="flex items-center gap-4">

                    <Link href="/" className="font-medium text-[#1b1b18]">
                        Home
                    </Link>

                    <Link href="/todos" className="font-medium text-[#1b1b18]">
                        Тудушки
                    </Link>

                    <div className="ml-auto flex items-center gap-4">
                        {user && <span className="text-sm">{user.email}</span>}
                        <Form action="/logout" method="post">
                            {({ processing }) => (
                                <button
                                    type="submit"
                                    disabled={processing}
                                    className="rounded-md border border-[#1b1b18]/15 px-3 py-1.5 text-sm text-[#1b1b18] transition hover:bg-[#1b1b18]/5 disabled:opacity-60"
                                >
                                    Выйти
                                </button>
                            )}
                        </Form>
                    </div>
                </nav>
            </header>

            <main className="mx-auto w-full max-w-7xl flex-1 p-4">{children}</main>

            <footer className="mx-auto w-full max-w-7xl p-4">© 2026 Мой проект на Laravel Go + React</footer>
        </div>
    );
}
