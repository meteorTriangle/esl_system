import { useState, useEffect, useCallback, useRef } from 'react';
import axios from 'axios';
import {
  Settings, RefreshCw, Trash2, Plus, MonitorSmartphone, ShoppingCart,
  Pencil, X, Upload, FileText, Layout, Tag, Percent, Eye, QrCode, Camera, Barcode,
} from 'lucide-react';
import LayoutEditor from './LayoutEditor';

const API = '/api/v2';

// ── useMediaQuery hook ────────────────────────────────────────────────────────
function useMediaQuery(query) {
  const [matches, setMatches] = useState(() => {
    if (typeof window !== 'undefined') {
      return window.matchMedia(query).matches;
    }
    return false;
  });

  useEffect(() => {
    const media = window.matchMedia(query);
    const listener = () => setMatches(media.matches);
    media.addEventListener('change', listener);
    return () => media.removeEventListener('change', listener);
  }, [query]);

  return matches;
}

// ── helpers ──────────────────────────────────────────────────────────────────
const api = {
  get:    (path)       => axios.get(`${API}${path}`),
  post:   (path, body) => axios.post(`${API}${path}`, body),
  put:    (path, body) => axios.put(`${API}${path}`, body),
  del:    (path)       => axios.delete(`${API}${path}`),
  upload: (path, fd)   => axios.post(`${API}${path}`, fd, { headers: { 'Content-Type': 'multipart/form-data' } }),
};

const errMsg = e => e.response?.data?.message || e.response?.data?.error || e.message;

// Parse tasesl://MAC/MODEL URI from QR code
const parseTagQR = (raw) => {
  const s = raw.trim();
  if (!s.startsWith('tasesl://')) return null;
  const parts = s.slice('tasesl://'.length).split('/');
  if (parts.length < 2) return null;
  const mac   = parts[0].toUpperCase();
  const model = parts[1];
  if (!/^([0-9A-F]{2}:){5}[0-9A-F]{2}$/.test(mac)) return null;
  return { mac, model };
};

// ── shared UI ─────────────────────────────────────────────────────────────────
function Modal({ title, onClose, wide, children }) {
  return (
    <div className="modal-overlay" onClick={e => e.target === e.currentTarget && onClose()}>
      <div className="modal" style={wide ? { maxWidth: '96vw', width: '1200px' } : {}}>
        <div className="modal-header">
          <h3>{title}</h3>
          <button className="icon-btn" onClick={onClose}><X size={16} /></button>
        </div>
        {children}
      </div>
    </div>
  );
}

function Field({ label, children }) {
  return <div className="fg"><label className="lbl">{label}</label>{children}</div>;
}

function Badge({ status }) {
  const map = {
    online: 'badge-online', offline: 'badge-offline',
    synced: 'badge-synced', pending: 'badge-pending', failed: 'badge-failed',
    BW: 'badge-bw', BWR: 'badge-bwr', BWYR: 'badge-bwyr',
  };
  return <span className={`badge ${map[status] || 'badge-offline'}`}>{status}</span>;
}

// ── App ───────────────────────────────────────────────────────────────────────
const TABS = [
  { id: 'products',  label: 'Products',   icon: ShoppingCart },
  { id: 'tags',      label: 'ESL Tags',   icon: Tag },
  { id: 'layouts',   label: 'Layouts',    icon: Layout },
  { id: 'esl-models',label: 'ESL Models', icon: MonitorSmartphone },
  { id: 'discounts', label: 'Discounts',  icon: Percent },
  { id: 'gateways',  label: 'Gateways',   icon: Settings },
];

