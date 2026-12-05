import { usePage } from '@inertiajs/react';
import MainLayout from '@/layout/MainLayout';

interface Props {
    laravelVersion: string;
    routes: [{ path: string; name: string }];
}

interface SharedProps {
    auth?: {
        user: { id: number; name: string; email: string } | null;
    };
    [key: string]: unknown;
}

export default function Home({ laravelVersion, routes }: Props) {
    const { auth } = usePage<SharedProps>().props;
    const user = auth?.user;

    return (
        <MainLayout routes={routes}>
            <div className="rounded-2xl border border-[#1b1b18]/10 bg-white/90 p-8 shadow-sm">
                <h1 className="text-2xl font-semibold text-[#1b1b18]">
                    {user ? `С возвращением, ${user.name}!` : 'Главная страница'}
                </h1>
                <p className="mt-2 text-sm">
                    Вы успешно вошли в аккаунт. Эта страница доступна только авторизованным пользователям.
                </p>
                <p className="mt-6 text-sm text-[#706f6c]">Laravel Version: {laravelVersion}</p>
            </div>
        </MainLayout>
    );
}
