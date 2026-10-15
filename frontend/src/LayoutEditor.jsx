import { useState, useEffect, useRef, useCallback } from 'react';
import axios from 'axios';
import { Plus, Trash2, Eye, ChevronUp, ChevronDown, Copy, Move, Layers, Sliders, PanelTop } from 'lucide-react';

const API = '/api/v2';

const TYPE_COLORS = {
  text:    '#3b82f6',
  barcode: '#10b981',
  qrcode:  '#8b5cf6',
  rect:    '#f59e0b',
  line:    '#ef4444',
  image:   '#06b6d4',
};

const FUNCTION_IDS = [
  { value: '',                       label: '— static text —' },
  { value: 'product_name',           label: 'Product Name' },
  { value: 'product_price',          label: 'Product Price' },
  { value: 'product_original_price', label: 'Original Price' },
  { value: 'product_barcode',        label: 'Product Barcode' },
  { value: 'product_stock_status',   label: 'Stock Status' },
  { value: 'product_description',    label: 'Description' },
];

const ELEMENT_TYPES = ['text', 'barcode', 'qrcode', 'rect', 'line', 'image'];

const DEFAULTS = {
  text:    { type:'text',    x:10, y:10, width:120, height:20, preview_value:'Text', function_id:'', font:'', font_size:16, font_color:'#000000', background_color:'transparent', bold:false, italic:false, alignment:'left', decimal_places:null },
  barcode: { type:'barcode', x:10, y:40, width:150, height:50, function_id:'product_barcode', preview_value:'1234567890', scale:2, show_text:true },
  qrcode:  { type:'qrcode',  x:10, y:10, width:80,  height:80, function_id:'product_barcode', preview_value:'https://example.com', scale:2 },
  rect:    { type:'rect',    x:0,  y:0,  width:60,  height:40, fill_color:'#ffffff', border_color:'#000000', border_width:1 },
  line:    { type:'line',    x:0,  y:0,  x2:100, y2:0, line_color:'#000000', line_width:1 },
  image:   { type:'image',   x:0,  y:0,  width:80,  height:80, src:'', scale:1 },
};

// ── useMediaQuery ──────────────────────────────────────────────────────────────
function useMediaQuery(query) {
  const [matches, setMatches] = useState(() =>
    typeof window !== 'undefined' ? window.matchMedia(query).matches : false
  );
  useEffect(() => {
    const media = window.matchMedia(query);
    const handler = () => setMatches(media.matches);
    media.addEventListener('change', handler);
    return () => media.removeEventListener('change', handler);
  }, [query]);
  return matches;
}

// ── Style helpers ──────────────────────────────────────────────────────────────
const fld = { width:'100%', padding:'6px 8px', border:'1px solid #d1d5db', borderRadius:4, fontSize:'0.82rem', boxSizing:'border-box' };
const lbl = { fontSize:'0.73rem', color:'#6b7280', display:'block', marginBottom:2 };

function F({ label, children }) {
  return <div style={{ marginBottom:'0.5rem' }}><label style={lbl}>{label}</label>{children}</div>;
}
function NF({ label, value, onChange, min }) {
  return <F label={label}>
    <input type="number" min={min} style={fld} value={value ?? ''}
      onChange={e => onChange(e.target.value === '' ? undefined : Number(e.target.value))} />
  </F>;
}
function TF({ label, value, onChange, mono }) {
  return <F label={label}>
    <input style={{ ...fld, fontFamily: mono ? 'monospace' : undefined }} value={value ?? ''}
      onChange={e => onChange(e.target.value)} />
  </F>;
}
function SF({ label, value, onChange, options }) {
  return <F label={label}>
    <select style={fld} value={value ?? ''} onChange={e => onChange(e.target.value)}>
      {options.map(o => <option key={o.value ?? o} value={o.value ?? o}>{o.label ?? o}</option>)}
    </select>
  </F>;
}
function CF({ label, value, onChange }) {
  return <F label={label}>
    <div style={{ display:'flex', gap:4, alignItems:'center' }}>
      <input type="color" value={value || '#000000'}
        style={{ width:32, height:32, padding:1, border:'1px solid #d1d5db', borderRadius:4, cursor:'pointer', flexShrink:0 }}
        onChange={e => onChange(e.target.value)} />
      <input style={{ ...fld, flex:1, fontFamily:'monospace' }} value={value ?? ''} placeholder="transparent"
        onChange={e => onChange(e.target.value)} />
    </div>
  </F>;
}

