import { Link } from '@inertiajs/react';
import {ReactNode } from "react";
import sky from '../../images/sky.webp';

interface MainLayoutProps {
    children: ReactNode;
}

export default function MainLayout({ children }:MainLayoutProps) {
    return (
        <div className="relative flex min-h-screen flex-col overflow-hidden text-[#706f6c]">
            <div
                className="absolute -z-10 h-screen w-screen inset-0 bg-cover bg-top bg-no-repeat opacity-20"
                style={{ backgroundImage: `url(${sky})` }}
            />
            <header className="w-7xl mx-auto p-4">
                <nav className="flex gap-2">
                    <Link href="/">Главная</Link>
                    <Link href="/about">О нас</Link>
                </nav>
            </header>

            <main className="flex-1 w-7xl mx-auto">
                {children}
            </main>

            <footer className="w-7xl mx-auto p-4">© 2026 Мой проект на Laravel Go + React</footer>
        </div>
    );
}

