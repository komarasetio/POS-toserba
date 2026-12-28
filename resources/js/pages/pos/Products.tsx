import { useEffect, useState } from 'react';

interface ProductUnit {
    id: number;
    unit_name: string;
    conversion_factor: number;
    barcode?: string | null;
    sell_price: number;
}

interface Product {
    id: number;
    sku: string;
    name: string;
    base_unit: string;
    stock: number;
    min_stock: number;
    units?: ProductUnit[];
}

export default function Products() {
    const [products, setProducts] = useState<Product[]>([]);
    const [lowStock, setLowStock] = useState<Product[]>([]);
    const [sku, setSku] = useState('');
    const [name, setName] = useState('');
    const [stock, setStock] = useState(0);
    const [minStock, setMinStock] = useState(5);
    const [pcsBarcode, setPcsBarcode] = useState('');
    const [pcsPrice, setPcsPrice] = useState(0);

    async function load() {
        fetch('/api/products')
            .then((r) => (r.ok ? r.json() : []))
            .then(setProducts)
            .catch(() => {});
        fetch('/api/stock/low')
            .then((r) => (r.ok ? r.json() : []))
            .then(setLowStock)
            .catch(() => {});
    }

    useEffect(() => {
        load();
    }, []);

    async function handleCreate(e: React.FormEvent) {
        e.preventDefault();
        const res = await fetch('/api/products', {
            method: 'POST',
            headers: { 'Content-Type': 'application/json' },
            body: JSON.stringify({
                sku,
                name,
                base_unit: 'pcs',
                stock,
                min_stock: minStock,
                units: [
                    {
                        unit_name: 'pcs',
                        conversion_factor: 1,
                        barcode: pcsBarcode.trim() || null,
                        cost_price: 0,
                        sell_price: pcsPrice,
                        is_default: true,
                    },
                ],
            }),
        });
        if (res.ok) {
            setSku('');
            setName('');
            setStock(0);
            setMinStock(5);
            setPcsBarcode('');
            setPcsPrice(0);
            await load();
        }
    }

    return (
        <div className="mx-auto max-w-5xl p-6 space-y-6">
            <header className="flex items-center justify-between border-b pb-4">
                <h1 className="text-2xl font-bold">Produk &amp; Stok</h1>
                <div className="flex gap-4 text-sm items-center">
                    <a href="/pos/cashier" className="text-blue-600 hover:underline">Kasir</a>
                    <a href="/pos/history" className="text-blue-600 hover:underline">Riwayat</a>
                    <a
                        href="/api/reports/low-stock.pdf"
                        className="rounded bg-rose-600 px-3 py-1.5 text-white"
                    >
                        Export Stok Minimum PDF
                    </a>
                </div>
            </header>

            {lowStock.length > 0 && (
                <div className="rounded border border-rose-300 bg-rose-50 p-4 text-sm text-rose-900">
                    <strong>Peringatan Stok Minimum:</strong> {lowStock.length} produk mencapai batas minimum.
                </div>
            )}

            <form onSubmit={handleCreate} className="grid gap-3 rounded border p-4 md:grid-cols-6 text-sm">
                <input
                    type="text"
                    placeholder="SKU"
                    value={sku}
                    onChange={(e) => setSku(e.target.value)}
                    className="rounded border px-2 py-1.5"
                    required
                />
                <input
                    type="text"
                    placeholder="Nama Produk"
                    value={name}
                    onChange={(e) => setName(e.target.value)}
                    className="rounded border px-2 py-1.5 md:col-span-2"
                    required
                />
                <input
                    type="text"
                    placeholder="Barcode (pcs)"
                    value={pcsBarcode}
                    onChange={(e) => setPcsBarcode(e.target.value)}
                    className="rounded border px-2 py-1.5"
                />
                <input
                    type="number"
                    placeholder="Harga Jual"
                    value={pcsPrice}
                    onChange={(e) => setPcsPrice(Number(e.target.value))}
                    className="rounded border px-2 py-1.5"
                    required
                />
                <button type="submit" className="rounded bg-blue-600 px-3 py-1.5 text-white font-medium">
                    + Tambah Produk
                </button>
            </form>

            <div className="rounded border overflow-x-auto">
                <table className="w-full text-sm">
                    <thead>
                        <tr className="border-b bg-gray-50 text-left">
                            <th className="p-3">SKU</th>
                            <th className="p-3">Nama Produk</th>
                            <th className="p-3">Stok</th>
                            <th className="p-3">Min. Stok</th>
                            <th className="p-3">Satuan &amp; Harga</th>
                        </tr>
                    </thead>
                    <tbody>
                        {products.map((p) => (
                            <tr key={p.id} className="border-b">
                                <td className="p-3">{p.sku}</td>
                                <td className="p-3 font-medium">{p.name}</td>
                                <td className="p-3">
                                    {p.stock} {p.base_unit}
                                </td>
                                <td className="p-3">{p.min_stock}</td>
                                <td className="p-3">
                                    {(p.units ?? [])
                                        .map((u) => `${u.unit_name}: Rp ${u.sell_price.toLocaleString('id-ID')}`)
                                        .join(' | ')}
                                </td>
                            </tr>
                        ))}
                    </tbody>
                </table>
            </div>
        </div>
    );
}