// ── Canvas drawing ─────────────────────────────────────────────────────────────
function redraw(canvas, elements, selectedIdx, layoutW, layoutH, scale) {
  const ctx = canvas.getContext('2d');
  const W = Math.round(layoutW * scale), H = Math.round(layoutH * scale);
  canvas.width = W; canvas.height = H;
  ctx.fillStyle = '#ffffff'; ctx.fillRect(0, 0, W, H);
  ctx.strokeStyle = '#f0f0f0'; ctx.lineWidth = 0.5;
  const step = Math.max(8, Math.round(10 * scale));
  for (let x = 0; x <= W; x += step) { ctx.beginPath(); ctx.moveTo(x,0); ctx.lineTo(x,H); ctx.stroke(); }
  for (let y = 0; y <= H; y += step) { ctx.beginPath(); ctx.moveTo(0,y); ctx.lineTo(W,y); ctx.stroke(); }
  elements.forEach((el, i) => {
    const color = TYPE_COLORS[el.type] || '#999';
    const isSel = i === selectedIdx;
    if (el.type === 'line') {
      ctx.beginPath();
      ctx.moveTo(el.x*scale, el.y*scale);
      ctx.lineTo((el.x2??el.x+50)*scale, (el.y2??el.y)*scale);
      ctx.strokeStyle = isSel ? '#2563eb' : color;
      ctx.lineWidth = isSel ? 3 : Math.max(1,(el.line_width||1)*scale);
      ctx.stroke();
      if (isSel) {
        [{x:el.x,y:el.y},{x:el.x2??el.x+50,y:el.y2??el.y}].forEach(p=>{
          ctx.beginPath(); ctx.arc(p.x*scale,p.y*scale,5,0,Math.PI*2);
          ctx.fillStyle='#2563eb'; ctx.fill();
        });
      }
      return;
    }
    const x=el.x*scale, y=el.y*scale;
    const w=(el.width||50)*scale, h=(el.height||20)*scale;
    ctx.globalAlpha=0.18; ctx.fillStyle=color; ctx.fillRect(x,y,w,h); ctx.globalAlpha=1;
    ctx.strokeStyle=isSel?'#2563eb':color; ctx.lineWidth=isSel?2.5:1;
    ctx.strokeRect(x,y,w,h);
    const fs=Math.max(9,Math.min(12,h*0.55));
    ctx.fillStyle='#222'; ctx.font=`${fs}px sans-serif`;
    const label=el.function_id?el.function_id.replace('product_',''):(el.content||el.src||el.type);
    ctx.fillText(label.slice(0,20),x+3,y+fs+2);
    if (isSel) { ctx.fillStyle='#2563eb'; ctx.fillRect(x+w-6,y+h-6,8,8); }
  });
  ctx.strokeStyle='#9ca3af'; ctx.lineWidth=1; ctx.strokeRect(0,0,W,H);
}

