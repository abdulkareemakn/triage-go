import { Head, router } from '@inertiajs/react';

export default function Login() {
    return (
        <>
            <Head title="Choose a role" />

            <div className="flex min-h-screen items-center justify-center bg-stone-50 px-6 text-stone-900">
                <main className="w-full max-w-md rounded-xl border border-stone-200 bg-white p-8 shadow-sm">
                    <p className="text-sm font-medium tracking-wide text-orange-600">Triage</p>
                    <h1 className="mt-2 text-2xl font-semibold">Choose how you want to work</h1>
                    <p className="mt-2 text-sm text-stone-500">
                        This demo has two seeded people. The server reads your role from the account you pick, so the
                        approval rules cannot be bypassed from the browser.
                    </p>

                    <div className="mt-6 space-y-3">
                        <button
                            type="button"
                            onClick={() => router.post('/role', { role: 'reviewer' })}
                            className="w-full rounded-lg border border-stone-200 p-4 text-left transition hover:border-stone-400"
                        >
                            <span className="block text-sm font-medium">Riley Reviewer</span>
                            <span className="mt-1 block text-xs text-stone-500">
                                Review, edit, answer follow-ups, and reject. Cannot approve or publish.
                            </span>
                        </button>

                        <button
                            type="button"
                            onClick={() => router.post('/role', { role: 'publisher' })}
                            className="w-full rounded-lg border border-stone-200 p-4 text-left transition hover:border-stone-400"
                        >
                            <span className="block text-sm font-medium">Pat Publisher</span>
                            <span className="mt-1 block text-xs text-stone-500">
                                Everything a Reviewer can do, plus approve, override, and publish.
                            </span>
                        </button>
                    </div>

                    <p className="mt-6 text-xs text-stone-400">
                        Run the demo seeder before signing in: <code className="font-mono">laravel db:seed</code>.
                    </p>
                </main>
            </div>
        </>
    );
}
