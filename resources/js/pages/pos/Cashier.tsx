import { useState } from 'react';

interface ProductUnit {
    id: number;
    product_id: number;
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

interface CartItem {
    product: Product;
    unit: ProductUnit;
    qty: number;
    discount_amount: number;
}

interface ReceiptData {
    invoice_number: string;
    subtotal: number;
    discount_amount: number;
    total_amount: number;
    paid_amount: number;
    change_amount: number;
    payment_method: string;
    created_at: string;
    items: Array<{
        product_name: string;
        unit_name: string;
        qty: number;
        unit_price: number;
        subtotal: number;
    }>;
}

export default function Cashier() {
    const [barcode, setBarcode] = useState('');
    const [cart, setCart] = useState<CartItem[]>([]);
    const [paymentMethod, setPaymentMethod] = useState<'cash' | 'qris' | 'transfer' | 'debit'>('cash');
    const [paidAmount, setPaidAmount] = useState<number>(0);
    const [discountAmount, setDiscountAmount] = useState<number>(0);
    const [statusMsg, setStatusMsg] = useState<string>('');
    const [lastReceipt, setLastReceipt] = useState<ReceiptData | null>(null);

    const subtotal = cart.reduce(
        (sum, item) => sum + item.qty * item.unit.sell_price - item.discount_amount,
        0,
    );
    const total = Math.max(0, subtotal - discountAmount);
    const change = Math.max(0, paidAmount - total);

    async function handleScan(e: React.FormEvent) {
        e.preventDefault();
        if (!barcode.trim()) return;
        setStatusMsg('');

        const res = await fetch(`/api/products/barcode/${encodeURIComponent(barcode.trim())}`);
        if (!res.ok) {
            setStatusMsg('Barcode tidak ditemukan.');
            return;
        }
        const unit: ProductUnit & { product: Product } = await res.json();
        setCart((prev) => {
            const idx = prev.findIndex((i) => i.unit.id === unit.id);
            if (idx >= 0) {
                const next = [...prev];
                next[idx] = { ...next[idx], qty: next[idx].qty + 1 };
                return next;
            }
            return [...prev, { product: unit.product, unit, qty: 1, discount_amount: 0 }];
        });
        setBarcode('');
    }

    async function handleCheckout() {
        if (cart.length === 0) return;
        setStatusMsg('');
        const res = await fetch('/api/transactions', {
            method: 'POST',
            headers: { 'Content-Type': 'application/json' },
            body: JSON.stringify({
                items: cart.map((c) => ({
                    product_unit_id: c.unit.id,
                    qty: c.qty,
                    discount_amount: c.discount_amount,
                })),
                discount_amount: discountAmount,
                paid_amount: paidAmount,
                payment_method: paymentMethod,
            }),
        });

        if (!res.ok) {
            setStatusMsg('Gagal memproses transaksi. Periksa stok atau input.');
            return;
        }

        const tx: ReceiptData = await res.json();
        setLastReceipt(tx);
        setCart([]);
        setPaidAmount(0);
        setDiscountAmount(0);
        setStatusMsg(`Transaksi berhasil: ${tx.invoice_number}`);
    }

    return (
        <div className="mx-auto max-w-5xl p-6 space-y-6">
            <header className="flex items-center justify-between border-b pb-4 print:hidden">
                <h1 className="text-2xl font-bold">Kasir POS Toserba</h1>
                <nav className="flex gap-4 text-sm">
                    <a href="/pos/products" className="text-blue-600 hover:underline">Produk &amp; Stok</a>
                    <a href="/pos/history" className="text-blue-600 hover:underline">Riwayat &amp; Laporan</a>
                </nav>
            </header>

            <form onSubmit={handleScan} className="flex gap-2 print:hidden">
                <input
                    type="text"
                    value={barcode}
                    onChange={(e) => setBarcode(e.target.value)}
                    placeholder="Scan barcode atau ketik kode lalu Enter..."
                    className="flex-1 rounded border px-3 py-2"
                    autoFocus
                />
                <button type="submit" className="rounded bg-blue-600 px-4 py-2 text-white">
                    Tambah
                </button>
            </form>

            {statusMsg && (
                <div className="rounded border bg-amber-50 px-4 py-2 text-sm text-amber-900 print:hidden">
                    {statusMsg}
                </div>
            )}

            <div className="grid gap-6 md:grid-cols-3">
                <div className="md:col-span-2 rounded border p-4 print:hidden">
                    <h2 className="mb-3 font-semibold">Keranjang Belanja</h2>
                    {cart.length === 0 ? (
                        <p className="text-sm text-gray-500">Belum ada item di keranjang.</p>
                    ) : (
                        <table className="w-full text-sm">
                            <thead>
                                <tr className="border-b text-left">
                                    <th className="py-2">Produk</th>
                                    <th>Satuan</th>
                                    <th>Qty</th>
                                    <th>Harga</th>
                                    <th>Subtotal</th>
                                </tr>
                            </thead>
                            <tbody>
                                {cart.map((item) => (
                                    <tr key={item.unit.id} className="border-b">
                                        <td className="py-2">{item.product.name}</td>
                                        <td>{item.unit.unit_name}</td>
                                        <td>
                                            <input
                                                type="number"
                                                min={1}
                                                value={item.qty}
                                                onChange={(e) => {
                                                    const q = Math.max(1, Number(e.target.value));
                                                    setCart((prev) =>
                                                        prev.map((c) =>
                                                            c.unit.id === item.unit.id ? { ...c, qty: q } : c,
                                                        ),
                                                    );
                                                }}
                                                className="w-16 rounded border px-2 py-1"
                                            />
                                        </td>
                                        <td>Rp {item.unit.sell_price.toLocaleString('id-ID')}</td>
                                        <td>
                                            Rp {(item.qty * item.unit.sell_price - item.discount_amount).toLocaleString('id-ID')}
                                        </td>
                                    </tr>
                                ))}
                            </tbody>
                        </table>
                    )}
                </div>

                <div className="rounded border p-4 space-y-4 print:border-none print:p-0">
                    <div className="space-y-4 print:hidden">
                    <h2 className="font-semibold">Pembayaran</h2>
                    <div className="text-sm space-y-1">
                        <div className="flex justify-between">
                            <span>Subtotal</span>
                            <span>Rp {subtotal.toLocaleString('id-ID')}</span>
                        </div>
                        <div className="flex items-center justify-between">
                            <span>Diskon</span>
                            <input
                                type="number"
                                min={0}
                                value={discountAmount}
                                onChange={(e) => setDiscountAmount(Math.max(0, Number(e.target.value)))}
                                className="w-28 rounded border px-2 py-1 text-right"
                            />
                        </div>
                        <div className="flex justify-between font-bold text-base pt-2 border-t">
                            <span>Total</span>
                            <span>Rp {total.toLocaleString('id-ID')}</span>
                        </div>
                    </div>

                    <div className="space-y-2 text-sm">
                        <label className="block">
                            Metode Pembayaran
                            <select
                                value={paymentMethod}
                                onChange={(e) => {
                                    const method = e.target.value as typeof paymentMethod;
                                    setPaymentMethod(method);
                                    if (method !== 'cash') {
                                        setPaidAmount(total);
                                    }
                                }}
                                className="mt-1 w-full rounded border px-2 py-1.5"
                            >
                                <option value="cash">Tunai</option>
                                <option value="qris">QRIS</option>
                                <option value="transfer">Transfer</option>
                                <option value="debit">Debit</option>
                            </select>
                        </label>

                        <label className="block">
                            Dibayar
                            <input
                                type="number"
                                min={0}
                                value={paidAmount}
                                onChange={(e) => setPaidAmount(Math.max(0, Number(e.target.value)))}
                                className="mt-1 w-full rounded border px-2 py-1.5"
                            />
                        </label>

                        <div className="flex justify-between font-medium">
                            <span>Kembalian</span>
                            <span>Rp {change.toLocaleString('id-ID')}</span>
                        </div>
                    </div>

                    <button
                        type="button"
                        onClick={handleCheckout}
                        disabled={cart.length === 0}
                        className="w-full rounded bg-emerald-600 py-2 text-white font-medium disabled:opacity-50"
                    >
                        Proses Pembayaran
                    </button>
                    </div>

                    {lastReceipt && (
                        <div className="mx-auto w-[300px] rounded border bg-white p-4 font-mono text-xs leading-relaxed text-black print:w-full print:border-none print:p-0">
                            <div className="mb-2 flex justify-end print:hidden">
                                <button
                                    type="button"
                                    onClick={() => window.print()}
                                    className="rounded bg-gray-800 px-3 py-1 text-white"
                                >
                                    Cetak Struk
                                </button>
                            </div>
                            <div className="text-center">
                                <div>================================</div>
                                <div className="font-bold">Demokr@sinet</div>
                                <div>Jl. Merdeka No. 45, Cirebon</div>
                                <div>Telp: (0231) 123-4567</div>
                                <div>--------------------------------</div>
                            </div>
                            <div className="space-y-0.5">
                                <div className="flex">
                                    <span className="w-16 shrink-0">No.</span>
                                    <span className="mr-1">:</span>
                                    <span>{lastReceipt.invoice_number}</span>
                                </div>
                                <div className="flex">
                                    <span className="w-16 shrink-0">Tanggal</span>
                                    <span className="mr-1">:</span>
                                    <span>
                                        {new Date(lastReceipt.created_at || Date.now()).toLocaleString('id-ID', {
                                            day: '2-digit',
                                            month: '2-digit',
                                            year: 'numeric',
                                            hour: '2-digit',
                                            minute: '2-digit',
                                        })}{' '}
                                        WIB
                                    </span>
                                </div>
                                <div className="flex">
                                    <span className="w-16 shrink-0">Kasir</span>
                                    <span className="mr-1">:</span>
                                    <span>Kasir &nbsp;&nbsp; Pel: UMUM</span>
                                </div>
                            </div>
                            <div>--------------------------------</div>
                            <div className="space-y-1">
                                {(lastReceipt.items ?? []).map((it, idx) => (
                                    <div key={idx}>
                                        <div>{it.product_name}</div>
                                        <div className="flex justify-between pl-2">
                                            <span>
                                                {it.qty} x {it.unit_price.toLocaleString('id-ID')}
                                            </span>
                                            <span>{it.subtotal.toLocaleString('id-ID')}</span>
                                        </div>
                                    </div>
                                ))}
                            </div>
                            <div>--------------------------------</div>
                            <div className="space-y-0.5">
                                <div className="flex justify-between">
                                    <span>Subtotal</span>
                                    <span>{lastReceipt.subtotal.toLocaleString('id-ID')}</span>
                                </div>
                                <div className="flex justify-between">
                                    <span>Diskon</span>
                                    <span>{lastReceipt.discount_amount.toLocaleString('id-ID')}</span>
                                </div>
                                <div className="flex justify-between">
                                    <span>PPN (0%)</span>
                                    <span>0</span>
                                </div>
                            </div>
                            <div>================================</div>
                            <div className="space-y-0.5">
                                <div className="flex justify-between font-bold">
                                    <span>TOTAL</span>
                                    <span>{lastReceipt.total_amount.toLocaleString('id-ID')}</span>
                                </div>
                                <div className="flex justify-between">
                                    <span>{lastReceipt.payment_method === 'cash' ? 'Tunai' : lastReceipt.payment_method.toUpperCase()}</span>
                                    <span>{lastReceipt.paid_amount.toLocaleString('id-ID')}</span>
                                </div>
                                <div className="flex justify-between">
                                    <span>Kembali</span>
                                    <span>{lastReceipt.change_amount.toLocaleString('id-ID')}</span>
                                </div>
                            </div>
                            <div>--------------------------------</div>
                            <div className="text-center">
                                <div>Periksa barang sebelum pergi.</div>
                                <div>Terima kasih sudah berbelanja!</div>
                                <div>================================</div>
                            </div>
                        </div>
                    )}
                </div>
            </div>
        </div>
    );
}