// ── Element property editor ────────────────────────────────────────────────────
function ElementEditor({ el, onChange, fonts }) {
  const u = (k,v) => onChange({...el,[k]:v});
  const isMobile = useMediaQuery('(max-width: 639px)');
  const grid2 = { display:'grid', gridTemplateColumns:isMobile?'1fr':'1fr 1fr', gap:'0.5rem' };
  const grid4 = { display:'grid', gridTemplateColumns:isMobile?'1fr 1fr':'repeat(4,1fr)', gap:'0.4rem', marginBottom:'0.5rem' };

  const commonPos = <div style={grid4}>
    <NF label="X" value={el.x} onChange={v=>u('x',v)} min={0}/>
    <NF label="Y" value={el.y} onChange={v=>u('y',v)} min={0}/>
    {el.type!=='line'&&<NF label="W" value={el.width}  onChange={v=>u('width',v)}  min={1}/>}
    {el.type!=='line'&&<NF label="H" value={el.height} onChange={v=>u('height',v)} min={1}/>}
    {el.type==='line'&&<NF label="X2" value={el.x2} onChange={v=>u('x2',v)}/>}
    {el.type==='line'&&<NF label="Y2" value={el.y2} onChange={v=>u('y2',v)}/>}
  </div>;

  if (el.type==='text') return <div>
    {commonPos}
    <div style={grid2}>
      <SF label="Function" value={el.function_id} onChange={v=>u('function_id',v)} options={FUNCTION_IDS}/>
      <TF label="Preview Value" value={el.preview_value} onChange={v=>u('preview_value',v)}/>
    </div>
    <div style={{...grid2, gridTemplateColumns:isMobile?'1fr 1fr':'2fr 1fr 1fr'}}>
      <SF label="Font" value={el.font} onChange={v=>u('font',v)}
        options={[{value:'',label:'— default —'},...fonts.map(f=>({value:f,label:f}))]}/>
      <NF label="Size" value={el.font_size} onChange={v=>u('font_size',v)} min={4}/>
      <SF label="Align" value={el.alignment||'left'} onChange={v=>u('alignment',v)} options={['left','center','right']}/>
    </div>
    <NF label="小數位數 (decimal_places, null=不格式化)" value={el.decimal_places ?? ''} onChange={v=>u('decimal_places', v===''||v===undefined?null:Number(v))} min={0}/>
    <div style={grid2}>
      <CF label="Font Color" value={el.font_color} onChange={v=>u('font_color',v)}/>
      <CF label="Bg Color"   value={el.background_color} onChange={v=>u('background_color',v)}/>
    </div>
    <div style={{display:'flex',gap:'1.5rem',marginTop:'0.25rem'}}>
      <label style={{display:'flex',alignItems:'center',gap:6,fontSize:'0.85rem',cursor:'pointer'}}>
        <input type="checkbox" checked={!!el.bold} onChange={e=>u('bold',e.target.checked)}/> Bold</label>
      <label style={{display:'flex',alignItems:'center',gap:6,fontSize:'0.85rem',cursor:'pointer'}}>
        <input type="checkbox" checked={!!el.italic} onChange={e=>u('italic',e.target.checked)}/> Italic</label>
    </div>
  </div>;

  if (el.type==='barcode') return <div>
    {commonPos}
    <div style={grid2}>
      <SF label="Function" value={el.function_id} onChange={v=>u('function_id',v)} options={FUNCTION_IDS}/>
      <TF label="Preview Value" value={el.preview_value} onChange={v=>u('preview_value',v)} mono/>
    </div>
    <div style={grid2}>
      <NF label="Scale (integer)" value={el.scale} onChange={v=>u('scale',Math.max(1,Math.round(v)))} min={1}/>
      <F label="Show Text"><input type="checkbox" checked={!!el.show_text} onChange={e=>u('show_text',e.target.checked)} style={{marginTop:8,width:18,height:18}}/></F>
    </div>
  </div>;

  if (el.type==='qrcode') return <div>
    {commonPos}
    <div style={grid2}>
      <SF label="Function" value={el.function_id} onChange={v=>u('function_id',v)} options={FUNCTION_IDS}/>
      <TF label="Preview Value" value={el.preview_value} onChange={v=>u('preview_value',v)}/>
    </div>
    <NF label="Scale (integer)" value={el.scale} onChange={v=>u('scale',Math.max(1,Math.round(v)))} min={1}/>
  </div>;

  if (el.type==='rect') return <div>
    {commonPos}
    <div style={{display:'grid',gridTemplateColumns:isMobile?'1fr 1fr':'1fr 1fr 1fr',gap:'0.4rem'}}>
      <CF label="Fill"   value={el.fill_color}   onChange={v=>u('fill_color',v)}/>
      <CF label="Border" value={el.border_color} onChange={v=>u('border_color',v)}/>
      <NF label="Border W" value={el.border_width} onChange={v=>u('border_width',v)} min={0}/>
    </div>
  </div>;

  if (el.type==='line') return <div>
    {commonPos}
    <div style={grid2}>
      <CF label="Color" value={el.line_color} onChange={v=>u('line_color',v)}/>
      <NF label="Width" value={el.line_width} onChange={v=>u('line_width',v)} min={1}/>
    </div>
  </div>;

  if (el.type==='image') return <div>
    {commonPos}
    <div style={{display:'grid',gridTemplateColumns:isMobile?'1fr 1fr':'3fr 1fr',gap:'0.4rem'}}>
      <TF label="Src (path or URL)" value={el.src} onChange={v=>u('src',v)}/>
      <NF label="Scale (int)" value={el.scale} onChange={v=>u('scale',Math.max(1,Math.round(v)))} min={1}/>
    </div>
  </div>;

  return null;
}