export default function App() {
  const [tab, setTab] = useState('products');
  const isMobile = useMediaQuery('(max-width: 639px)');
  const isTablet = useMediaQuery('(min-width: 640px) and (max-width: 1023px)');

  // data
  const [gateways,  setGateways]  = useState([]);
  const [tags,      setTags]      = useState([]);
  const [products,  setProducts]  = useState([]);
  const [layouts,   setLayouts]   = useState([]);
  const [eslModels, setEslModels] = useState([]);
  const [discounts, setDiscounts] = useState([]);
  const [fonts,     setFonts]     = useState([]);

  // modals
  const [editProduct,  setEditProduct]  = useState(null);
  const [editTag,      setEditTag]      = useState(null);
  const [editGateway,  setEditGateway]  = useState(null);
  const [editLayout,   setEditLayout]   = useState(null); // edit metadata
  const [designLayout, setDesignLayout] = useState(null); // full visual editor
  const [editModel,    setEditModel]    = useState(null);
  const [editDiscount, setEditDiscount] = useState(null);
  const [tagPreview,   setTagPreview]   = useState(null); // { mac, loading, data, error }

  // new-item forms
  const emptyProduct  = { name: '', description: '', price: '', original_price: '', barcode: '', stock_status: 'sufficient' };
  const emptyTag      = { mac_address: '', gateway_id: '', product_id: '', template_id: '', esl_model: '' };
  const emptyGateway  = { name: '', ip_address: '' };
  const emptyLayout   = { id: '', name: '', width: '296', height: '152', panel_model: '', layout_config: [] };
  const emptyModel    = { id: '', name: '', width: '296', height: '152', color_mode: 'BW', panel_size: '2.66' };
  const emptyDiscount = { id: '', name: '', description: '', pattern_args: '{}', discount_timeframe: '{}' };

  const [nProduct,  setNProduct]  = useState(emptyProduct);
  const [nTag,      setNTag]      = useState(emptyTag);
  const [qrInput,   setQrInput]   = useState('');
  const [qrScanning, setQrScanning] = useState(false);
  const videoRef = useRef(null);
  const canvasRef = useRef(null);
  const scanIntervalRef = useRef(null);

  // ── Barcode Scanner state ─────────────────────────────────────────────────
  // target: null | 'new_product' | 'edit_product' | 'tag_product'
  const [barcodeScanning, setBarcodeScanning] = useState(false);
  const [barcodeScanTarget, setBarcodeScanTarget] = useState(null);
  const [barcodeError, setBarcodeError] = useState('');
  const barcodeVideoRef = useRef(null);
  const barcodeCanvasRef = useRef(null);
  const barcodeScanIntervalRef = useRef(null);
  const barcodeDetectorRef = useRef(null);
  const [nGateway,  setNGateway]  = useState(emptyGateway);
  const [nLayout,   setNLayout]   = useState(emptyLayout);
  const [nModel,    setNModel]    = useState(emptyModel);
  const [nDiscount, setNDiscount] = useState(emptyDiscount);

  // ── fetch ───────────────────────────────────────────────────────────────────
  const refresh = useCallback(async () => {
    const safeGet = async path => {
      try { const r = await api.get(path); return r.data; }
      catch (e) { console.error(path, e?.response?.status, e?.message); return null; }
    };
    const [gw, tg, pr, ly, em, dc, fn] = await Promise.all([
      safeGet('/gateways'),
      safeGet('/tags'),
      safeGet('/products'),
      safeGet('/layouts'),
      safeGet('/esl-models'),
      safeGet('/discounts'),
      safeGet('/fonts'),
    ]);
    if (gw !== null) setGateways(gw?.items  ?? (Array.isArray(gw) ? gw : []));
    if (tg !== null) setTags(    tg?.items  ?? (Array.isArray(tg) ? tg : []));
    if (pr !== null) setProducts(pr?.items  ?? (Array.isArray(pr) ? pr : []));
    if (ly !== null) setLayouts( ly?.items  ?? (Array.isArray(ly) ? ly : []));
    if (em !== null) setEslModels(em?.items ?? (Array.isArray(em) ? em : []));
    if (dc !== null) setDiscounts(dc?.items ?? (Array.isArray(dc) ? dc : []));
    if (fn !== null) setFonts(Array.isArray(fn) ? fn : fn?.items ?? []);
  }, []);

  // ── QR Camera Scan ───────────────────────────────────────────────────────────
  const startQRScan = async () => {
    setQrScanning(true);
    try {
      const stream = await navigator.mediaDevices.getUserMedia({ 
        video: { 
          facingMode: 'environment',
          width: { ideal: 1280 },
          height: { ideal: 720 }
        } 
      });
      if (videoRef.current) {
        videoRef.current.srcObject = stream;
        await videoRef.current.play();
        // Start scanning loop
        scanIntervalRef.current = setInterval(() => {
          if (videoRef.current && canvasRef.current && videoRef.current.readyState === videoRef.current.HAVE_ENOUGH_DATA) {
            const video = videoRef.current;
            const canvas = canvasRef.current;
            const ctx = canvas.getContext('2d');
            canvas.width = video.videoWidth;
            canvas.height = video.videoHeight;
            ctx.drawImage(video, 0, 0, canvas.width, canvas.height);
            const imageData = ctx.getImageData(0, 0, canvas.width, canvas.height);
            // Dynamically import jsQR
            import('jsqr').then(({ default: jsQR }) => {
              const code = jsQR(imageData.data, imageData.width, imageData.height);
              if (code && code.data) {
                setQrInput(code.data);
                const parsed = parseTagQR(code.data);
                if (parsed) {
                  const matched = eslModels.find(m => m.id === parsed.model);
                  setNTag(t => ({
                    ...t,
                    mac_address: parsed.mac,
                    esl_model: matched ? matched.id : t.esl_model,
                  }));
                }
                stopQRScan();
              }
            });
          }
        }, 300);
      }
    } catch (err) {
      console.error('Camera access error:', err);
      alert('無法存取攝影機：' + err.message);
      setQrScanning(false);
    }
  };

  const stopQRScan = () => {
    if (scanIntervalRef.current) {
      clearInterval(scanIntervalRef.current);
      scanIntervalRef.current = null;
    }
    if (videoRef.current && videoRef.current.srcObject) {
      videoRef.current.srcObject.getTracks().forEach(track => track.stop());
      videoRef.current.srcObject = null;
    }
    setQrScanning(false);
  };

  // ── Barcode Scanner ───────────────────────────────────────────────────────
  const startBarcodeScanning = async (target) => {
    setBarcodeError('');
    setBarcodeScanTarget(target);
    setBarcodeScanning(true);
    try {
      const stream = await navigator.mediaDevices.getUserMedia({
        video: { facingMode: 'environment', width: { ideal: 1920 }, height: { ideal: 1080 } },
      });
      // BarcodeDetector (Chrome/Edge/Android/iOS 16.4+)
      const hasBarcodeDetector = 'BarcodeDetector' in window;
      if (hasBarcodeDetector) {
        barcodeDetectorRef.current = new window.BarcodeDetector({
          formats: ['ean_13', 'ean_8', 'upc_a', 'upc_e', 'code_128', 'code_39', 'itf', 'qr_code'],
        });
      }
      await new Promise(resolve => setTimeout(resolve, 100)); // wait for modal render
      if (barcodeVideoRef.current) {
        barcodeVideoRef.current.srcObject = stream;
        await barcodeVideoRef.current.play();
        barcodeScanIntervalRef.current = setInterval(async () => {
          const video = barcodeVideoRef.current;
          const canvas = barcodeCanvasRef.current;
          if (!video || !canvas || video.readyState < video.HAVE_ENOUGH_DATA) return;
          canvas.width = video.videoWidth;
          canvas.height = video.videoHeight;
          canvas.getContext('2d').drawImage(video, 0, 0);
          try {
            let result = null;
            if (hasBarcodeDetector && barcodeDetectorRef.current) {
              const codes = await barcodeDetectorRef.current.detect(video);
              if (codes.length > 0) result = codes[0].rawValue;
            } else {
              // Fallback: jsQR for QR codes only
              const ctx = canvas.getContext('2d');
              const imageData = ctx.getImageData(0, 0, canvas.width, canvas.height);
              const { default: jsQR } = await import('jsqr');
              const code = jsQR(imageData.data, imageData.width, imageData.height);
              if (code) result = code.data;
            }
            if (result) {
              stopBarcodeScanning();
              handleBarcodeResult(result, target);
            }
          } catch (_) {}
        }, 200);
      }
    } catch (err) {
      console.error('Barcode scan error:', err);
      setBarcodeError('無法存取攝影機：' + err.message);
      setBarcodeScanning(false);
    }
  };

  const stopBarcodeScanning = () => {
    if (barcodeScanIntervalRef.current) {
      clearInterval(barcodeScanIntervalRef.current);
      barcodeScanIntervalRef.current = null;
    }
    if (barcodeVideoRef.current?.srcObject) {
      barcodeVideoRef.current.srcObject.getTracks().forEach(t => t.stop());
      barcodeVideoRef.current.srcObject = null;
    }
    barcodeDetectorRef.current = null;
    setBarcodeScanning(false);
    setBarcodeScanTarget(null);
  };

  const handleBarcodeResult = (code, target) => {
    if (target === 'new_product') {
      setNProduct(p => ({ ...p, barcode: code }));
    } else if (target === 'edit_product') {
      setEditProduct(p => ({ ...p, barcode: code }));
    } else if (target === 'tag_product') {
      // find product by barcode
      const found = products.find(p => p.barcode === code);
      if (found) {
        setNTag(t => ({ ...t, product_id: String(found.id) }));
        setBarcodeFeedback({ code, found });
      } else {
        setBarcodeFeedback({ code, found: null });
      }
    }
  };

  const [barcodeFeedback, setBarcodeFeedback] = useState(null); // { code, found }

  useEffect(() => {
    return () => { stopQRScan(); stopBarcodeScanning(); };
  }, []);

  useEffect(() => {
    refresh();
    const iv = setInterval(refresh, 15000);

    const sse = new EventSource(`${API}/gateways/events`);
    sse.onmessage = e => {
      try {
        const { gateway_id, status } = JSON.parse(e.data);
        setGateways(prev =>
          prev.map(g => g.id === gateway_id
            ? { ...g, status, last_seen_at: status === 'online' ? new Date().toISOString() : g.last_seen_at }
            : g
          )
        );
      } catch (_) {}
    };
    return () => { clearInterval(iv); sse.close(); };
  }, [refresh]);

  // ── Gateway CRUD ────────────────────────────────────────────────────────────
  const createGateway = async e => {
    e.preventDefault();
    try { await api.post('/gateways', nGateway); setNGateway(emptyGateway); refresh(); }
    catch (err) { alert(errMsg(err)); }
  };
  const updateGateway = async e => {
    e.preventDefault();
    try { await api.put(`/gateways/${editGateway.id}`, { name: editGateway.name, ip_address: editGateway.ip_address }); setEditGateway(null); refresh(); }
    catch (err) { alert(errMsg(err)); }
  };
  const deleteGateway = async id => {
    if (!confirm('Delete gateway?')) return;
    try { await api.del(`/gateways/${id}`); refresh(); } catch (err) { alert(errMsg(err)); }
  };

  // ── Tag CRUD ────────────────────────────────────────────────────────────────
  const createTag = async e => {
    e.preventDefault();
    try {
      await api.post('/tags', { ...nTag, product_id: nTag.product_id || undefined });
      setNTag(emptyTag); refresh();
    } catch (err) { alert(errMsg(err)); }
  };
  const updateTag = async e => {
    e.preventDefault();
    try {
      await api.put(`/tags/${editTag.mac_address}`, {
        gateway_id:  editTag.gateway_id,
        product_id:  editTag.product_id || undefined,
        template_id: editTag.template_id,
        esl_model:   editTag.esl_model,
      });
      setEditTag(null); refresh();
    } catch (err) { alert(errMsg(err)); }
  };
  const doTagPreview = async t => {
    setTagPreview({ mac: t.mac_address, loading: true, data: null, error: null });
    const pr = products.find(p => String(p.id) === String(t.product_id));
    const body = {
      data: {
        product_name:           pr?.name           || '',
        product_price:          pr?.price          ? String(pr.price) : '',
        product_original_price: pr?.original_price ? String(pr.original_price) : '',
        product_barcode:        pr?.barcode        || '',
        product_stock_status:   pr?.stock_status   || '',
        product_description:    pr?.description    || '',
      },
    };
    try {
      const res = await api.post(`/layouts/${t.template_id}/preview`, body);
      setTagPreview({ mac: t.mac_address, loading: false, data: res.data, error: null });
    } catch (e) {
      setTagPreview({ mac: t.mac_address, loading: false, data: null, error: e?.response?.data?.message || e.message });
    }
  };

  const deleteTag = async mac => {
    if (!confirm('Delete tag?')) return;
    try { await api.del(`/tags/${mac}`); refresh(); } catch (err) { alert(errMsg(err)); }
  };
  const refreshTag = async mac => {
    try { await api.post(`/tags/${mac}/refresh`, {}); refresh(); }
    catch (err) { alert(errMsg(err)); }
  };

  // ── Product CRUD ─────────────────────────────────────────────────────────────
  const createProduct = async e => {
    e.preventDefault();
    try {
      await api.post('/products', {
        name: nProduct.name, description: nProduct.description,
        price: parseFloat(nProduct.price),
        original_price: nProduct.original_price !== '' ? parseFloat(nProduct.original_price) : 0,
        barcode: nProduct.barcode,
        stock_status: nProduct.stock_status,
      });
      setNProduct(emptyProduct); refresh();
    } catch (err) { alert(errMsg(err)); }
  };
  const updateProduct = async e => {
    e.preventDefault();
    try {
      await api.put(`/products/${editProduct.id}`, {
        name: editProduct.name, description: editProduct.description,
        price: parseFloat(editProduct.price),
        original_price: editProduct.original_price !== '' ? parseFloat(editProduct.original_price) : 0,
        barcode: editProduct.barcode,
        stock_status: editProduct.stock_status,
      });
      setEditProduct(null); refresh();
    } catch (err) { alert(errMsg(err)); }
  };
  const deleteProduct = async id => {
    if (!confirm('Delete product?')) return;
    try { await api.del(`/products/${id}`); refresh(); } catch (err) { alert(errMsg(err)); }
  };

  // ── Layout CRUD ──────────────────────────────────────────────────────────────
  const createLayout = async e => {
    e.preventDefault();
    try {
      await api.post('/layouts', {
        ...nLayout,
        width: parseInt(nLayout.width), height: parseInt(nLayout.height),
        layout_config: [],
      });
      setNLayout(emptyLayout); refresh();
    } catch (err) { alert(errMsg(err)); }
  };
  const saveLayout = async layout => {
    try { await api.put(`/layouts/${layout.id}`, layout); setDesignLayout(null); setEditLayout(null); refresh(); }
    catch (err) { alert(errMsg(err)); }
  };
  const deleteLayout = async id => {
    if (!confirm('Delete layout?')) return;
    try { await api.del(`/layouts/${id}`); refresh(); } catch (err) { alert(errMsg(err)); }
  };

  // ── Font ─────────────────────────────────────────────────────────────────────
  const uploadFont = async e => {
    const file = e.target.files?.[0]; if (!file) return;
    const fd = new FormData(); fd.append('font', file);
    try { await api.upload('/fonts/upload', fd); refresh(); }
    catch (err) { alert(errMsg(err)); }
  };
  const deleteFont = async name => {
    if (!confirm(`Delete font ${name}?`)) return;
    try { await api.del(`/fonts/${name}`); refresh(); } catch (err) { alert(errMsg(err)); }
  };

  // ── ESL Model CRUD ───────────────────────────────────────────────────────────
  const createModel = async e => {
    e.preventDefault();
    try {
      await api.post('/esl-models', { ...nModel, width: parseInt(nModel.width), height: parseInt(nModel.height) });
      setNModel(emptyModel); refresh();
    } catch (err) { alert(errMsg(err)); }
  };
  const updateModel = async e => {
    e.preventDefault();
    try {
      await api.put(`/esl-models/${editModel.id}`, { name: editModel.name, width: parseInt(editModel.width), height: parseInt(editModel.height), color_mode: editModel.color_mode, panel_size: editModel.panel_size });
      setEditModel(null); refresh();
    } catch (err) { alert(errMsg(err)); }
  };
  const deleteModel = async id => {
    if (!confirm('Delete ESL Model?')) return;
    try { await api.del(`/esl-models/${id}`); refresh(); } catch (err) { alert(errMsg(err)); }
  };

  // ── Discount CRUD ────────────────────────────────────────────────────────────
  const createDiscount = async e => {
    e.preventDefault();
    try { await api.post('/discounts', nDiscount); setNDiscount(emptyDiscount); refresh(); }
    catch (err) { alert(errMsg(err)); }
  };
  const updateDiscount = async e => {
    e.preventDefault();
    try { await api.put(`/discounts/${editDiscount.id}`, editDiscount); setEditDiscount(null); refresh(); }
    catch (err) { alert(errMsg(err)); }
  };
  const deleteDiscount = async id => {
    if (!confirm('Delete discount?')) return;
    try { await api.del(`/discounts/${id}`); refresh(); } catch (err) { alert(errMsg(err)); }
  };

  // ── font list helper (API returns array of strings or FontInfo objects) ───────
  const fontNames = fonts.map(f => (typeof f === 'string' ? f : f.filename));

  // ============================================================================
  return (
    <>
      <header>
        <div>
          <h1>TAS ESL Manager <span style={{ fontWeight: 300, color: '#6b7280', fontSize: '0.85rem' }}>v2</span></h1>
          <p>Electronic Shelf Label Management System</p>
        </div>
        <nav className="nav-tabs">
          {TABS.map(({ id, label, icon: Icon }) => (
            <button key={id} className={`nav-tab${tab === id ? ' active' : ''}`} onClick={() => setTab(id)}>
              <Icon size={isMobile ? 14 : 16} />
              <span className={isMobile ? 'hide-mobile' : ''}>{label}</span>
            </button>
          ))}
        </nav>
      </header>

      {/* ── PRODUCTS ─────────────────────────────────────────────────────────── */}
      {tab === 'products' && (
        <section>
          <div className="card">
            <h3>Add Product</h3>
            <form onSubmit={createProduct}>
              <div className="form-grid" style={{ gridTemplateColumns: '2fr 2fr 1fr 1fr' }}>
                <div><label className="lbl">Name *</label><input placeholder="Product name" value={nProduct.name} onChange={e => setNProduct({ ...nProduct, name: e.target.value })} required /></div>
                <div><label className="lbl">Description</label><input placeholder="Short description" value={nProduct.description} onChange={e => setNProduct({ ...nProduct, description: e.target.value })} /></div>
                <div><label className="lbl">Price *</label><input type="number" step="0.01" placeholder="0.00" value={nProduct.price} onChange={e => setNProduct({ ...nProduct, price: e.target.value })} required /></div>
                <div><label className="lbl">Original Price</label><input type="number" step="0.01" placeholder="0.00" value={nProduct.original_price} onChange={e => setNProduct({ ...nProduct, original_price: e.target.value })} /></div>
              </div>
              <div className="form-grid" style={{ gridTemplateColumns: '1fr 1fr', marginTop: 0 }}>
                <div>
                  <label className="lbl">Barcode</label>
                  <div style={{ display: 'flex', gap: '0.4rem' }}>
                    <input style={{ flex: 1 }} placeholder="EAN / UPC" value={nProduct.barcode} onChange={e => setNProduct({ ...nProduct, barcode: e.target.value })} />
                    <button type="button" title="掃描條碼" className="secondary" style={{ padding: '0 0.65rem', minHeight: 44 }} onClick={() => startBarcodeScanning('new_product')}>
                      <Barcode size={16} />
                    </button>
                  </div>
                </div>
                <div><label className="lbl">Stock Status</label>
                  <select value={nProduct.stock_status} onChange={e => setNProduct({ ...nProduct, stock_status: e.target.value })}>
                    <option value="sufficient">Sufficient</option>
                    <option value="low">Low</option>
                    <option value="out_of_stock">Out of Stock</option>
                  </select>
                </div>
              </div>
              <button type="submit" style={{ marginTop: '0.5rem' }}><Plus size={14} />Add Product</button>
            </form>
          </div>

          {isMobile ? (
            <div style={{ display: 'flex', flexDirection: 'column', gap: '0.6rem' }}>
              {products.length === 0
                ? <div style={{ textAlign: 'center', color: '#9ca3af', padding: '2rem', fontSize: '0.9rem' }}>No products yet.</div>
                : products.map(p => {
                  const linked = tags.filter(t => t.product_id === String(p.id)).length;
                  return (
                    <div key={p.id} className="card" style={{ padding: '0.75rem 1rem', margin: 0 }}>
                      <div style={{ display: 'flex', justifyContent: 'space-between', alignItems: 'flex-start', marginBottom: '0.4rem' }}>
                        <div>
                          <span style={{ fontWeight: 700, fontSize: '1rem' }}>{p.name}</span>
                          <span style={{ marginLeft: '0.5rem', color: '#9ca3af', fontSize: '0.75rem' }}>#{p.id}</span>
                        </div>
                        <div className="actions" style={{ gap: '0.3rem' }}>
                          <button className="icon-btn" onClick={() => setEditProduct({ ...p, price: String(p.price), original_price: p.original_price > 0 ? String(p.original_price) : '' })}><Pencil size={14} /></button>
                          <button className="icon-btn danger" onClick={() => deleteProduct(p.id)}><Trash2 size={14} /></button>
                        </div>
                      </div>
                      {p.description && <div style={{ color: '#6b7280', fontSize: '0.82rem', marginBottom: '0.4rem' }}>{p.description}</div>}
                      <div style={{ display: 'flex', flexWrap: 'wrap', gap: '0.5rem 1.2rem', fontSize: '0.83rem' }}>
                        <span>💰 <strong>${p.price?.toFixed(2)}</strong>{p.original_price > 0 && <span style={{ color: '#9ca3af', textDecoration: 'line-through', marginLeft: 4 }}>${p.original_price.toFixed(2)}</span>}</span>
                        {p.barcode && <span style={{ fontFamily: 'monospace' }}>🔖 {p.barcode}</span>}
                        <span><Badge status={p.stock_status || 'sufficient'} /></span>
                        <span style={{ color: '#6b7280' }}>🏷 {linked} tag{linked !== 1 ? 's' : ''}</span>
                      </div>
                    </div>
                  );
                })}
            </div>
          ) : (
            <div className="table-wrap">
              <table>
                <thead><tr><th>#</th><th>Name</th><th>Description</th><th>Price</th><th>Orig.</th><th>Barcode</th><th>Stock</th><th>Linked Tags</th><th>Actions</th></tr></thead>
                <tbody>
                  {products.length === 0
                    ? <tr className="empty-row"><td colSpan="9">No products yet.</td></tr>
                    : products.map(p => {
                      const linked = tags.filter(t => t.product_id === String(p.id)).length;
                      return (
                        <tr key={p.id}>
                          <td className="mono">{p.id}</td>
                          <td><strong>{p.name}</strong></td>
                          <td style={{ color: '#6b7280', fontSize: '0.85em' }}>{p.description || '—'}</td>
                          <td><strong>${p.price?.toFixed(2)}</strong></td>
                          <td>{p.original_price > 0 ? `$${p.original_price.toFixed(2)}` : '—'}</td>
                          <td className="mono">{p.barcode || '—'}</td>
                          <td><Badge status={p.stock_status || 'sufficient'} /></td>
                          <td>{linked}</td>
                          <td><div className="actions">
                            <button className="icon-btn" onClick={() => setEditProduct({ ...p, price: String(p.price), original_price: p.original_price > 0 ? String(p.original_price) : '' })}><Pencil size={13} /></button>
                            <button className="icon-btn danger" onClick={() => deleteProduct(p.id)}><Trash2 size={13} /></button>
                          </div></td>
                        </tr>
                      );
                    })}
                </tbody>
              </table>
            </div>
          )}

          {editProduct && (
            <Modal title={`Edit Product #${editProduct.id} — ${editProduct.name}`} onClose={() => setEditProduct(null)}>
              <form onSubmit={updateProduct}>
                <Field label="Name"><input value={editProduct.name} onChange={e => setEditProduct({ ...editProduct, name: e.target.value })} required /></Field>
                <Field label="Description"><input value={editProduct.description || ''} onChange={e => setEditProduct({ ...editProduct, description: e.target.value })} /></Field>
                <div style={{ display: 'flex', gap: '0.75rem' }}>
                  <div style={{ flex: 1 }}><Field label="Price"><input type="number" step="0.01" value={editProduct.price} onChange={e => setEditProduct({ ...editProduct, price: e.target.value })} required /></Field></div>
                  <div style={{ flex: 1 }}><Field label="Original Price"><input type="number" step="0.01" value={editProduct.original_price} onChange={e => setEditProduct({ ...editProduct, original_price: e.target.value })} /></Field></div>
                </div>
                <Field label="Barcode">
                  <div style={{ display: 'flex', gap: '0.4rem' }}>
                    <input style={{ flex: 1 }} value={editProduct.barcode || ''} onChange={e => setEditProduct({ ...editProduct, barcode: e.target.value })} />
                    <button type="button" title="掃描條碼" className="secondary" style={{ padding: '0 0.65rem', minHeight: 44 }} onClick={() => startBarcodeScanning('edit_product')}>
                      <Barcode size={16} />
                    </button>
                  </div>
                </Field>
                <Field label="Stock Status">
                  <select value={editProduct.stock_status} onChange={e => setEditProduct({ ...editProduct, stock_status: e.target.value })}>
                    <option value="sufficient">Sufficient</option><option value="low">Low</option><option value="out_of_stock">Out of Stock</option>
                  </select>
                </Field>
                <div className="modal-footer">
                  <button type="button" className="secondary" onClick={() => setEditProduct(null)}>Cancel</button>
                  <button type="submit">Save</button>
                </div>
              </form>
            </Modal>
          )}
        </section>
      )}

      {/* ── ESL TAGS ─────────────────────────────────────────────────────────── */}
      {tab === 'tags' && (
        <section>
          <div className="card">
            <h3>Bind New Tag</h3>

            {/* QR Code URI parser */}
            <div style={{ marginBottom: '0.9rem', padding: '0.7rem 0.9rem', background: '#f0fdf4', border: '1px solid #86efac', borderRadius: 8 }}>
              <div style={{ display: 'flex', gap: '0.6rem', alignItems: 'center' }}>
                <QrCode size={18} style={{ color: '#16a34a', flexShrink: 0 }} />
                <div style={{ flex: 1 }}>
                  <div style={{ fontSize: '0.75rem', fontWeight: 600, color: '#15803d', marginBottom: 4 }}>掃描 / 貼上 QR Code 內容自動填入</div>
                  <div style={{ display: 'flex', gap: '0.5rem' }}>
                    <input
                      style={{ flex: 1, padding: '4px 8px', border: '1px solid #86efac', borderRadius: 6, fontFamily: 'monospace', fontSize: '0.82rem' }}
                      placeholder="tasesl://AA:BB:CC:DD:EE:FF/TESL0266BW-T90"
                      value={qrInput}
                      onChange={e => {
                        const v = e.target.value;
                        setQrInput(v);
                        const parsed = parseTagQR(v);
                        if (parsed) {
                          const matched = eslModels.find(m => m.id === parsed.model);
                          setNTag(t => ({
                            ...t,
                            mac_address: parsed.mac,
                            esl_model: matched ? matched.id : t.esl_model,
                          }));
                        }
                      }}
                    />
                    <button type="button"
                      style={{ padding: '4px 10px', background: '#2563eb', color: '#fff', border: 'none', borderRadius: 6, fontSize: '0.8rem', cursor: 'pointer', display: 'flex', alignItems: 'center', gap: 4 }}
                      onClick={startQRScan}>
                      <Camera size={14} />
                      掃描
                    </button>
                    <button type="button"
                      style={{ padding: '4px 10px', background: '#16a34a', color: '#fff', border: 'none', borderRadius: 6, fontSize: '0.8rem', cursor: 'pointer' }}
                      onClick={() => { setQrInput(''); setNTag(emptyTag); }}>
                      清除
                    </button>
                  </div>
                  {qrInput && !parseTagQR(qrInput) && (
                    <div style={{ fontSize: '0.72rem', color: '#dc2626', marginTop: 3 }}>格式錯誤，請確認為 tasesl://MAC/型號 格式</div>
                  )}
                  {qrInput && parseTagQR(qrInput) && (
                    <div style={{ fontSize: '0.72rem', color: '#16a34a', marginTop: 3 }}>
                      ✓ MAC: <b>{parseTagQR(qrInput).mac}</b> &nbsp;|&nbsp; 型號: <b>{parseTagQR(qrInput).model}</b>
                      {!eslModels.find(m => m.id === parseTagQR(qrInput).model) && <span style={{ color: '#f59e0b' }}> （型號未在系統中，請手動選擇）</span>}
                    </div>
                  )}
                </div>
              </div>
            </div>

            <form onSubmit={createTag}>
              <div className="form-grid" style={{ gridTemplateColumns: '2fr 1fr 2fr 2fr 2fr' }}>
                <div><label className="lbl">MAC Address *</label><input placeholder="AA:BB:CC:DD:EE:FF" value={nTag.mac_address} onChange={e => setNTag({ ...nTag, mac_address: e.target.value })} required /></div>
                <div><label className="lbl">Gateway *</label>
                  <select value={nTag.gateway_id} onChange={e => setNTag({ ...nTag, gateway_id: e.target.value })} required>
                    <option value="">Select…</option>
                    {gateways.map(gw => <option key={gw.id} value={gw.id}>{gw.name}</option>)}
                  </select>
                </div>
                <div><label className="lbl">ESL Model *</label>
                  <select value={nTag.esl_model} onChange={e => setNTag({ ...nTag, esl_model: e.target.value })} required>
                    <option value="">Select model…</option>
                    {eslModels.map(m => <option key={m.id} value={m.id}>{m.id} ({m.width}×{m.height})</option>)}
                  </select>
                </div>
                <div><label className="lbl">Layout *</label>
                  <select value={nTag.template_id} onChange={e => setNTag({ ...nTag, template_id: e.target.value })} required>
                    <option value="">Select layout…</option>
                    {layouts.map(l => <option key={l.id} value={l.id}>{l.name || l.id}</option>)}
                  </select>
                </div>
                <div>
                  <label className="lbl">Product</label>
                  <div style={{ display: 'flex', gap: '0.4rem' }}>
                    <select style={{ flex: 1 }} value={nTag.product_id} onChange={e => { setNTag({ ...nTag, product_id: e.target.value }); setBarcodeFeedback(null); }}>
                      <option value="">No product</option>
                      {products.map(p => <option key={p.id} value={p.id}>{p.name}{p.barcode ? ` (${p.barcode})` : ''}</option>)}
                    </select>
                    <button type="button" title="掃描商品條碼選擇商品" className="secondary" style={{ padding: '0 0.65rem', minHeight: 44, flexShrink: 0 }} onClick={() => { setBarcodeFeedback(null); startBarcodeScanning('tag_product'); }}>
                      <Barcode size={16} />
                    </button>
                  </div>
                  {barcodeFeedback && (
                    <div style={{ marginTop: '0.35rem', fontSize: '0.75rem', padding: '0.3rem 0.6rem', borderRadius: 5,
                      background: barcodeFeedback.found ? '#f0fdf4' : '#fef2f2',
                      color: barcodeFeedback.found ? '#16a34a' : '#dc2626',
                      border: `1px solid ${barcodeFeedback.found ? '#86efac' : '#fca5a5'}` }}>
                      {barcodeFeedback.found
                        ? <>✓ 已選擇商品：<b>{barcodeFeedback.found.name}</b> (條碼：{barcodeFeedback.code})</>
                        : <>✗ 找不到條碼 <b>{barcodeFeedback.code}</b> 對應的商品，請手動選擇</>}
                    </div>
                  )}
                </div>
              </div>
              <button type="submit" style={{ marginTop: '0.5rem' }}><Plus size={14} />Bind Tag</button>
            </form>
          </div>

          {isMobile ? (
            <div style={{ display: 'flex', flexDirection: 'column', gap: '0.6rem' }}>
              {tags.length === 0
                ? <div style={{ textAlign: 'center', color: '#9ca3af', padding: '2rem', fontSize: '0.9rem' }}>No tags yet.</div>
                : tags.map(t => {
                  const gw = gateways.find(g => g.id === t.gateway_id);
                  const pr = products.find(p => String(p.id) === String(t.product_id));
                  const ly = layouts.find(l => l.id === t.template_id);
                  return (
                    <div key={t.mac_address} className="card" style={{ padding: '0.75rem 1rem', margin: 0 }}>
                      <div style={{ display: 'flex', justifyContent: 'space-between', alignItems: 'flex-start', marginBottom: '0.35rem' }}>
                        <span style={{ fontFamily: 'monospace', fontWeight: 700, fontSize: '0.88rem', wordBreak: 'break-all' }}>{t.mac_address}</span>
                        <div className="actions" style={{ gap: '0.25rem', flexShrink: 0, marginLeft: '0.5rem' }}>
                          <button className="icon-btn" title="Edit" onClick={() => setEditTag({ ...t, product_id: t.product_id || '', esl_model: t.esl_model_id || '' })}><Pencil size={14} /></button>
                          <button className="icon-btn" title="Preview" onClick={() => doTagPreview(t)} disabled={!t.template_id}><Eye size={14} /></button>
                          <button className="icon-btn" title="Refresh" onClick={() => refreshTag(t.mac_address)}><RefreshCw size={14} /></button>
                          <button className="icon-btn danger" onClick={() => deleteTag(t.mac_address)}><Trash2 size={14} /></button>
                        </div>
                      </div>
                      <div style={{ display: 'flex', flexWrap: 'wrap', gap: '0.3rem 1rem', fontSize: '0.82rem', color: '#374151' }}>
                        <span>📦 {pr ? pr.name : <span style={{ color: '#9ca3af' }}>No product</span>}</span>
                        <span>📡 {gw ? gw.name : <span style={{ color: '#9ca3af' }}>No GW</span>}</span>
                        <span>🖼 {ly ? ly.name || ly.id : <span style={{ color: '#9ca3af' }}>No layout</span>}</span>
                        {t.esl_model_id && <span style={{ fontFamily: 'monospace', color: '#6b7280' }}>{t.esl_model_id}</span>}
                        {t.battery_voltage && <span>🔋 {t.battery_voltage}V</span>}
                        <span><Badge status={t.sync_status || 'pending'} /></span>
                      </div>
                      {t.last_heartbeat_at && <div style={{ marginTop: '0.3rem', fontSize: '0.75rem', color: '#9ca3af' }}>Last seen: {new Date(t.last_heartbeat_at).toLocaleString()}</div>}
                    </div>
                  );
                })}
            </div>
          ) : (
            <div className="table-wrap">
              <table>
                <thead><tr><th>MAC</th><th>ESL Model</th><th>Layout</th><th>Product</th><th>Gateway</th><th>Battery</th><th>Sync</th><th>Last Heartbeat</th><th>Actions</th></tr></thead>
                <tbody>
                  {tags.length === 0
                    ? <tr className="empty-row"><td colSpan="9">No tags yet.</td></tr>
                    : tags.map(t => {
                      const gw = gateways.find(g => g.id === t.gateway_id);
                      const pr = products.find(p => String(p.id) === String(t.product_id));
                      const ly = layouts.find(l => l.id === t.template_id);
                      return (
                        <tr key={t.mac_address}>
                          <td className="mono" style={{ fontWeight: 600 }}>{t.mac_address}</td>
                          <td className="mono">{t.esl_model_id || '—'}</td>
                          <td>{ly ? ly.name || ly.id : t.template_id || '—'}</td>
                          <td>{pr ? pr.name : '—'}</td>
                          <td>{gw ? gw.name : '—'}</td>
                          <td>{t.battery_voltage ? `${t.battery_voltage}V` : '—'}</td>
                          <td><Badge status={t.sync_status || 'pending'} /></td>
                          <td style={{ fontSize: '0.8em', color: '#6b7280' }}>{t.last_heartbeat_at ? new Date(t.last_heartbeat_at).toLocaleString() : '—'}</td>
                          <td><div className="actions">
                            <button className="icon-btn" title="Edit" onClick={() => setEditTag({ ...t, product_id: t.product_id || '', esl_model: t.esl_model_id || '' })}><Pencil size={13} /></button>
                            <button className="icon-btn" title="Preview" onClick={() => doTagPreview(t)} disabled={!t.template_id}><Eye size={13} /></button>
                            <button className="icon-btn" title="Refresh" onClick={() => refreshTag(t.mac_address)}><RefreshCw size={13} /></button>
                            <button className="icon-btn danger" onClick={() => deleteTag(t.mac_address)}><Trash2 size={13} /></button>
                          </div></td>
                        </tr>
                      );
                    })}
                </tbody>
              </table>
            </div>
          )}

          {editTag && (
            <Modal title={`Edit Tag — ${editTag.mac_address}`} onClose={() => setEditTag(null)}>
              <form onSubmit={updateTag}>
                <Field label="Gateway">
                  <select value={editTag.gateway_id} onChange={e => setEditTag({ ...editTag, gateway_id: e.target.value })} required>
                    <option value="">Select…</option>
                    {gateways.map(gw => <option key={gw.id} value={gw.id}>{gw.name}</option>)}
                  </select>
                </Field>
                <Field label="ESL Model">
                  <select value={editTag.esl_model} onChange={e => setEditTag({ ...editTag, esl_model: e.target.value })} required>
                    <option value="">Select model…</option>
                    {eslModels.map(m => <option key={m.id} value={m.id}>{m.id} ({m.width}×{m.height})</option>)}
                  </select>
                </Field>
                <Field label="Layout">
                  <select value={editTag.template_id} onChange={e => setEditTag({ ...editTag, template_id: e.target.value })} required>
                    <option value="">Select layout…</option>
                    {layouts.map(l => <option key={l.id} value={l.id}>{l.name || l.id}</option>)}
                  </select>
                </Field>
                <Field label="Product">
                  <select value={editTag.product_id} onChange={e => setEditTag({ ...editTag, product_id: e.target.value })}>
                    <option value="">No product</option>
                    {products.map(p => <option key={p.id} value={p.id}>{p.name}</option>)}
                  </select>
                </Field>
                <div className="modal-footer">
                  <button type="button" className="secondary" onClick={() => setEditTag(null)}>Cancel</button>
                  <button type="submit">Save</button>
                </div>
              </form>
            </Modal>
          )}

          {tagPreview && (
            <Modal title={`Tag Preview — ${tagPreview.mac}`} onClose={() => setTagPreview(null)}>
              {tagPreview.loading && <p style={{ textAlign:'center', color:'#6b7280' }}>Rendering…</p>}
              {tagPreview.error   && <p style={{ color:'#ef4444' }}>{tagPreview.error}</p>}
              {tagPreview.data && (
                <div style={{ textAlign:'center' }}>
                  <p style={{ fontSize:'0.78rem', color:'#6b7280', marginBottom:'0.5rem' }}>
                    {tagPreview.data.color_mode} — {tagPreview.data.width}×{tagPreview.data.height}
                  </p>
                  <img
                    alt="ESL preview"
                    src={`data:image/png;base64,${tagPreview.data.data}`}
                    style={{ imageRendering:'pixelated', maxWidth:'100%', border:'1px solid #d1d5db', borderRadius:6 }}
                  />
                </div>
              )}
            </Modal>
          )}
        </section>
      )}

      {/* ── LAYOUTS ──────────────────────────────────────────────────────────── */}
      {tab === 'layouts' && (
        <section>
          {/* Font management inline */}
          <div className="card">
            <h3>Font Management</h3>
            <div style={{ display: 'flex', gap: '0.75rem', alignItems: 'center', flexWrap: 'wrap' }}>
              <label style={{ cursor: 'pointer', display: 'inline-flex', alignItems: 'center', gap: '0.4rem', padding: '0.45rem 0.9rem', background: '#10b981', color: '#fff', borderRadius: 6, fontSize: '0.875rem', fontWeight: 500 }}>
                <Upload size={14} /> Upload Font
                <input type="file" accept=".ttf,.otf" onChange={uploadFont} style={{ display: 'none' }} />
              </label>
              <span style={{ fontSize: '0.8rem', color: '#6b7280' }}>.ttf / .otf</span>
              {fontNames.map(f => (
                <span key={f} style={{ display: 'inline-flex', alignItems: 'center', gap: '0.4rem', background: '#f3f4f6', padding: '0.3rem 0.6rem', borderRadius: 4, fontSize: '0.82rem' }}>
                  <FileText size={13} />{f}
                  <button className="icon-btn" style={{ padding: '1px 3px', border: 'none', background: 'none', color: '#ef4444', cursor: 'pointer' }} onClick={() => deleteFont(f)}><X size={12} /></button>
                </span>
              ))}
            </div>
          </div>

          <div className="card">
            <h3>Create Layout</h3>
            <form onSubmit={createLayout}>
              <div className="form-grid" style={{ gridTemplateColumns: '2fr 1fr 1fr 2fr' }}>
                <div><label className="lbl">Layout ID *</label><input placeholder="e.g. price-tag-266" value={nLayout.id} onChange={e => setNLayout({ ...nLayout, id: e.target.value })} required /></div>
                <div><label className="lbl">Name</label><input placeholder="Display name" value={nLayout.name} onChange={e => setNLayout({ ...nLayout, name: e.target.value })} /></div>
                <div><label className="lbl">Width (px) *</label><input type="number" value={nLayout.width} onChange={e => setNLayout({ ...nLayout, width: e.target.value })} required /></div>
                <div><label className="lbl">Height (px) *</label><input type="number" value={nLayout.height} onChange={e => setNLayout({ ...nLayout, height: e.target.value })} required /></div>
              </div>
              <div className="form-grid" style={{ gridTemplateColumns: '2fr 1fr', marginTop: 0 }}>
                <div><label className="lbl">Panel Model (ESL Model ID)</label>
                  <select value={nLayout.panel_model} onChange={e => setNLayout({ ...nLayout, panel_model: e.target.value, width: String(eslModels.find(m => m.id === e.target.value)?.width || nLayout.width), height: String(eslModels.find(m => m.id === e.target.value)?.height || nLayout.height) })}>
                    <option value="">Manual entry</option>
                    {eslModels.map(m => <option key={m.id} value={m.id}>{m.id} ({m.width}×{m.height}, {m.color_mode})</option>)}
                  </select>
                </div>
              </div>
              <button type="submit" style={{ marginTop: '0.5rem' }}><Plus size={14} />Create Layout</button>
            </form>
          </div>

          {isMobile ? (
            <div style={{ display: 'flex', flexDirection: 'column', gap: '0.6rem' }}>
              {layouts.length === 0
                ? <div style={{ textAlign: 'center', color: '#9ca3af', padding: '2rem', fontSize: '0.9rem' }}>No layouts yet.</div>
                : layouts.map(l => (
                  <div key={l.id} className="card" style={{ padding: '0.75rem 1rem', margin: 0 }}>
                    <div style={{ display: 'flex', justifyContent: 'space-between', alignItems: 'center' }}>
                      <div>
                        <span style={{ fontWeight: 700 }}>{l.name || l.id}</span>
                        {l.name && <span style={{ color: '#9ca3af', marginLeft: 6, fontSize: '0.75rem', fontFamily: 'monospace' }}>#{l.id}</span>}
                      </div>
                      <div className="actions" style={{ gap: '0.3rem' }}>
                        <button className="icon-btn" title="Visual Editor" onClick={() => setDesignLayout(l)}><Pencil size={14} /></button>
                        <button className="icon-btn danger" onClick={() => deleteLayout(l.id)}><Trash2 size={14} /></button>
                      </div>
                    </div>
                    <div style={{ marginTop: '0.35rem', display: 'flex', flexWrap: 'wrap', gap: '0.3rem 1rem', fontSize: '0.82rem', color: '#6b7280' }}>
                      <span style={{ fontFamily: 'monospace' }}>📐 {l.width} × {l.height}</span>
                      {l.panel_model && <span>🖥 {l.panel_model}</span>}
                      <span>🧩 {l.layout_config?.length ?? 0} element{(l.layout_config?.length ?? 0) !== 1 ? 's' : ''}</span>
                    </div>
                  </div>
                ))}
            </div>
          ) : (
            <div className="table-wrap">
              <table>
                <thead><tr><th>ID</th><th>Name</th><th>Resolution</th><th>Panel Model</th><th>Elements</th><th>Actions</th></tr></thead>
                <tbody>
                  {layouts.length === 0
                    ? <tr className="empty-row"><td colSpan="6">No layouts yet.</td></tr>
                    : layouts.map(l => (
                      <tr key={l.id}>
                        <td className="mono">{l.id}</td>
                        <td>{l.name || '—'}</td>
                        <td className="mono">{l.width} × {l.height}</td>
                        <td>{l.panel_model || '—'}</td>
                        <td>{l.layout_config?.length ?? 0}</td>
                        <td><div className="actions">
                          <button className="icon-btn" title="Visual Editor" onClick={() => setDesignLayout(l)}><Pencil size={13} /></button>
                          <button className="icon-btn danger" onClick={() => deleteLayout(l.id)}><Trash2 size={13} /></button>
                        </div></td>
                      </tr>
                    ))}
                </tbody>
              </table>
            </div>
          )}

          {designLayout && (
            <Modal title={`Layout Editor — ${designLayout.name || designLayout.id}`} onClose={() => setDesignLayout(null)} wide>
              <LayoutEditor
                layout={designLayout}
                fonts={fontNames}
                onSave={saveLayout}
                onCancel={() => setDesignLayout(null)}
              />
            </Modal>
          )}
        </section>
      )}

      {/* ── ESL MODELS ───────────────────────────────────────────────────────── */}
      {tab === 'esl-models' && (
        <section>
          <div className="card">
            <h3>Add ESL Model</h3>
            <form onSubmit={createModel}>
              <div className="form-grid" style={{ gridTemplateColumns: '2fr 2fr 1fr 1fr 1fr 1fr' }}>
                <div><label className="lbl">Model ID *</label><input placeholder="ESL-2.66-BW" value={nModel.id} onChange={e => setNModel({ ...nModel, id: e.target.value })} required /></div>
                <div><label className="lbl">Name *</label><input placeholder="Display name" value={nModel.name} onChange={e => setNModel({ ...nModel, name: e.target.value })} required /></div>
                <div><label className="lbl">Width *</label><input type="number" value={nModel.width} onChange={e => setNModel({ ...nModel, width: e.target.value })} required /></div>
                <div><label className="lbl">Height *</label><input type="number" value={nModel.height} onChange={e => setNModel({ ...nModel, height: e.target.value })} required /></div>
                <div><label className="lbl">Color Mode *</label>
                  <select value={nModel.color_mode} onChange={e => setNModel({ ...nModel, color_mode: e.target.value })}>
                    <option value="BW">BW</option><option value="BWR">BWR</option><option value="BWYR">BWYR</option>
                  </select>
                </div>
                <div><label className="lbl">Panel Size (in)</label><input placeholder="2.66" value={nModel.panel_size} onChange={e => setNModel({ ...nModel, panel_size: e.target.value })} /></div>
              </div>
              <button type="submit" style={{ marginTop: '0.5rem' }}><Plus size={14} />Add Model</button>
            </form>
          </div>

          {isMobile ? (
            <div style={{ display: 'flex', flexDirection: 'column', gap: '0.6rem' }}>
              {eslModels.length === 0
                ? <div style={{ textAlign: 'center', color: '#9ca3af', padding: '2rem', fontSize: '0.9rem' }}>No ESL models yet.</div>
                : eslModels.map(m => (
                  <div key={m.id} className="card" style={{ padding: '0.75rem 1rem', margin: 0 }}>
                    <div style={{ display: 'flex', justifyContent: 'space-between', alignItems: 'center' }}>
                      <div>
                        <span style={{ fontWeight: 700 }}>{m.name}</span>
                        <span style={{ color: '#9ca3af', marginLeft: 6, fontSize: '0.75rem', fontFamily: 'monospace' }}>{m.id}</span>
                      </div>
                      <div className="actions" style={{ gap: '0.3rem' }}>
                        <button className="icon-btn" onClick={() => setEditModel({ ...m, width: String(m.width), height: String(m.height) })}><Pencil size={14} /></button>
                        <button className="icon-btn danger" onClick={() => deleteModel(m.id)}><Trash2 size={14} /></button>
                      </div>
                    </div>
                    <div style={{ marginTop: '0.35rem', display: 'flex', flexWrap: 'wrap', gap: '0.3rem 1rem', fontSize: '0.82rem', color: '#6b7280' }}>
                      <span style={{ fontFamily: 'monospace' }}>📐 {m.width} × {m.height}</span>
                      <span><Badge status={m.color_mode} /></span>
                      {m.panel_size && <span>📏 {m.panel_size}"</span>}
                    </div>
                  </div>
                ))}
            </div>
          ) : (
            <div className="table-wrap">
              <table>
                <thead><tr><th>ID</th><th>Name</th><th>Resolution</th><th>Color Mode</th><th>Panel Size</th><th>Actions</th></tr></thead>
                <tbody>
                  {eslModels.length === 0
                    ? <tr className="empty-row"><td colSpan="6">No ESL models yet.</td></tr>
                    : eslModels.map(m => (
                      <tr key={m.id}>
                        <td className="mono">{m.id}</td>
                        <td>{m.name}</td>
                        <td className="mono">{m.width} × {m.height}</td>
                        <td><Badge status={m.color_mode} /></td>
                        <td>{m.panel_size}"</td>
                        <td><div className="actions">
                          <button className="icon-btn" onClick={() => setEditModel({ ...m, width: String(m.width), height: String(m.height) })}><Pencil size={13} /></button>
                          <button className="icon-btn danger" onClick={() => deleteModel(m.id)}><Trash2 size={13} /></button>
                        </div></td>
                      </tr>
                    ))}
                </tbody>
              </table>
            </div>
          )}

          {editModel && (
            <Modal title={`Edit ESL Model — ${editModel.id}`} onClose={() => setEditModel(null)}>
              <form onSubmit={updateModel}>
                <Field label="Name"><input value={editModel.name} onChange={e => setEditModel({ ...editModel, name: e.target.value })} required /></Field>
                <div style={{ display: 'flex', gap: '0.75rem' }}>
                  <div style={{ flex: 1 }}><Field label="Width"><input type="number" value={editModel.width} onChange={e => setEditModel({ ...editModel, width: e.target.value })} required /></Field></div>
                  <div style={{ flex: 1 }}><Field label="Height"><input type="number" value={editModel.height} onChange={e => setEditModel({ ...editModel, height: e.target.value })} required /></Field></div>
                </div>
                <Field label="Color Mode">
                  <select value={editModel.color_mode} onChange={e => setEditModel({ ...editModel, color_mode: e.target.value })}>
                    <option value="BW">BW</option><option value="BWR">BWR</option><option value="BWYR">BWYR</option>
                  </select>
                </Field>
                <Field label="Panel Size (inches)"><input value={editModel.panel_size} onChange={e => setEditModel({ ...editModel, panel_size: e.target.value })} /></Field>
                <div className="modal-footer">
                  <button type="button" className="secondary" onClick={() => setEditModel(null)}>Cancel</button>
                  <button type="submit">Save</button>
                </div>
              </form>
            </Modal>
          )}
        </section>
      )}

      {/* ── DISCOUNTS ────────────────────────────────────────────────────────── */}
      {tab === 'discounts' && (
        <section>
          <div className="card">
            <h3>Add Discount Pattern</h3>
            <form onSubmit={createDiscount}>
              <div className="form-grid" style={{ gridTemplateColumns: '1fr 1fr 2fr' }}>
                <div><label className="lbl">ID *</label><input placeholder="e.g. SUMMER2026" value={nDiscount.id} onChange={e => setNDiscount({ ...nDiscount, id: e.target.value })} required /></div>
                <div><label className="lbl">Name *</label><input placeholder="Display name" value={nDiscount.name} onChange={e => setNDiscount({ ...nDiscount, name: e.target.value })} required /></div>
                <div><label className="lbl">Description</label><input placeholder="Optional description" value={nDiscount.description} onChange={e => setNDiscount({ ...nDiscount, description: e.target.value })} /></div>
              </div>
              <div className="form-grid" style={{ gridTemplateColumns: '1fr 1fr', marginTop: 0 }}>
                <div><label className="lbl">Pattern Args (JSON)</label><input placeholder='{"rate":0.1}' value={nDiscount.pattern_args} onChange={e => setNDiscount({ ...nDiscount, pattern_args: e.target.value })} /></div>
                <div><label className="lbl">Timeframe (JSON)</label><input placeholder='{"start":"2026-06-01","end":"2026-06-30"}' value={nDiscount.discount_timeframe} onChange={e => setNDiscount({ ...nDiscount, discount_timeframe: e.target.value })} /></div>
              </div>
              <button type="submit" style={{ marginTop: '0.5rem' }}><Plus size={14} />Add Discount</button>
            </form>
          </div>

          <div className="table-wrap">
            <table>
              <thead><tr><th>ID</th><th>Name</th><th>Description</th><th>Pattern Args</th><th>Timeframe</th><th>Actions</th></tr></thead>
              <tbody>
                {discounts.length === 0
                  ? <tr className="empty-row"><td colSpan="6">No discount patterns yet.</td></tr>
                  : discounts.map(d => (
                    <tr key={d.id}>
                      <td className="mono">{d.id}</td>
                      <td><strong>{d.name}</strong></td>
                      <td style={{ color: '#6b7280', fontSize: '0.85em' }}>{d.description || '—'}</td>
                      <td className="mono" style={{ fontSize: '0.8em' }}>{d.pattern_args || '—'}</td>
                      <td className="mono" style={{ fontSize: '0.8em' }}>{d.discount_timeframe || '—'}</td>
                      <td><div className="actions">
                        <button className="icon-btn" onClick={() => setEditDiscount({ ...d })}><Pencil size={13} /></button>
                        <button className="icon-btn danger" onClick={() => deleteDiscount(d.id)}><Trash2 size={13} /></button>
                      </div></td>
                    </tr>
                  ))}
              </tbody>
            </table>
          </div>

          {editDiscount && (
            <Modal title={`Edit Discount — ${editDiscount.id}`} onClose={() => setEditDiscount(null)}>
              <form onSubmit={updateDiscount}>
                <Field label="Name"><input value={editDiscount.name} onChange={e => setEditDiscount({ ...editDiscount, name: e.target.value })} required /></Field>
                <Field label="Description"><input value={editDiscount.description || ''} onChange={e => setEditDiscount({ ...editDiscount, description: e.target.value })} /></Field>
                <Field label="Pattern Args (JSON)"><input value={editDiscount.pattern_args || ''} onChange={e => setEditDiscount({ ...editDiscount, pattern_args: e.target.value })} /></Field>
                <Field label="Timeframe (JSON)"><input value={editDiscount.discount_timeframe || ''} onChange={e => setEditDiscount({ ...editDiscount, discount_timeframe: e.target.value })} /></Field>
                <div className="modal-footer">
                  <button type="button" className="secondary" onClick={() => setEditDiscount(null)}>Cancel</button>
                  <button type="submit">Save</button>
                </div>
              </form>
            </Modal>
          )}
        </section>
      )}

      {/* ── GATEWAYS ─────────────────────────────────────────────────────────── */}
      {tab === 'gateways' && (
        <section>
          <div className="card">
            <h3>Register Gateway</h3>
            <form onSubmit={createGateway}>
              <div className="form-grid">
                <div><label className="lbl">Name *</label><input placeholder="Zone A" value={nGateway.name} onChange={e => setNGateway({ ...nGateway, name: e.target.value })} required /></div>
                <div><label className="lbl">IP Address *</label><input placeholder="192.168.1.100" value={nGateway.ip_address} onChange={e => setNGateway({ ...nGateway, ip_address: e.target.value })} required /></div>
              </div>
              <button type="submit" style={{ marginTop: '0.5rem' }}><Plus size={14} />Add Gateway</button>
            </form>
          </div>

          <div className="table-wrap">
            <table>
              <thead><tr><th>UUID</th><th>Name</th><th>IP</th><th>Status</th><th>Last Seen</th><th>Actions</th></tr></thead>
              <tbody>
                {gateways.length === 0
                  ? <tr className="empty-row"><td colSpan="6">No gateways yet.</td></tr>
                  : gateways.map(gw => (
                    <tr key={gw.id}>
                      <td className="mono" style={{ fontSize: '11px' }}>{gw.id}</td>
                      <td><strong>{gw.name}</strong></td>
                      <td className="mono">{gw.ip_address}</td>
                      <td><Badge status={gw.status} /></td>
                      <td style={{ fontSize: '0.82em', color: '#6b7280' }}>{gw.last_seen_at ? new Date(gw.last_seen_at).toLocaleString() : 'Never'}</td>
                      <td><div className="actions">
                        <button className="icon-btn" onClick={() => setEditGateway({ ...gw })}><Pencil size={13} /></button>
                        <button className="icon-btn danger" onClick={() => deleteGateway(gw.id)}><Trash2 size={13} /></button>
                      </div></td>
                    </tr>
                  ))}
              </tbody>
            </table>
          </div>

          {editGateway && (
            <Modal title={`Edit Gateway — ${editGateway.id}`} onClose={() => setEditGateway(null)}>
              <form onSubmit={updateGateway}>
                <Field label="Name"><input value={editGateway.name} onChange={e => setEditGateway({ ...editGateway, name: e.target.value })} required /></Field>
                <Field label="IP Address"><input value={editGateway.ip_address} onChange={e => setEditGateway({ ...editGateway, ip_address: e.target.value })} required /></Field>
                <div className="modal-footer">
                  <button type="button" className="secondary" onClick={() => setEditGateway(null)}>Cancel</button>
                  <button type="submit">Save</button>
                </div>
              </form>
            </Modal>
          )}
        </section>
      )}

      {/* QR Scanner Modal */}
      {qrScanning && (
        <div className="modal-overlay" onClick={stopQRScan}>
          <div 
            onClick={e => e.stopPropagation()} 
            style={{ 
              background: '#000', 
              borderRadius: 12, 
              overflow: 'hidden', 
              maxWidth: '90vw', 
              maxHeight: '90vh',
              position: 'relative',
              display: 'flex',
              flexDirection: 'column'
            }}
          >
            <button 
              onClick={stopQRScan}
              style={{
                position: 'absolute',
                top: 12,
                right: 12,
                zIndex: 10,
                background: 'rgba(0,0,0,0.7)',
                color: '#fff',
                border: 'none',
                borderRadius: 8,
                width: 40,
                height: 40,
                display: 'flex',
                alignItems: 'center',
                justifyContent: 'center',
                cursor: 'pointer',
                backdropFilter: 'blur(4px)'
              }}
            >
              <X size={24} />
            </button>

            <div style={{ position: 'relative', background: '#000', minHeight: 400, display: 'flex', alignItems: 'center', justifyContent: 'center' }}>
              <video 
                ref={videoRef} 
                style={{ 
                  maxWidth: '100%',
                  maxHeight: '80vh',
                  display: 'block',
                  objectFit: 'contain'
                }} 
                playsInline 
                autoPlay
                muted
              />
              <canvas ref={canvasRef} style={{ display: 'none' }} />
              
              <div style={{ position: 'absolute', top: 0, left: 0, right: 0, bottom: 0, background: 'rgba(0,0,0,0.5)', pointerEvents: 'none' }}>
                <div style={{ 
                  position: 'absolute', 
                  top: '50%', 
                  left: '50%', 
                  width: 280, 
                  height: 280, 
                  transform: 'translate(-50%, -50%)', 
                  boxShadow: '0 0 0 9999px rgba(0,0,0,0.6)',
                  borderRadius: 12
                }} />
              </div>
              
              <div style={{ position: 'absolute', top: '50%', left: '50%', width: 280, height: 280, transform: 'translate(-50%, -50%)', pointerEvents: 'none' }}>
                <div style={{ position: 'absolute', top: -4, left: -4, width: 40, height: 40, borderTop: '6px solid #22c55e', borderLeft: '6px solid #22c55e', borderRadius: '8px 0 0 0' }} />
                <div style={{ position: 'absolute', top: -4, right: -4, width: 40, height: 40, borderTop: '6px solid #22c55e', borderRight: '6px solid #22c55e', borderRadius: '0 8px 0 0' }} />
                <div style={{ position: 'absolute', bottom: -4, left: -4, width: 40, height: 40, borderBottom: '6px solid #22c55e', borderLeft: '6px solid #22c55e', borderRadius: '0 0 0 8px' }} />
                <div style={{ position: 'absolute', bottom: -4, right: -4, width: 40, height: 40, borderBottom: '6px solid #22c55e', borderRight: '6px solid #22c55e', borderRadius: '0 0 8px 0' }} />
                <div style={{ 
                  position: 'absolute', 
                  top: 0, 
                  left: 0, 
                  right: 0, 
                  height: 3, 
                  background: 'linear-gradient(90deg, transparent, #22c55e, transparent)', 
                  animation: 'scan 2s ease-in-out infinite',
                  boxShadow: '0 0 10px rgba(34, 197, 94, 0.9)'
                }} />
              </div>
              
              <div style={{ 
                position: 'absolute', 
                bottom: 20, 
                left: 20, 
                right: 20, 
                background: 'rgba(0,0,0,0.85)', 
                color: '#fff', 
                padding: '12px 16px', 
                borderRadius: 8, 
                fontSize: '1rem', 
                textAlign: 'center',
                fontWeight: 500,
                backdropFilter: 'blur(8px)',
                border: '1px solid rgba(34, 197, 94, 0.3)'
              }}>
                <Camera size={20} style={{ verticalAlign: 'middle', marginRight: 8 }} />
                將 QR Code 對準綠色框內進行掃描
              </div>
            </div>
          </div>
        </div>
      )}

      {/* ── Barcode Scanner Modal ─────────────────────────────────────────── */}
      {barcodeScanning && (
        <div className="modal-overlay" onClick={stopBarcodeScanning}>
          <div
            onClick={e => e.stopPropagation()}
            style={{
              background: '#000',
              borderRadius: 12,
              overflow: 'hidden',
              width: '100%',
              maxWidth: 520,
              position: 'relative',
              display: 'flex',
              flexDirection: 'column',
            }}
          >
            {/* Close button */}
            <button
              onClick={stopBarcodeScanning}
              style={{
                position: 'absolute', top: 12, right: 12, zIndex: 10,
                background: 'rgba(0,0,0,0.7)', color: '#fff', border: 'none',
                borderRadius: 8, width: 40, height: 40, display: 'flex',
                alignItems: 'center', justifyContent: 'center', cursor: 'pointer',
                backdropFilter: 'blur(4px)',
              }}
            >
              <X size={20} />
            </button>

            {/* Title */}
            <div style={{ padding: '14px 16px 10px', background: 'rgba(0,0,0,0.8)', color: '#fff', display: 'flex', alignItems: 'center', gap: 8, fontSize: '0.9rem', fontWeight: 600 }}>
              <Barcode size={18} style={{ color: '#f59e0b' }} />
              {barcodeScanTarget === 'tag_product' ? '掃描商品條碼以選擇商品' : '掃描商品條碼'}
            </div>

            {/* Video area */}
            <div style={{ position: 'relative', background: '#111', display: 'flex', alignItems: 'center', justifyContent: 'center', minHeight: 280 }}>
              <video
                ref={barcodeVideoRef}
                style={{ width: '100%', maxHeight: '60vh', display: 'block', objectFit: 'cover' }}
                playsInline
                autoPlay
                muted
              />
              <canvas ref={barcodeCanvasRef} style={{ display: 'none' }} />

              {/* Barcode scan frame — horizontal rectangle */}
              <div style={{ position: 'absolute', inset: 0, display: 'flex', alignItems: 'center', justifyContent: 'center', pointerEvents: 'none' }}>
                <div style={{ position: 'relative', width: '80%', height: 90 }}>
                  {/* dark mask */}
                  <div style={{ position: 'fixed', inset: 0, boxShadow: '0 0 0 9999px rgba(0,0,0,0.55)', pointerEvents: 'none' }} />
                  {/* corners */}
                  {[['top','left'],['top','right'],['bottom','left'],['bottom','right']].map(([v,h]) => (
                    <div key={v+h} style={{
                      position: 'absolute', [v]: -3, [h]: -3,
                      width: 28, height: 28,
                      borderTop: v === 'top' ? '4px solid #f59e0b' : 'none',
                      borderBottom: v === 'bottom' ? '4px solid #f59e0b' : 'none',
                      borderLeft: h === 'left' ? '4px solid #f59e0b' : 'none',
                      borderRight: h === 'right' ? '4px solid #f59e0b' : 'none',
                      borderRadius: v === 'top' && h === 'left' ? '6px 0 0 0' : v === 'top' && h === 'right' ? '0 6px 0 0' : v === 'bottom' && h === 'left' ? '0 0 0 6px' : '0 0 6px 0',
                    }} />
                  ))}
                  {/* scan line */}
                  <div style={{
                    position: 'absolute', top: 0, left: 0, right: 0, height: 2,
                    background: 'linear-gradient(90deg, transparent, #f59e0b, transparent)',
                    animation: 'scan 1.5s ease-in-out infinite',
                    boxShadow: '0 0 8px rgba(245,158,11,0.9)',
                  }} />
                </div>
              </div>
            </div>

            {/* Error */}
            {barcodeError && (
              <div style={{ background: '#fef2f2', color: '#dc2626', padding: '10px 16px', fontSize: '0.82rem' }}>
                ⚠ {barcodeError}
              </div>
            )}

            {/* Hint */}
            <div style={{
              padding: '10px 16px', background: 'rgba(0,0,0,0.85)', color: '#d1d5db',
              fontSize: '0.8rem', textAlign: 'center',
            }}>
              <span style={{ color: '#f59e0b', fontWeight: 600 }}>EAN-13 · EAN-8 · UPC-A · Code-128</span> 等格式
              <br />
              <span style={{ fontSize: '0.73rem', opacity: 0.7 }}>
                {('BarcodeDetector' in window) ? '✓ 使用系統原生條碼偵測' : '⚠ 瀏覽器不支援原生條碼偵測，僅支援 QR Code'}
              </span>
            </div>
          </div>
        </div>
      )}
    </>
  );
}
