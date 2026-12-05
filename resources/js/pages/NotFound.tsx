import {Link} from "@inertiajs/react";


export default function NotFound() {
    return (
        <>
            <div className="relative flex min-h-screen flex-col items-center justify-center overflow-hidden bg-white text-[#706f6c]">
                404 Not Found
                <Link href="/">Главная</Link>
            </div>
        </>
    );
}