// ── Button helper ──────────────────────────────────────────────────────────────
function Btn({ onClick, color='#6b7280', disabled, children, sm }) {
  return (
    <button onClick={onClick} disabled={disabled} style={{
      display:'inline-flex', alignItems:'center', justifyContent:'center', gap:'0.3rem',
      padding: sm ? '0.35rem 0.6rem' : '0.5rem 0.9rem',
      background: disabled ? '#9ca3af' : color,
      color:'#fff', border:'none', borderRadius:6,
      fontSize: sm ? '0.78rem' : '0.85rem',
      cursor: disabled ? 'not-allowed' : 'pointer',
      fontWeight:500, minHeight: sm ? 34 : 42,
      WebkitTapHighlightColor:'transparent',
    }}>
      {children}
    </button>
  );
}

// ── Main component ─────────────────────────────────────────────────────────────
export default function LayoutEditor({ layout: initLayout, fonts, onSave, onCancel }) {
  const [layout, setLayout]     = useState(initLayout);
  const [selected, setSelected] = useState(null);
  const [preview, setPreview]   = useState(null);
  const [previewing, setPreviewing] = useState(false);
  const [addType, setAddType]   = useState('text');
  const [mobileTab, setMobileTab] = useState('canvas');

  const canvasRef     = useRef(null);
  const canvasWrapRef = useRef(null);
  const dragRef       = useRef(null);

  const isMobile = useMediaQuery('(max-width: 767px)');

  const layoutW = layout.width  || 296;
  const layoutH = layout.height || 152;

  // Canvas auto-scale to container width
  const [containerW, setContainerW] = useState(600);
  useEffect(() => {
    const update = () => {
      if (canvasWrapRef.current) setContainerW(canvasWrapRef.current.offsetWidth || 600);
    };
    update();
    const ro = new ResizeObserver(update);
    if (canvasWrapRef.current) ro.observe(canvasWrapRef.current);
    return () => ro.disconnect();
  }, []);

  const scale = Math.min(
    (containerW - 24) / layoutW,
    (isMobile ? 280 : 400) / layoutH,
    isMobile ? 2.5 : 3,
  );

  const elements    = layout.layout_config || [];
  const setElements = useCallback(
    elms => setLayout(l => ({ ...l, layout_config: elms })), []
  );

  useEffect(() => {
    if (canvasRef.current) redraw(canvasRef.current, elements, selected, layoutW, layoutH, scale);
  }, [elements, selected, layoutW, layoutH, scale]);

  // ── Pointer helpers (mouse + touch) ─────────────────────────────────────────
  const getPos = (e, cvs) => {
    const r = cvs.getBoundingClientRect();
    const src = e.touches ? e.touches[0] : e;
    return { mx: src.clientX - r.left, my: src.clientY - r.top };
  };

  const hitTest = useCallback((mx, my) => {
    for (let i = elements.length - 1; i >= 0; i--) {
      const el = elements[i];
      if (el.type === 'line') {
        const x1=el.x*scale, y1=el.y*scale;
        const x2=(el.x2??el.x+50)*scale, y2=(el.y2??el.y)*scale;
        const dx=x2-x1, dy=y2-y1, len2=dx*dx+dy*dy;
        if (len2<1) continue;
        const t=Math.max(0,Math.min(1,((mx-x1)*dx+(my-y1)*dy)/len2));
        if (Math.hypot(mx-x1-t*dx,my-y1-t*dy)<10) return i;
        continue;
      }
      const ex=el.x*scale, ey=el.y*scale;
      const ew=(el.width||50)*scale, eh=(el.height||20)*scale;
      if (mx>=ex&&mx<=ex+ew&&my>=ey&&my<=ey+eh) return i;
    }
    return null;
  }, [elements, scale]);

  const onPointerDown = useCallback(e => {
    const cvs = canvasRef.current;
    const { mx, my } = getPos(e, cvs);
    const hit = hitTest(mx, my);
    setSelected(hit);
    if (hit !== null) {
      const el = elements[hit];
      dragRef.current = { idx:hit, sx:mx, sy:my, ox:el.x, oy:el.y, ox2:el.x2, oy2:el.y2 };
      e.preventDefault();
    }
  }, [hitTest, elements]);

  const onPointerMove = useCallback(e => {
    if (!dragRef.current) return;
    const cvs = canvasRef.current;
    const { mx, my } = getPos(e, cvs);
    const { idx, sx, sy, ox, oy, ox2, oy2 } = dragRef.current;
    const dx=(mx-sx)/scale, dy=(my-sy)/scale;
    const el=elements[idx];
    const next=[...elements];
    if (el.type==='line') {
      next[idx]={...el,x:Math.round(ox+dx),y:Math.round(oy+dy),x2:Math.round((ox2??ox+50)+dx),y2:Math.round((oy2??oy)+dy)};
    } else {
      next[idx]={...el,x:Math.max(0,Math.round(ox+dx)),y:Math.max(0,Math.round(oy+dy))};
    }
    setElements(next);
  }, [elements, scale, setElements]);

  const onPointerUp = () => { dragRef.current = null; };

  // ── Element operations ───────────────────────────────────────────────────────
  const addElement = () => {
    const el = { ...DEFAULTS[addType], id:`el_${Date.now()}` };
    const next = [...elements, el];
    setElements(next); setSelected(next.length - 1);
    if (isMobile) setMobileTab('props');
  };

  const updateElement = useCallback((idx, el) => {
    const next=[...elements]; next[idx]=el; setElements(next);
  }, [elements, setElements]);

  const deleteElement = idx => {
    setElements(elements.filter((_,i)=>i!==idx)); setSelected(null);
    if (isMobile) setMobileTab('elements');
  };

  const swap = (i,j) => {
    const next=[...elements]; [next[i],next[j]]=[next[j],next[i]]; setElements(next); setSelected(j);
  };

  const duplicate = idx => {
    const el={...elements[idx],id:`el_${Date.now()}`};
    const next=[...elements.slice(0,idx+1),el,...elements.slice(idx+1)];
    setElements(next); setSelected(idx+1);
  };

  const selectElement = i => {
    setSelected(i);
    if (isMobile) setMobileTab('props');
  };

  // ── Live preview ─────────────────────────────────────────────────────────────
  const previewTimer = useRef(null);
  const doPreview = useCallback(async () => {
    if (!layout.id) return;
    setPreviewing(true);
    try {
      const data = {};
      elements.forEach(el => {
        if (el.function_id && el.preview_value != null && el.preview_value !== '')
          data[el.function_id] = String(el.preview_value);
      });
      const res = await axios.post(`${API}/layouts/${layout.id}/preview`, { data, layout_config:elements });
      setPreview(res.data);
    } catch(_) {}
    finally { setPreviewing(false); }
  }, [layout.id, elements]);

  useEffect(() => {
    if (!layout.id) return;
    clearTimeout(previewTimer.current);
    previewTimer.current = setTimeout(doPreview, 600);
    return () => clearTimeout(previewTimer.current);
  }, [layout, doPreview]);

  const el = selected !== null ? elements[selected] : null;

  // ── Panels ───────────────────────────────────────────────────────────────────

  const canvasPanel = (
    <div style={{display:'flex',flexDirection:'column',gap:'0.75rem'}}>
      {/* Canvas */}
      <div ref={canvasWrapRef}
        style={{background:'#f9fafb',border:'1px solid #e5e7eb',borderRadius:8,padding:'0.6rem',overflow:'hidden',touchAction:'none'}}>
        <canvas
          ref={canvasRef}
          onMouseDown={onPointerDown} onMouseMove={onPointerMove} onMouseUp={onPointerUp} onMouseLeave={onPointerUp}
          onTouchStart={onPointerDown} onTouchMove={onPointerMove} onTouchEnd={onPointerUp}
          style={{display:'block',cursor:'crosshair',borderRadius:4,touchAction:'none',maxWidth:'100%'}}
        />
      </div>
      <div style={{fontSize:'0.72rem',color:'#9ca3af',textAlign:'center'}}>
        <Move size={11} style={{verticalAlign:'middle',marginRight:3}}/>
        {layoutW}×{layoutH}px — {isMobile?'觸碰拖曳元素移動位置':'drag elements to reposition'}
      </div>

      {/* ESL preview */}
      <div style={{background:'#f9fafb',border:'1px solid #e5e7eb',borderRadius:8,padding:'0.75rem'}}>
        <div style={{fontSize:'0.75rem',color:'#6b7280',marginBottom:6,display:'flex',alignItems:'center',gap:6}}>
          <Eye size={12}/>
          {previewing
            ? <span style={{color:'#8b5cf6'}}>Rendering…</span>
            : preview
              ? `ESL render — ${preview.color_mode} ${preview.width}×${preview.height}`
              : 'Live ESL Preview'}
        </div>
        {preview
          ? <img alt="ESL render" src={`data:image/png;base64,${preview.data}`}
              style={{imageRendering:'pixelated',maxWidth:'100%',border:'1px solid #d1d5db',borderRadius:4,display:'block',opacity:previewing?0.5:1,transition:'opacity 0.2s'}}/>
          : <div style={{color:'#d1d5db',fontSize:'0.78rem'}}>Waiting for first render…</div>}
      </div>
    </div>
  );

  const elementsPanel = (
    <div style={{border:'1px solid #e5e7eb',borderRadius:8,overflow:'hidden'}}>
      <div style={{background:'#f9fafb',borderBottom:'1px solid #e5e7eb',padding:'0.5rem 0.75rem',fontSize:'0.78rem',fontWeight:600,color:'#374151',display:'flex',alignItems:'center',justifyContent:'space-between',gap:'0.5rem',flexWrap:'wrap'}}>
        <span>Elements ({elements.length})</span>
        <div style={{display:'flex',gap:'0.4rem',alignItems:'center'}}>
          <select value={addType} onChange={e=>setAddType(e.target.value)}
            style={{padding:'0.3rem 0.4rem',border:'1px solid #d1d5db',borderRadius:5,fontSize:'0.78rem',minHeight:34}}>
            {ELEMENT_TYPES.map(t=><option key={t} value={t}>{t}</option>)}
          </select>
          <Btn onClick={addElement} color="#3b82f6" sm><Plus size={12}/>Add</Btn>
        </div>
      </div>
      <div style={{maxHeight:isMobile?'none':260,overflowY:isMobile?'visible':'auto'}}>
        {elements.length===0&&(
          <div style={{padding:'1.5rem',textAlign:'center',color:'#9ca3af',fontSize:'0.82rem'}}>
            No elements — click Add
          </div>
        )}
        {elements.map((elem,i)=>(
          <div key={elem.id||i} onClick={()=>selectElement(i)}
            style={{
              display:'flex',alignItems:'center',gap:'0.3rem',
              padding:isMobile?'0.6rem 0.65rem':'0.35rem 0.5rem',
              cursor:'pointer',
              background:selected===i?'#eff6ff':'transparent',
              borderBottom:'1px solid #f3f4f6',
              fontSize:'0.8rem',
              color:selected===i?'#2563eb':'#374151',
            }}>
            <span style={{width:10,height:10,borderRadius:2,background:TYPE_COLORS[elem.type],flexShrink:0}}/>
            <span style={{flex:1,overflow:'hidden',textOverflow:'ellipsis',whiteSpace:'nowrap'}}>
              <b>{elem.type}</b>
              {elem.function_id?` [${elem.function_id.replace('product_','')}]`:elem.preview_value?` "${elem.preview_value.slice(0,12)}"`:''}&nbsp;
              <span style={{color:'#9ca3af',fontSize:'0.7rem'}}>({elem.x},{elem.y})</span>
            </span>
            <div style={{display:'flex',gap:2,flexShrink:0}} onClick={e=>e.stopPropagation()}>
              <button onClick={()=>swap(i,i-1)} disabled={i===0}
                style={{padding:'4px 6px',border:'none',background:'none',cursor:i===0?'not-allowed':'pointer',color:'#9ca3af',display:'flex',alignItems:'center'}}>
                <ChevronUp size={14}/>
              </button>
              <button onClick={()=>swap(i,i+1)} disabled={i===elements.length-1}
                style={{padding:'4px 6px',border:'none',background:'none',cursor:i===elements.length-1?'not-allowed':'pointer',color:'#9ca3af',display:'flex',alignItems:'center'}}>
                <ChevronDown size={14}/>
              </button>
              <button onClick={()=>duplicate(i)}
                style={{padding:'4px 6px',border:'none',background:'none',cursor:'pointer',color:'#9ca3af',display:'flex',alignItems:'center'}}>
                <Copy size={14}/>
              </button>
              <button onClick={()=>deleteElement(i)}
                style={{padding:'4px 6px',border:'none',background:'none',cursor:'pointer',color:'#ef4444',display:'flex',alignItems:'center'}}>
                <Trash2 size={14}/>
              </button>
            </div>
          </div>
        ))}
      </div>
    </div>
  );

  const propsPanel = (
    <div style={{display:'flex',flexDirection:'column',gap:'0.6rem'}}>
      {el ? (
        <div style={{border:'1px solid #e5e7eb',borderRadius:8,overflow:'hidden'}}>
          <div style={{background:'#f9fafb',borderBottom:'1px solid #e5e7eb',padding:'0.5rem 0.75rem',fontSize:'0.78rem',fontWeight:600,display:'flex',alignItems:'center',gap:6}}>
            <span style={{width:10,height:10,borderRadius:2,background:TYPE_COLORS[el.type]}}/>
            {el.type.toUpperCase()} — element {selected+1}
          </div>
          <div style={{padding:'0.75rem',overflowY:'auto',maxHeight:isMobile?'none':440}}>
            <ElementEditor el={el} fonts={fonts} onChange={upd=>updateElement(selected,upd)}/>
          </div>
        </div>
      ) : (
        <div style={{border:'1px solid #e5e7eb',borderRadius:8,display:'flex',alignItems:'center',justifyContent:'center',minHeight:120,color:'#9ca3af',fontSize:'0.85rem',flexDirection:'column',gap:8,padding:'1.5rem',textAlign:'center'}}>
          <Sliders size={28} style={{opacity:0.3}}/>
          {isMobile?'點選元素列表中的項目以編輯屬性':'Click an element to edit properties'}
        </div>
      )}
      <details style={{fontSize:'0.75rem',color:'#6b7280'}}>
        <summary style={{cursor:'pointer',userSelect:'none',padding:'0.25rem 0'}}>Raw JSON</summary>
        <pre style={{margin:'0.4rem 0 0',padding:'0.6rem',background:'#f9fafb',border:'1px solid #e5e7eb',borderRadius:6,overflow:'auto',maxHeight:180,fontSize:'0.72rem'}}>
          {JSON.stringify(layout.layout_config,null,2)}
        </pre>
      </details>
    </div>
  );

  const MOBILE_TABS = [
    { id:'canvas',   icon:<PanelTop size={18}/>,  label:'Canvas' },
    { id:'elements', icon:<Layers size={18}/>,    label:'Elements', badge: elements.length },
    { id:'props',    icon:<Sliders size={18}/>,   label:'屬性' },
  ];

  // ── Render ────────────────────────────────────────────────────────────────────
  return (
    <div style={{display:'flex',flexDirection:'column'}}>

      {/* Toolbar */}
      <div style={{
        display:'flex',gap:'0.5rem',alignItems:'center',flexWrap:'wrap',
        borderBottom:'1px solid #e5e7eb',
        padding: isMobile ? '0.6rem 0.75rem' : '0.75rem 1rem',
        background:'#fafafa', position:'sticky', top:0, zIndex:20,
      }}>
        <span style={{fontSize:'0.78rem',color:'#6b7280',fontFamily:'monospace',flexShrink:0}}>
          <Move size={12} style={{verticalAlign:'middle',marginRight:3}}/>{layoutW}×{layoutH}px
        </span>
        <div style={{display:'flex',gap:'0.4rem',marginLeft:'auto',alignItems:'center'}}>
          <Btn onClick={onCancel} color="#6b7280" sm={isMobile}>{isMobile?'捨棄':'Discard'}</Btn>
          <Btn onClick={()=>onSave(layout)} color="#10b981" sm={isMobile}>{isMobile?'儲存':'Save Layout'}</Btn>
        </div>
      </div>

      {/* Mobile tabs */}
      {isMobile && (
        <div style={{display:'flex',borderBottom:'1px solid #e5e7eb',background:'#fff',position:'sticky',top:49,zIndex:19}}>
          {MOBILE_TABS.map(tab=>(
            <button key={tab.id} onClick={()=>setMobileTab(tab.id)} style={{
              flex:1, display:'flex', flexDirection:'column', alignItems:'center', justifyContent:'center',
              gap:2, padding:'0.45rem 0',
              border:'none', borderBottom: mobileTab===tab.id ? '2px solid #3b82f6' : '2px solid transparent',
              background:'transparent',
              color: mobileTab===tab.id ? '#2563eb' : '#6b7280',
              fontSize:'0.68rem', fontWeight: mobileTab===tab.id ? 600 : 400,
              cursor:'pointer', minHeight:50, position:'relative',
            }}>
              {tab.icon}
              {tab.label}
              {tab.badge > 0 && (
                <span style={{
                  position:'absolute', top:6, right:'20%',
                  fontSize:'0.58rem', background: mobileTab===tab.id?'#3b82f6':'#9ca3af',
                  color:'#fff', borderRadius:8, padding:'0 4px', minWidth:14, textAlign:'center',
                }}>
                  {tab.badge}
                </span>
              )}
            </button>
          ))}
        </div>
      )}

      {/* Content */}
      <div style={{padding: isMobile ? '0.75rem' : '1rem'}}>
        {isMobile ? (
          <>
            {mobileTab==='canvas'   && canvasPanel}
            {mobileTab==='elements' && elementsPanel}
            {mobileTab==='props'    && propsPanel}
          </>
        ) : (
          <div style={{display:'flex',gap:'1rem',alignItems:'flex-start'}}>
            {/* Left: canvas + elements */}
            <div style={{display:'flex',flexDirection:'column',gap:'0.6rem',flexShrink:0,width:Math.round(layoutW*scale)+24}}>
              {canvasPanel}
              {elementsPanel}
            </div>
            {/* Right: properties */}
            <div style={{flex:1,minWidth:0}}>
              {propsPanel}
            </div>
          </div>
        )}
      </div>
    </div>
  );
}
