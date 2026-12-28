import { useEffect, useState } from 'react';

interface Transaction {
    id: number;
    invoice_number: string;
    total_amount: number;
    payment_method: string;
    status: string;
    created_at: string;
}

export default function History() {
    const [transactions, setTransactions] = useState<Transaction[]>([]);

    async function load() {
        const res = await fetch('/api/transactions');
        if (res.ok) {
            setTransactions(await res.json());
        }
    }

    useEffect(() => {
        load().catch(() => {});
    }, []);

    async function handleVoid(id: number) {
        const res = await fetch(`/api/transactions/${id}/void`, { method: 'POST' });
        if (res.ok) {
            await load();
        }
    }

    return (
        <div className="mx-auto max-w-5xl p-6 space-y-6">
            <header className="flex items-center justify-between border-b pb-4">
                <h1 className="text-2xl font-bold">Riwayat Transaksi</h1>
                <div className="flex gap-4 text-sm items-center">
                    <a href="/pos/cashier" className="text-blue-600 hover:underline">Kasir</a>
                    <a href="/pos/products" className="text-blue-600 hover:underline">Produk &amp; Stok</a>
                    <a
                        href="/api/reports/sales.pdf"
                        className="rounded bg-blue-600 px-3 py-1.5 text-white"
                    >
                        Export Penjualan PDF
                    </a>
                </div>
            </header>

            <div className="rounded border overflow-x-auto">
                <table className="w-full text-sm">
                    <thead>
                        <tr className="border-b bg-gray-50 text-left">
                            <th className="p-3">Invoice</th>
                            <th className="p-3">Tanggal</th>
                            <th className="p-3">Total</th>
                            <th className="p-3">Metode</th>
                            <th className="p-3">Status</th>
                            <th className="p-3">Aksi</th>
                        </tr>
                    </thead>
                    <tbody>
                        {transactions.map((tx) => (
                            <tr key={tx.id} className="border-b">
                                <td className="p-3 font-medium">{tx.invoice_number}</td>
                                <td className="p-3">{new Date(tx.created_at).toLocaleString('id-ID')}</td>
                                <td className="p-3">Rp {tx.total_amount.toLocaleString('id-ID')}</td>
                                <td className="p-3 uppercase">{tx.payment_method}</td>
                                <td className="p-3">{tx.status}</td>
                                <td className="p-3">
                                    {tx.status !== 'void' && (
                                        <button
                                            type="button"
                                            onClick={() => handleVoid(tx.id)}
                                            className="text-rose-600 hover:underline"
                                        >
                                            Void
                                        </button>
                                    )}
                                </td>
                            </tr>
                        ))}
                    </tbody>
                </table>
            </div>
        </div>
    );
}
