import React, { useState, useEffect, useRef } from 'react';
import {
  Package,
  ShoppingCart,
  RefreshCw,
  Plus,
  Trash2,
  CheckCircle2,
  AlertTriangle,
  Server,
  Layers,
  Terminal,
  Loader2
} from 'lucide-react';

export default function App() {
  const [products, setProducts] = useState([]);
  const [loadingProducts, setLoadingProducts] = useState(false);
  const [fetchError, setFetchError] = useState(null);

  // Form state
  const [customerId, setCustomerId] = useState(1);
  const [items, setItems] = useState([{ product_id: '', qty: 1 }]);
  const [submitting, setSubmitting] = useState(false);
  const [submitSuccess, setSubmitSuccess] = useState(null);
  const [submitError, setSubmitError] = useState(null);

  // Signature Element: Track updated row IDs to flash subtle highlight
  const [recentUpdatedIds, setRecentUpdatedIds] = useState([]);
  const updatedTimerRef = useRef(null);

  // Fetch product catalog from backend
  const fetchProducts = async (highlightedIds = []) => {
    setLoadingProducts(true);
    setFetchError(null);
    try {
      const res = await fetch('/products');
      if (!res.ok) {
        throw new Error(`SYSTEM ERROR ${res.status}: Gagal mengambil data produk`);
      }
      const data = await res.json();
      const productList = data.data || [];
      setProducts(productList);

      // Auto-set initial product_id for empty item slots
      if (productList.length > 0) {
        setItems(prevItems =>
          prevItems.map(item => ({
            ...item,
            product_id: item.product_id || productList[0].id
          }))
        );
      }

      // Highlight updated rows if IDs provided
      if (highlightedIds.length > 0) {
        setRecentUpdatedIds(highlightedIds);
        if (updatedTimerRef.current) clearTimeout(updatedTimerRef.current);
        updatedTimerRef.current = setTimeout(() => {
          setRecentUpdatedIds([]);
        }, 1800);
      }
    } catch (err) {
      setFetchError(err.message || 'ERR_CONNECTION_REFUSED: Backend Server (http://localhost:8080) Offline');
    } finally {
      setLoadingProducts(false);
    }
  };

  useEffect(() => {
    fetchProducts();
    return () => {
      if (updatedTimerRef.current) clearTimeout(updatedTimerRef.current);
    };
  }, []);

  // Handle adding an item row
  const handleAddItem = () => {
    const defaultProdId = products.length > 0 ? products[0].id : '';
    setItems([...items, { product_id: defaultProdId, qty: 1 }]);
  };

  // Handle removing an item row
  const handleRemoveItem = (index) => {
    if (items.length <= 1) return;
    setItems(items.filter((_, i) => i !== index));
  };

  // Handle input changes
  const handleItemChange = (index, field, value) => {
    const newItems = [...items];
    newItems[index] = {
      ...newItems[index],
      [field]: field === 'qty' || field === 'product_id' ? Number(value) : value
    };
    setItems(newItems);
  };

  // Calculate estimated total in form
  const calculateEstimatedTotal = () => {
    return items.reduce((acc, item) => {
      const prod = products.find(p => p.id === Number(item.product_id));
      const price = prod ? prod.price : 0;
      const qty = Number(item.qty) || 0;
      return acc + (price * qty);
    }, 0);
  };

  // Submit POST /orders
  const handleSubmitOrder = async (e) => {
    e.preventDefault();
    setSubmitSuccess(null);
    setSubmitError(null);

    if (!customerId || Number(customerId) <= 0) {
      setSubmitError({ error: 'invalid input', detail: 'customer_id harus berupa angka integer positif' });
      return;
    }

    const formattedItems = items.map(item => ({
      product_id: Number(item.product_id),
      qty: Number(item.qty)
    }));

    setSubmitting(true);

    try {
      const response = await fetch('/orders', {
        method: 'POST',
        headers: {
          'Content-Type': 'application/json',
        },
        body: JSON.stringify({
          customer_id: Number(customerId),
          items: formattedItems
        }),
      });

      const resData = await response.json();

      if (response.status === 201) {
        setSubmitSuccess(resData);
        // Refresh products and trigger row flash highlight for ordered products
        const orderedProdIds = formattedItems.map(i => i.product_id);
        fetchProducts(orderedProdIds);
      } else {
        setSubmitError({
          error: resData.error || 'SERVER_ERROR',
          detail: resData.detail || 'Terjadi kesalahan sistem'
        });
      }
    } catch (err) {
      setSubmitError({
        error: 'ERR_CONNECTION_REFUSED',
        detail: 'Tidak dapat menghubungi http://localhost:8080. Pastikan backend service aktif.'
      });
    } finally {
      setSubmitting(false);
    }
  };

  // Format IDR helper
  const formatIDR = (val) => {
    return new Intl.NumberFormat('id-ID', { style: 'currency', currency: 'IDR', maximumFractionDigits: 0 }).format(val);
  };

  return (
    <div className="app-viewport">
      {/* Operations Header */}
      <header className="top-header">
        <div className="brand-section">
          <div className="brand-icon">
            <Terminal size={16} />
          </div>
          <div>
            <div className="brand-title">Order Service — Operations Terminal</div>
            <div className="brand-sub">POSTGRESQL / GO NET HTTP REST API</div>
          </div>
        </div>

        <div className="header-status-pill">
          <div className="status-dot"></div>
          <span>API PORT :8080</span>
        </div>
      </header>

      {/* Main Workspace */}
      <main className="main-workspace">
        {/* Left Column: Product Inventory Data Table */}
        <section className="panel">
          <div className="panel-header">
            <div className="panel-title">
              <Package size={15} />
              <span>Catalog Inventory ({products.length})</span>
            </div>
            <button className="btn" onClick={() => fetchProducts()} disabled={loadingProducts}>
              <RefreshCw size={13} className={loadingProducts ? 'spin-icon' : ''} />
              <span>Sync Data</span>
            </button>
          </div>

          <div className="panel-body">
            {fetchError && (
              <div className="sys-banner error">
                <div className="sys-banner-header">
                  <AlertTriangle size={15} />
                  <span>CONNECTION FAILURE</span>
                </div>
                <div className="sys-banner-detail">{fetchError}</div>
              </div>
            )}

            <div className="table-container">
              <table className="data-table">
                <thead>
                  <tr>
                    <th style={{ width: '50px' }}>ID</th>
                    <th style={{ width: '110px' }}>SKU</th>
                    <th>PRODUCT NAME</th>
                    <th className="num-col">PRICE (UNIT)</th>
                    <th className="num-col" style={{ width: '130px' }}>AVAIL. STOCK</th>
                  </tr>
                </thead>
                <tbody>
                  {products.length === 0 ? (
                    <tr>
                      <td colSpan="5" style={{ textAlign: 'center', color: 'var(--text-secondary)', padding: '2rem' }}>
                        {loadingProducts ? (
                          <div style={{ display: 'inline-flex', alignItems: 'center', gap: '0.5rem' }}>
                            <Loader2 size={14} className="spin-icon" /> Fetching inventory records...
                          </div>
                        ) : (
                          'No product records available in database.'
                        )}
                      </td>
                    </tr>
                  ) : (
                    products.map((p) => {
                      const isRecentlyUpdated = recentUpdatedIds.includes(p.id);
                      const stockRatio = Math.min(Math.max((p.stock / 20) * 100, 0), 100);
                      const stockStatus = p.stock > 5 ? 'ok' : p.stock > 0 ? 'low' : 'out';

                      return (
                        <tr key={p.id} className={isRecentlyUpdated ? 'row-updated' : ''}>
                          <td className="num-col" style={{ textAlign: 'left' }}>#{p.id}</td>
                          <td>
                            <span className="code-tag">{p.sku}</span>
                          </td>
                          <td style={{ fontWeight: 500 }}>{p.name}</td>
                          <td className="num-col">{formatIDR(p.price)}</td>
                          <td className="num-col">
                            <div className="stock-meter-cell">
                              <div className="stock-bar-track">
                                <div
                                  className="stock-bar-fill"
                                  style={{
                                    width: `${stockRatio}%`,
                                    backgroundColor: stockStatus === 'ok' ? 'var(--status-green)' : stockStatus === 'low' ? 'var(--status-yellow)' : 'var(--status-red)'
                                  }}
                                ></div>
                              </div>
                              <span className={`status-badge ${stockStatus}`}>
                                {p.stock}
                              </span>
                            </div>
                          </td>
                        </tr>
                      );
                    })
                  )}
                </tbody>
              </table>
            </div>
          </div>
        </section>

        {/* Right Column: Order Entry Terminal Form */}
        <section className="panel">
          <div className="panel-header">
            <div className="panel-title">
              <ShoppingCart size={15} />
              <span>Order Dispatch Terminal</span>
            </div>
            <div className="code-tag" style={{ color: 'var(--text-secondary)' }}>POST /orders</div>
          </div>

          <div className="panel-body">
            {/* System Status Feedback Banners */}
            {submitSuccess && (
              <div className="sys-banner success">
                <div className="sys-banner-header">
                  <CheckCircle2 size={15} />
                  <span>TRANSACTION CREATED — HTTP 201</span>
                </div>
                <div className="sys-banner-detail">
                  ORDER ID: #{submitSuccess.id} | STATUS: {submitSuccess.status} | TOTAL: {formatIDR(submitSuccess.total_amount)}
                </div>
              </div>
            )}

            {submitError && (
              <div className="sys-banner error">
                <div className="sys-banner-header">
                  <AlertTriangle size={15} />
                  <span>DISPATCH FAILED — {submitError.error}</span>
                </div>
                <div className="sys-banner-detail">{submitError.detail}</div>
              </div>
            )}

            <form onSubmit={handleSubmitOrder}>
              {/* Customer ID */}
              <div className="form-field">
                <label className="form-label" htmlFor="customer_id">Customer Identifier (ID)</label>
                <input
                  id="customer_id"
                  className="input-control input-mono"
                  type="number"
                  min="1"
                  value={customerId}
                  onChange={(e) => setCustomerId(e.target.value)}
                  placeholder="e.g. 1"
                  required
                />
              </div>

              {/* Order Items List */}
              <div className="form-field">
                <label className="form-label">Order Manifest Items</label>
                {items.map((item, idx) => (
                  <div className="item-entry-grid" key={idx}>
                    <select
                      className="select-control"
                      value={item.product_id}
                      onChange={(e) => handleItemChange(idx, 'product_id', e.target.value)}
                      required
                    >
                      <option value="" disabled>Select Target Product</option>
                      {products.map((p) => (
                        <option key={p.id} value={p.id}>
                          {p.name} ({p.sku}) — {formatIDR(p.price)} [Stock: {p.stock}]
                        </option>
                      ))}
                    </select>

                    <input
                      className="input-control input-mono"
                      type="number"
                      min="1"
                      value={item.qty}
                      onChange={(e) => handleItemChange(idx, 'qty', e.target.value)}
                      placeholder="Qty"
                      required
                    />

                    {items.length > 1 ? (
                      <button
                        type="button"
                        className="btn btn-danger"
                        onClick={() => handleRemoveItem(idx)}
                        title="Remove Line"
                        style={{ padding: '0.45rem' }}
                      >
                        <Trash2 size={14} />
                      </button>
                    ) : (
                      <div></div>
                    )}
                  </div>
                ))}
              </div>

              <button
                type="button"
                className="btn"
                onClick={handleAddItem}
                disabled={products.length === 0}
                style={{ width: '100%', marginTop: '0.25rem' }}
              >
                <Plus size={13} />
                <span>Add Item Line</span>
              </button>

              {/* Order Amount Summary Box */}
              <div className="order-summary-box">
                <div className="summary-label">Estimated Total</div>
                <div className="summary-value">{formatIDR(calculateEstimatedTotal())}</div>
              </div>

              {/* Submit Dispatch Button */}
              <button
                type="submit"
                className="btn btn-primary"
                disabled={submitting || products.length === 0}
                style={{ width: '100%', padding: '0.65rem' }}
              >
                {submitting ? (
                  <>
                    <Loader2 size={15} className="spin-icon" /> Executing DB Transaction...
                  </>
                ) : (
                  <>
                    <Layers size={15} /> Dispatch Order Transaction (POST /orders)
                  </>
                )}
              </button>
            </form>
          </div>
        </section>
      </main>
    </div>
  );
}
