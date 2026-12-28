import { useState } from 'react';

export default function Login() {
    const [email, setEmail] = useState('test@example.com');
    const [password, setPassword] = useState('password');
    const [error, setError] = useState('');

    async function handleSubmit(e: React.FormEvent) {
        e.preventDefault();
        setError('');
        const res = await fetch('/login', {
            method: 'POST',
            headers: { 'Content-Type': 'application/json' },
            body: JSON.stringify({ email, password }),
        });
        if (!res.ok) {
            setError('Email atau password salah.');
            return;
        }
        window.location.href = '/pos/cashier';
    }

    return (
        <div className="flex min-h-screen items-center justify-center bg-gray-50 p-6">
            <form onSubmit={handleSubmit} className="w-full max-w-sm space-y-4 rounded-lg border bg-white p-6 shadow-sm">
                <h1 className="text-xl font-bold">Login POS Toserba</h1>
                {error && <p className="rounded bg-rose-50 p-2 text-sm text-rose-700">{error}</p>}
                <label className="block text-sm">
                    Email
                    <input
                        type="email"
                        value={email}
                        onChange={(e) => setEmail(e.target.value)}
                        className="mt-1 w-full rounded border px-3 py-2"
                        required
                    />
                </label>
                <label className="block text-sm">
                    Password
                    <input
                        type="password"
                        value={password}
                        onChange={(e) => setPassword(e.target.value)}
                        className="mt-1 w-full rounded border px-3 py-2"
                        required
                    />
                </label>
                <button type="submit" className="w-full rounded bg-blue-600 py-2 font-medium text-white">
                    Masuk
                </button>
            </form>
        </div>
    );
}
