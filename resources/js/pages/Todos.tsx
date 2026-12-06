import MainLayout from "@/layout/MainLayout";
import {Form} from "@inertiajs/react";

interface Todo {
    id: number;
    name: string;
    complete: boolean;
}

export default function Todos({todos}: {todos:Todo[]}) {

    console.log( '🌻:', todos )


    return (
        <MainLayout>

            <div className="flex flex-col gap-4">
                <div className="border-b border-b-yellow-600 py-2">
                    {todos.length ? todos.map((td, index) => (
                        <div key={td.id} className="flex gap-4 border-amber-200">
                            <span>{index + 1}</span>
                            <span>{td.name}</span>
                            <span>{td.complete}</span>
                        </div>
                    )): 'Пока нет тудушек'}
                </div>



                <Form action="/todos" method="post" resetOnSuccess>
                    {({ errors, processing }) => (
                        <div className="rounded-md border border-[#1b1b18]/15 p-4 flex flex-col gap-4 items-start">
                            <div className="w-full">
                                <input className="w-full px-4 py-1 rounded-md border-none outline-1 outline-[#1b1b18]/15 focus:outline-1 focus:outline-border-[#1b1b18]/15" type="text" name="name" placeholder="Name" />
                                {errors.title && <p>{errors.title}</p>}
                            </div>


                            <button className="px-4 py-1 cursor-pointer rounded-md border-1 border-[#1b1b18]/15" type="submit" disabled={processing}>
                                {processing ? "Publishing..." : "Publish"}
                            </button>
                        </div>
                    )}
                </Form>
            </div>

        </MainLayout>
    );
}
