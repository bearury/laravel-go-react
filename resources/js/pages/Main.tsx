import MainLayout from "@/layout/MainLayout";

interface Props {
    laravelVersion: string;
	routes: [{path: string, name: string}];
}


export default function Main({ laravelVersion, routes}: Props) {
    return (
        <MainLayout>
            <div className="text-[#706f6c]">
                Laravel Version: {laravelVersion}
            </div>
        </MainLayout>
    );
}