import { useState, useEffect } from 'react';
import axios from 'axios';
import { Settings, RefreshCw, Trash2, Plus, MonitorSmartphone, ShoppingCart, Pencil, X, Upload, FileText, Edit } from 'lucide-react';
import TemplateEditor from './TemplateEditor';

const API_BASE = 'http://10.7.0.200:8086/api/v1';

function Modal({ title, onClose, children }) {
  return (
    <div style={{
      position: 'fixed', inset: 0, background: 'rgba(0,0,0,0.45)',
      display: 'flex', alignItems: 'center', justifyContent: 'center', zIndex: 1000
    }}>
      <div style={{
        background: '#fff', borderRadius: '8px', padding: '1.5rem',
        minWidth: '360px', maxWidth: '90vw', width: 'auto',
        maxHeight: '90vh', overflowY: 'auto',
        boxShadow: '0 8px 32px rgba(0,0,0,0.2)'
      }}>
        <div style={{ display: 'flex', justifyContent: 'space-between', alignItems: 'center', marginBottom: '1.2rem' }}>
          <h3 style={{ margin: 0, fontSize: '1.05rem' }}>{title}</h3>
          <button onClick={onClose} style={{ background: 'none', border: 'none', cursor: 'pointer', padding: '4px' }}>
            <X size={18} />
          </button>
        </div>
        {children}
      </div>
    </div>
  );
}

const inputStyle = { width: '100%', padding: '0.5rem', border: '1px solid #e5e7eb', borderRadius: '4px', boxSizing: 'border-box', fontSize: '0.9rem' };
const labelStyle = { display: 'block', marginBottom: '0.35rem', fontSize: '0.8rem', color: '#374151', fontWeight: 500 };
const fg = { marginBottom: '0.85rem' };
const cancelBtn = { background: '#f3f4f6', color: '#374151', border: 'none', padding: '0.5rem 1rem', borderRadius: '4px', cursor: 'pointer' };

export default function App() {
  const [activeTab, setActiveTab] = useState('products');
  const [gateways, setGateways] = useState([]);
  const [tags, setTags] = useState([]);
  const [products, setProducts] = useState([]);
  const [templates, setTemplates] = useState([]);
  const [fonts, setFonts] = useState([]);

  const [editProduct, setEditProduct] = useState(null);
  const [editTag, setEditTag] = useState(null);
  const [editGateway, setEditGateway] = useState(null);
  const [editTemplate, setEditTemplate] = useState(null);
  const [designTemplate, setDesignTemplate] = useState(null); // 用於可視化設計

  const [newGateway, setNewGateway] = useState({ name: '', ip_address: '' });
  const [newTag, setNewTag] = useState({ mac_address: '', gateway_id: '', product_id: '', template_id: 'default', screen_size: '2.9', color_type: 'bwr' });
  const [newProduct, setNewProduct] = useState({ id: '', name: '', price: '' });
  const [newTemplate, setNewTemplate] = useState({ 
    name: '', 
    width: '296', 
    height: '152', 
    color_mode: 'BW', 
    panel_model: '', 
    font_family: 'NotoSansSC-Regular.ttf',
    layout_config: '[]' 
  });

  const fetchData = async () => {
    try {
      const [gwRes, tgRes, prRes, tmRes, fnRes] = await Promise.all([
        axios.get(`${API_BASE}/gateways`),
        axios.get(`${API_BASE}/tags`),
        axios.get(`${API_BASE}/products`),
        axios.get(`${API_BASE}/templates`),
        axios.get(`${API_BASE}/fonts`),
      ]);
      setGateways(gwRes.data || []);
      setTags(tgRes.data || []);
      setProducts(prRes.data || []);
      setTemplates(tmRes.data || []);
      setFonts(fnRes.data || []);
    } catch (err) { console.error(err); }
  };

  useEffect(() => {
    fetchData();
    const iv = setInterval(fetchData, 10000);

    // SSE：即時接收 gateway 狀態變更
    const sse = new EventSource(`${API_BASE}/gateways/events`);
    sse.onmessage = (e) => {
      try {
        const { gateway_id, status } = JSON.parse(e.data);
        setGateways(prev => prev.map(gw =>
          gw.id === gateway_id ? { ...gw, status, last_seen_at: status === 'online' ? new Date().toISOString() : gw.last_seen_at } : gw
        ));
      } catch (_) {}
    };
    sse.onerror = () => { /* 斷線後瀏覽器會自動重連 */ };

    return () => { clearInterval(iv); sse.close(); };
  }, []);

  // Gateway
  const addGateway = async (e) => {
    e.preventDefault();
    try { await axios.post(`${API_BASE}/gateways`, newGateway); setNewGateway({ name: '', ip_address: '' }); fetchData(); }
    catch (err) { alert('Failed: ' + (err.response?.data?.error || err.message)); }
  };
  const saveGateway = async (e) => {
    e.preventDefault();
    try { await axios.put(`${API_BASE}/gateways/${editGateway.id}`, { name: editGateway.name, ip_address: editGateway.ip_address }); setEditGateway(null); fetchData(); }
    catch (err) { alert('Failed: ' + (err.response?.data?.error || err.message)); }
  };
  const deleteGateway = async (id) => { if (window.confirm('Delete gateway?')) { await axios.delete(`${API_BASE}/gateways/${id}`); fetchData(); } };

  // Tag
  const addTag = async (e) => {
    e.preventDefault();
    try { await axios.post(`${API_BASE}/tags`, { ...newTag, product_id: newTag.product_id || null }); setNewTag({ mac_address: '', gateway_id: '', product_id: '', template_id: 'default', screen_size: '2.9', color_type: 'bwr' }); fetchData(); }
    catch (err) { alert('Failed: ' + (err.response?.data?.error || err.message)); }
  };
  const saveTag = async (e) => {
    e.preventDefault();
    try { await axios.put(`${API_BASE}/tags/${editTag.mac_address}`, { gateway_id: editTag.gateway_id, product_id: editTag.product_id || null, screen_size: editTag.screen_size, color_type: editTag.color_type, template_id: editTag.template_id }); setEditTag(null); fetchData(); }
    catch (err) { alert('Failed: ' + (err.response?.data?.error || err.message)); }
  };
  const deleteTag = async (mac) => { if (window.confirm('Delete tag?')) { await axios.delete(`${API_BASE}/tags/${mac}`); fetchData(); } };
  const refreshTag = async (mac) => {
    try { await axios.post(`${API_BASE}/tags/${mac}/refresh`); alert('Refresh sent!'); fetchData(); }
    catch (err) { alert('Refresh failed: ' + (err.response?.data?.error || err.message)); }
  };

  // Product
  const addProduct = async (e) => {
    e.preventDefault();
    try { await axios.post(`${API_BASE}/products`, { ...newProduct, price: parseFloat(newProduct.price) }); setNewProduct({ id: '', name: '', price: '' }); fetchData(); }
    catch (err) { alert('Failed: ' + (err.response?.data?.error || err.message)); }
  };
  const saveProduct = async (e) => {
    e.preventDefault();
    try {
      await axios.put(`${API_BASE}/products/${editProduct.id}`, {
        name: editProduct.name,
        price: parseFloat(editProduct.price),
        original_price: editProduct.original_price !== '' ? parseFloat(editProduct.original_price) : null,
        barcode: editProduct.barcode || '',
        stock_status: editProduct.stock_status || 'sufficient',
      });
      setEditProduct(null); fetchData();
    } catch (err) { alert('Failed: ' + (err.response?.data?.error || err.message)); }
  };
  const deleteProduct = async (id) => { if (window.confirm('Delete product?')) { await axios.delete(`${API_BASE}/products/${id}`); fetchData(); } };

  // Template
  const addTemplate = async (e) => {
    e.preventDefault();
    try {
      await axios.post(`${API_BASE}/templates`, { 
        ...newTemplate, 
        width: parseInt(newTemplate.width), 
        height: parseInt(newTemplate.height) 
      }); 
      setNewTemplate({ name: '', width: '296', height: '152', color_mode: 'BW', panel_model: '', font_family: 'NotoSansSC-Regular.ttf', layout_config: '[]' }); 
      fetchData(); 
    } catch (err) { alert('Failed: ' + (err.response?.data?.error || err.message)); }
  };
  const saveTemplate = async (template) => {
    try {
      await axios.put(`${API_BASE}/templates/${template.id}`, {
        name: template.name,
        width: parseInt(template.width),
        height: parseInt(template.height),
        color_mode: template.color_mode,
        panel_model: template.panel_model,
        font_family: template.font_family,
        layout_config: template.layout_config,
      });
      setEditTemplate(null); 
      setDesignTemplate(null);
      fetchData();
    } catch (err) { alert('Failed: ' + (err.response?.data?.error || err.message)); }
  };
  const deleteTemplate = async (id) => { if (window.confirm('Delete template?')) { await axios.delete(`${API_BASE}/templates/${id}`); fetchData(); } };

  // Font
  const uploadFont = async (e) => {
    const file = e.target.files?.[0];
    if (!file) return;
    const formData = new FormData();
    formData.append('font', file);
    try {
      await axios.post(`${API_BASE}/fonts/upload`, formData, { headers: { 'Content-Type': 'multipart/form-data' } });
      alert('Font uploaded successfully!');
      fetchData();
    } catch (err) { alert('Upload failed: ' + (err.response?.data?.error || err.message)); }
  };
  const deleteFont = async (filename) => { 
    if (window.confirm(`Delete font ${filename}?`)) { 
      try {
        await axios.delete(`${API_BASE}/fonts/${filename}`); 
        fetchData(); 
      } catch (err) { alert('Delete failed: ' + (err.response?.data?.error || err.message)); }
    } 
  };


  return (
    <>
      <header>
        <div>
          <h1>TAS ESL Manager</h1>
          <p style={{ color: '#6b7280', margin: 0, fontSize: '0.875rem' }}>Electronic Shelf Label Management</p>
        </div>
        <div className="nav-tabs">
          <button className={`nav-tab ${activeTab === 'products' ? 'active' : ''}`} onClick={() => setActiveTab('products')}>
            <ShoppingCart size={16} style={{ display: 'inline', marginRight: '4px', verticalAlign: 'middle' }} /> Products
          </button>
          <button className={`nav-tab ${activeTab === 'tags' ? 'active' : ''}`} onClick={() => setActiveTab('tags')}>
            <Settings size={16} style={{ display: 'inline', marginRight: '4px', verticalAlign: 'middle' }} /> ESL Tags
          </button>
          <button className={`nav-tab ${activeTab === 'templates' ? 'active' : ''}`} onClick={() => setActiveTab('templates')}>
            <FileText size={16} style={{ display: 'inline', marginRight: '4px', verticalAlign: 'middle' }} /> Templates
          </button>
          <button className={`nav-tab ${activeTab === 'gateways' ? 'active' : ''}`} onClick={() => setActiveTab('gateways')}>
            <MonitorSmartphone size={16} style={{ display: 'inline', marginRight: '4px', verticalAlign: 'middle' }} /> Gateways
          </button>
        </div>
      </header>

      {/* ── PRODUCTS ── */}
      {activeTab === 'products' && (
        <section>
          <div className="card">
            <h3>Add New Product</h3>
            <form onSubmit={addProduct}>
              <div className="form-grid">
                <input placeholder="SKU / ID (e.g., ITEM001)" value={newProduct.id} onChange={e => setNewProduct({ ...newProduct, id: e.target.value })} required />
                <input placeholder="Product Name" value={newProduct.name} onChange={e => setNewProduct({ ...newProduct, name: e.target.value })} required />
                <input type="number" step="0.01" placeholder="Price" value={newProduct.price} onChange={e => setNewProduct({ ...newProduct, price: e.target.value })} required />
              </div>
              <button type="submit"><Plus size={14} style={{ display: 'inline', verticalAlign: 'middle' }} /> Add Product</button>
            </form>
          </div>
          <div className="table-container">
            <table>
              <thead><tr><th>SKU / ID</th><th>Name</th><th>Price</th><th>Original Price</th><th>Stock</th><th>Tags</th><th>Actions</th></tr></thead>
              <tbody>
                {products.length === 0
                  ? <tr><td colSpan="7" style={{ textAlign: 'center', color: '#9ca3af' }}>No products.</td></tr>
                  : products.map(p => {
                    const linked = tags.filter(t => t.product_id === p.id).length;
                    return (
                      <tr key={p.id}>
                        <td style={{ fontFamily: 'monospace', fontSize: '12px' }}>{p.id}</td>
                        <td>{p.name}</td>
                        <td><strong>${p.price}</strong></td>
                        <td>{p.original_price != null ? `$${p.original_price}` : '—'}</td>
                        <td>{p.stock_status || 'sufficient'}</td>
                        <td>{linked}</td>
                        <td>
                          <button title="Edit" style={{ marginRight: '0.4rem' }} onClick={() => setEditProduct({ ...p, price: String(p.price), original_price: p.original_price != null ? String(p.original_price) : '' })}>
                            <Pencil size={14} />
                          </button>
                          <button className="danger" onClick={() => deleteProduct(p.id)}><Trash2 size={14} /></button>
                        </td>
                      </tr>
                    );
                  })}
              </tbody>
            </table>
          </div>
          {editProduct && (
            <Modal title={`Edit Product — ${editProduct.id}`} onClose={() => setEditProduct(null)}>
              <form onSubmit={saveProduct}>
                <div style={fg}><label style={labelStyle}>Name</label><input style={inputStyle} value={editProduct.name} onChange={e => setEditProduct({ ...editProduct, name: e.target.value })} required /></div>
                <div style={fg}><label style={labelStyle}>Price</label><input style={inputStyle} type="number" step="0.01" value={editProduct.price} onChange={e => setEditProduct({ ...editProduct, price: e.target.value })} required /></div>
                <div style={fg}><label style={labelStyle}>Original Price (optional)</label><input style={inputStyle} type="number" step="0.01" placeholder="Leave blank if none" value={editProduct.original_price} onChange={e => setEditProduct({ ...editProduct, original_price: e.target.value })} /></div>
                <div style={fg}><label style={labelStyle}>Barcode</label><input style={inputStyle} value={editProduct.barcode || ''} onChange={e => setEditProduct({ ...editProduct, barcode: e.target.value })} /></div>
                <div style={fg}>
                  <label style={labelStyle}>Stock Status</label>
                  <select style={inputStyle} value={editProduct.stock_status || 'sufficient'} onChange={e => setEditProduct({ ...editProduct, stock_status: e.target.value })}>
                    <option value="sufficient">Sufficient</option>
                    <option value="low">Low</option>
                    <option value="out_of_stock">Out of Stock</option>
                  </select>
                </div>
                <div style={{ display: 'flex', gap: '0.5rem', justifyContent: 'flex-end', marginTop: '1rem' }}>
                  <button type="button" style={cancelBtn} onClick={() => setEditProduct(null)}>Cancel</button>
                  <button type="submit">Save Changes</button>
                </div>
              </form>
            </Modal>
          )}
        </section>
      )}

      {/* ── TAGS ── */}
      {activeTab === 'tags' && (
        <section>
          <div className="card">
            <h3>Bind New ESL Tag</h3>
            <form onSubmit={addTag}>
              <div className="form-grid" style={{ gridTemplateColumns: '1fr 1fr 1fr 1fr' }}>
                <div><label style={labelStyle}>MAC Address</label><input placeholder="AA:BB:CC:DD:EE:FF" value={newTag.mac_address} onChange={e => setNewTag({ ...newTag, mac_address: e.target.value })} required /></div>
                <div>
                  <label style={labelStyle}>Gateway</label>
                  <select style={inputStyle} value={newTag.gateway_id} onChange={e => setNewTag({ ...newTag, gateway_id: e.target.value })} required>
                    <option value="">Select Gateway</option>
                    {gateways.map(gw => <option key={gw.id} value={gw.id}>{gw.name} ({gw.status})</option>)}
                  </select>
                </div>
                <div>
                  <label style={labelStyle}>Product (Optional)</label>
                  <select style={inputStyle} value={newTag.product_id} onChange={e => setNewTag({ ...newTag, product_id: e.target.value })}>
                    <option value="">No Product</option>
                    {products.map(p => <option key={p.id} value={p.id}>{p.name}</option>)}
                  </select>
                </div>
                <div>
                  <label style={labelStyle}>Screen Size / Color</label>
                  <div style={{ display: 'flex', gap: '0.5rem' }}>
                    <input placeholder="e.g. 2.9" value={newTag.screen_size} onChange={e => setNewTag({ ...newTag, screen_size: e.target.value })} required />
                    <input placeholder="e.g. bwr" value={newTag.color_type} onChange={e => setNewTag({ ...newTag, color_type: e.target.value })} required />
                  </div>
                </div>
              </div>
              <button type="submit"><Plus size={14} style={{ display: 'inline', verticalAlign: 'middle' }} /> Bind Tag</button>
            </form>
          </div>
          <div className="table-container">
            <table>
              <thead><tr><th>MAC Address</th><th>Product</th><th>Screen</th><th>Gateway</th><th>Battery</th><th>Sync Status</th><th>Actions</th></tr></thead>
              <tbody>
                {tags.length === 0
                  ? <tr><td colSpan="7" style={{ textAlign: 'center', color: '#9ca3af' }}>No tags.</td></tr>
                  : tags.map(tag => {
                    const gw = gateways.find(g => g.id === tag.gateway_id);
                    const pr = products.find(p => p.id === tag.product_id);
                    return (
                      <tr key={tag.mac_address}>
                        <td style={{ fontFamily: 'monospace', fontSize: '12px', fontWeight: 'bold' }}>{tag.mac_address}</td>
                        <td>{pr ? pr.name : '—'}</td>
                        <td>{tag.screen_size}" ({tag.color_type})</td>
                        <td>{gw ? gw.name : tag.gateway_id}</td>
                        <td>{tag.battery_voltage ? `${tag.battery_voltage}V` : 'Unknown'}</td>
                        <td><span className={`status-badge status-${tag.sync_status}`}>{tag.sync_status?.toUpperCase() || 'PENDING'}</span></td>
                        <td>
                          <button title="Edit" style={{ marginRight: '0.4rem' }} onClick={() => setEditTag({ ...tag, product_id: tag.product_id || '' })}><Pencil size={14} /></button>
                          <button title="Refresh" style={{ marginRight: '0.4rem' }} onClick={() => refreshTag(tag.mac_address)}><RefreshCw size={14} /></button>
                          <button className="danger" onClick={() => deleteTag(tag.mac_address)}><Trash2 size={14} /></button>
                        </td>
                      </tr>
                    );
                  })}
              </tbody>
            </table>
          </div>
          {editTag && (
            <Modal title={`Edit Tag — ${editTag.mac_address}`} onClose={() => setEditTag(null)}>
              <form onSubmit={saveTag}>
                <div style={fg}>
                  <label style={labelStyle}>Gateway</label>
                  <select style={inputStyle} value={editTag.gateway_id} onChange={e => setEditTag({ ...editTag, gateway_id: e.target.value })} required>
                    <option value="">Select Gateway</option>
                    {gateways.map(gw => <option key={gw.id} value={gw.id}>{gw.name} ({gw.status})</option>)}
                  </select>
                </div>
                <div style={fg}>
                  <label style={labelStyle}>Linked Product</label>
                  <select style={inputStyle} value={editTag.product_id} onChange={e => setEditTag({ ...editTag, product_id: e.target.value })}>
                    <option value="">No Product</option>
                    {products.map(p => <option key={p.id} value={p.id}>{p.name}</option>)}
                  </select>
                </div>
                <div style={{ display: 'flex', gap: '0.75rem' }}>
                  <div style={{ ...fg, flex: 1 }}><label style={labelStyle}>Screen Size (in)</label><input style={inputStyle} value={editTag.screen_size} onChange={e => setEditTag({ ...editTag, screen_size: e.target.value })} required /></div>
                  <div style={{ ...fg, flex: 1 }}>
                    <label style={labelStyle}>Color Type</label>
                    <select style={inputStyle} value={editTag.color_type} onChange={e => setEditTag({ ...editTag, color_type: e.target.value })}>
                      <option value="bw">BW (Black &amp; White)</option>
                      <option value="bwr">BWR (Black, White &amp; Red)</option>
                    </select>
                  </div>
                </div>
                <div style={fg}><label style={labelStyle}>Template ID</label><input style={inputStyle} value={editTag.template_id} onChange={e => setEditTag({ ...editTag, template_id: e.target.value })} /></div>
                <div style={{ display: 'flex', gap: '0.5rem', justifyContent: 'flex-end', marginTop: '1rem' }}>
                  <button type="button" style={cancelBtn} onClick={() => setEditTag(null)}>Cancel</button>
                  <button type="submit">Save Changes</button>
                </div>
              </form>
            </Modal>
          )}
        </section>
      )}

      {/* ── GATEWAYS ── */}
      {activeTab === 'gateways' && (
        <section>
          <div className="card">
            <h3>Register New Gateway</h3>
            <form onSubmit={addGateway}>
              <div className="form-grid">
                <input placeholder="Gateway Name (e.g., Zone A)" value={newGateway.name} onChange={e => setNewGateway({ ...newGateway, name: e.target.value })} required />
                <input placeholder="IP Address (e.g., 192.168.1.100)" value={newGateway.ip_address} onChange={e => setNewGateway({ ...newGateway, ip_address: e.target.value })} required />
              </div>
              <button type="submit"><Plus size={14} style={{ display: 'inline', verticalAlign: 'middle' }} /> Add Gateway</button>
            </form>
          </div>
          <div className="table-container">
            <table>
              <thead><tr><th>ID / UUID</th><th>Name</th><th>IP Address</th><th>Status</th><th>Last Seen</th><th>Actions</th></tr></thead>
              <tbody>
                {gateways.length === 0
                  ? <tr><td colSpan="6" style={{ textAlign: 'center', color: '#9ca3af' }}>No gateways.</td></tr>
                  : gateways.map(gw => (
                    <tr key={gw.id}>
                      <td style={{ fontFamily: 'monospace', fontSize: '12px' }}>{gw.id}</td>
                      <td>{gw.name}</td>
                      <td>{gw.ip_address}</td>
                      <td><span className={`status-badge status-${gw.status}`}>{gw.status === 'online' ? 'Online' : 'Offline'}</span></td>
                      <td>{gw.last_seen_at ? new Date(gw.last_seen_at).toLocaleString() : 'Never'}</td>
                      <td>
                        <button title="Edit" style={{ marginRight: '0.4rem' }} onClick={() => setEditGateway({ ...gw })}><Pencil size={14} /></button>
                        <button className="danger" onClick={() => deleteGateway(gw.id)}><Trash2 size={14} /></button>
                      </td>
                    </tr>
                  ))}
              </tbody>
            </table>
          </div>
          {editGateway && (
            <Modal title={`Edit Gateway — ${editGateway.id}`} onClose={() => setEditGateway(null)}>
              <form onSubmit={saveGateway}>
                <div style={fg}><label style={labelStyle}>Name</label><input style={inputStyle} value={editGateway.name} onChange={e => setEditGateway({ ...editGateway, name: e.target.value })} required /></div>
                <div style={fg}><label style={labelStyle}>IP Address</label><input style={inputStyle} value={editGateway.ip_address} onChange={e => setEditGateway({ ...editGateway, ip_address: e.target.value })} required /></div>
                <div style={{ display: 'flex', gap: '0.5rem', justifyContent: 'flex-end', marginTop: '1rem' }}>
                  <button type="button" style={cancelBtn} onClick={() => setEditGateway(null)}>Cancel</button>
                  <button type="submit">Save Changes</button>
                </div>
              </form>
            </Modal>
          )}
        </section>
      )}

      {/* ── TEMPLATES ── */}
      {activeTab === 'templates' && (
        <section>
          <div className="card">
            <h3>Create New Template</h3>
            <form onSubmit={addTemplate}>
              <div className="form-grid" style={{ gridTemplateColumns: '2fr 1fr 1fr 1.5fr' }}>
                <div><label style={labelStyle}>Template Name</label><input placeholder="e.g., 2.9inch BW Standard" value={newTemplate.name} onChange={e => setNewTemplate({ ...newTemplate, name: e.target.value })} required /></div>
                <div><label style={labelStyle}>Width (px)</label><input type="number" placeholder="296" value={newTemplate.width} onChange={e => setNewTemplate({ ...newTemplate, width: e.target.value })} required /></div>
                <div><label style={labelStyle}>Height (px)</label><input type="number" placeholder="152" value={newTemplate.height} onChange={e => setNewTemplate({ ...newTemplate, height: e.target.value })} required /></div>
                <div>
                  <label style={labelStyle}>Color Mode</label>
                  <select style={inputStyle} value={newTemplate.color_mode} onChange={e => setNewTemplate({ ...newTemplate, color_mode: e.target.value })} required>
                    <option value="BW">BW (Black & White)</option>
                    <option value="BWR">BWR (Black, White & Red)</option>
                    <option value="BYWR">BYWR (Black, Yellow, White & Red)</option>
                  </select>
                </div>
              </div>
              <div className="form-grid" style={{ gridTemplateColumns: '1fr 1fr' }}>
                <div><label style={labelStyle}>Panel Model (Optional)</label><input placeholder="e.g., GDEW029Z10" value={newTemplate.panel_model} onChange={e => setNewTemplate({ ...newTemplate, panel_model: e.target.value })} /></div>
                <div>
                  <label style={labelStyle}>Font Family</label>
                  <select style={inputStyle} value={newTemplate.font_family} onChange={e => setNewTemplate({ ...newTemplate, font_family: e.target.value })}>
                    {fonts.map(f => <option key={f} value={f}>{f}</option>)}
                  </select>
                </div>
              </div>
              <button type="submit"><Plus size={14} style={{ display: 'inline', verticalAlign: 'middle' }} /> Create Template</button>
            </form>
          </div>

          <div className="card" style={{ marginTop: '1rem' }}>
            <h3 style={{ marginBottom: '0.75rem' }}>Font Management</h3>
            <div style={{ display: 'flex', gap: '0.75rem', alignItems: 'center', marginBottom: '1rem' }}>
              <label htmlFor="fontUpload" style={{ 
                display: 'inline-flex', 
                alignItems: 'center', 
                gap: '0.4rem', 
                padding: '0.5rem 1rem', 
                background: '#10b981', 
                color: '#fff', 
                borderRadius: '4px', 
                cursor: 'pointer',
                fontSize: '0.875rem',
                fontWeight: 500
              }}>
                <Upload size={14} /> Upload Font
                <input id="fontUpload" type="file" accept=".ttf,.otf" onChange={uploadFont} style={{ display: 'none' }} />
              </label>
              <span style={{ fontSize: '0.8rem', color: '#6b7280' }}>Supported: .ttf, .otf</span>
            </div>
            <div style={{ display: 'flex', flexWrap: 'wrap', gap: '0.5rem' }}>
              {fonts.length === 0 
                ? <p style={{ color: '#9ca3af', fontSize: '0.875rem' }}>No fonts available</p>
                : fonts.map(font => (
                    <div key={font} style={{ 
                      display: 'flex', 
                      alignItems: 'center', 
                      gap: '0.5rem', 
                      padding: '0.5rem 0.75rem', 
                      background: '#f3f4f6', 
                      borderRadius: '4px',
                      fontSize: '0.875rem'
                    }}>
                      <FileText size={14} />
                      <span>{font}</span>
                      {font !== 'NotoSansSC-Regular.ttf' && (
                        <button 
                          onClick={() => deleteFont(font)} 
                          style={{ 
                            background: 'transparent', 
                            border: 'none', 
                            color: '#ef4444', 
                            cursor: 'pointer', 
                            padding: '2px',
                            display: 'flex',
                            alignItems: 'center'
                          }}
                          title="Delete font"
                        >
                          <X size={14} />
                        </button>
                      )}
                    </div>
                  ))
              }
            </div>
          </div>

          <div className="table-container" style={{ marginTop: '1rem' }}>
            <table>
              <thead><tr><th>Name</th><th>Dimensions</th><th>Color Mode</th><th>Panel Model</th><th>Font</th><th>Created</th><th>Actions</th></tr></thead>
              <tbody>
                {templates.length === 0
                  ? <tr><td colSpan="7" style={{ textAlign: 'center', color: '#9ca3af' }}>No templates.</td></tr>
                  : templates.map(t => (
                    <tr key={t.id}>
                      <td><strong>{t.name}</strong></td>
                      <td>{t.width} × {t.height}</td>
                      <td><span style={{ 
                        padding: '0.25rem 0.5rem', 
                        background: t.color_mode === 'BW' ? '#e5e7eb' : (t.color_mode === 'BWR' ? '#fecaca' : '#fef3c7'), 
                        borderRadius: '4px', 
                        fontSize: '0.75rem',
                        fontWeight: 600
                      }}>{t.color_mode}</span></td>
                      <td>{t.panel_model || '—'}</td>
                      <td style={{ fontSize: '0.85rem' }}>{t.font_family}</td>
                      <td>{new Date(t.created_at).toLocaleDateString()}</td>
                      <td>
                        <button title="Design" style={{ marginRight: '0.4rem', background: '#8b5cf6', color: '#fff', border: 'none', padding: '0.35rem 0.5rem', borderRadius: '4px', cursor: 'pointer' }} onClick={() => setDesignTemplate(t)}>
                          <Edit size={14} />
                        </button>
                        <button title="Edit" style={{ marginRight: '0.4rem' }} onClick={() => setEditTemplate({ ...t, width: String(t.width), height: String(t.height) })}>
                          <Pencil size={14} />
                        </button>
                        <button className="danger" onClick={() => deleteTemplate(t.id)}><Trash2 size={14} /></button>
                      </td>
                    </tr>
                  ))}
              </tbody>
            </table>
          </div>

          {editTemplate && !designTemplate && (
            <Modal title={`Edit Template — ${editTemplate.name}`} onClose={() => setEditTemplate(null)}>
              <form onSubmit={(e) => { e.preventDefault(); saveTemplate(editTemplate); }}>
                <div style={fg}><label style={labelStyle}>Name</label><input style={inputStyle} value={editTemplate.name} onChange={e => setEditTemplate({ ...editTemplate, name: e.target.value })} required /></div>
                <div style={{ display: 'flex', gap: '0.75rem' }}>
                  <div style={{ ...fg, flex: 1 }}><label style={labelStyle}>Width (px)</label><input style={inputStyle} type="number" value={editTemplate.width} onChange={e => setEditTemplate({ ...editTemplate, width: e.target.value })} required /></div>
                  <div style={{ ...fg, flex: 1 }}><label style={labelStyle}>Height (px)</label><input style={inputStyle} type="number" value={editTemplate.height} onChange={e => setEditTemplate({ ...editTemplate, height: e.target.value })} required /></div>
                </div>
                <div style={fg}>
                  <label style={labelStyle}>Color Mode</label>
                  <select style={inputStyle} value={editTemplate.color_mode} onChange={e => setEditTemplate({ ...editTemplate, color_mode: e.target.value })}>
                    <option value="BW">BW (Black & White)</option>
                    <option value="BWR">BWR (Black, White & Red)</option>
                    <option value="BYWR">BYWR (Black, Yellow, White & Red)</option>
                  </select>
                </div>
                <div style={fg}><label style={labelStyle}>Panel Model</label><input style={inputStyle} value={editTemplate.panel_model} onChange={e => setEditTemplate({ ...editTemplate, panel_model: e.target.value })} /></div>
                <div style={fg}>
                  <label style={labelStyle}>Font Family</label>
                  <select style={inputStyle} value={editTemplate.font_family} onChange={e => setEditTemplate({ ...editTemplate, font_family: e.target.value })}>
                    {fonts.map(f => <option key={f} value={f}>{f}</option>)}
                  </select>
                </div>
                <div style={{ display: 'flex', gap: '0.5rem', justifyContent: 'flex-end', marginTop: '1rem' }}>
                  <button type="button" style={cancelBtn} onClick={() => setEditTemplate(null)}>Cancel</button>
                  <button type="submit">Save Changes</button>
                </div>
              </form>
            </Modal>
          )}

          {designTemplate && (
            <Modal title={`Design Template — ${designTemplate.name}`} onClose={() => setDesignTemplate(null)}>
              <div style={{ width: '90vw', maxWidth: '1400px' }}>
                <TemplateEditor 
                  template={designTemplate} 
                  fonts={fonts}
                  onSave={saveTemplate}
                  onCancel={() => setDesignTemplate(null)}
                />
              </div>
            </Modal>
          )}
        </section>
      )}
    </>
  );
}
