import { useState, useRef, useEffect } from 'react';
import { Type, Image, Barcode, Maximize2, Trash2, Copy, AlignLeft } from 'lucide-react';

// 元素類型定義
const ELEMENT_TYPES = {
  TEXT: 'text',
  IMAGE: 'image',
  BARCODE: 'barcode',
};

// 可用字段映射
const FIELD_MAPPINGS = {
  'product.name': '商品名稱',
  'product.price': '價格',
  'product.original_price': '原價',
  'product.barcode': '條碼',
  'product.stock_status': '庫存狀態',
};

export default function TemplateEditor({ template, onSave, onCancel, fonts = [] }) {
  const [elements, setElements] = useState([]);
  const [selectedElement, setSelectedElement] = useState(null);
  const [isDragging, setIsDragging] = useState(false);
  const [isResizing, setIsResizing] = useState(false);
  const [dragStart, setDragStart] = useState({ x: 0, y: 0 });
  const canvasRef = useRef(null);

  // 初始化：從 template.layout_config 加載元素
  useEffect(() => {
    if (template?.layout_config) {
      try {
        const parsed = JSON.parse(template.layout_config);
        setElements(Array.isArray(parsed) ? parsed : []);
      } catch (e) {
        setElements([]);
      }
    }
  }, [template]);

  // 添加新元素
  const addElement = (type) => {
    const newElement = {
      id: `elem-${Date.now()}`,
      type,
      x: 20,
      y: 20,
      width: type === ELEMENT_TYPES.BARCODE ? 120 : 100,
      height: type === ELEMENT_TYPES.BARCODE ? 40 : 30,
      field: type === ELEMENT_TYPES.TEXT ? 'product.name' : (type === ELEMENT_TYPES.BARCODE ? 'product.barcode' : ''),
      fontSize: 16,
      color: '#000000',
      bold: false,
      align: 'left',
    };
    setElements([...elements, newElement]);
    setSelectedElement(newElement.id);
  };

  // 刪除元素
  const deleteElement = () => {
    if (selectedElement) {
      setElements(elements.filter(e => e.id !== selectedElement));
      setSelectedElement(null);
    }
  };

  // 複製元素
  const duplicateElement = () => {
    if (selectedElement) {
      const elem = elements.find(e => e.id === selectedElement);
      if (elem) {
        const newElem = { ...elem, id: `elem-${Date.now()}`, x: elem.x + 10, y: elem.y + 10 };
        setElements([...elements, newElem]);
        setSelectedElement(newElem.id);
      }
    }
  };

  // 更新元素屬性
  const updateElement = (id, updates) => {
    setElements(elements.map(e => e.id === id ? { ...e, ...updates } : e));
  };

  // 鼠標按下開始拖動
  const handleMouseDown = (e, elementId) => {
    e.stopPropagation();
    setSelectedElement(elementId);
    setIsDragging(true);
    const rect = canvasRef.current.getBoundingClientRect();
    setDragStart({ x: e.clientX - rect.left, y: e.clientY - rect.top });
  };

  // 鼠標移動
  const handleMouseMove = (e) => {
    if (!isDragging || !selectedElement) return;
    
    const rect = canvasRef.current.getBoundingClientRect();
    const mouseX = e.clientX - rect.left;
    const mouseY = e.clientY - rect.top;
    
    const elem = elements.find(e => e.id === selectedElement);
    if (elem) {
      const deltaX = mouseX - dragStart.x;
      const deltaY = mouseY - dragStart.y;
      
      updateElement(selectedElement, {
        x: Math.max(0, Math.min(template.width - elem.width, elem.x + deltaX)),
        y: Math.max(0, Math.min(template.height - elem.height, elem.y + deltaY))
      });
      
      setDragStart({ x: mouseX, y: mouseY });
    }
  };

  // 鼠標釋放
  const handleMouseUp = () => {
    setIsDragging(false);
    setIsResizing(false);
  };

  // 保存模板
  const handleSave = () => {
    const layoutConfig = JSON.stringify(elements);
    onSave({ ...template, layout_config: layoutConfig });
  };

  // 渲染元素預覽
  const renderElement = (elem) => {
    const isSelected = selectedElement === elem.id;
    
    return (
      <div
        key={elem.id}
        onMouseDown={(e) => handleMouseDown(e, elem.id)}
        style={{
          position: 'absolute',
          left: `${elem.x}px`,
          top: `${elem.y}px`,
          width: `${elem.width}px`,
          height: `${elem.height}px`,
          border: isSelected ? '2px solid #3b82f6' : '1px dashed #9ca3af',
          background: isSelected ? 'rgba(59, 130, 246, 0.1)' : 'rgba(255, 255, 255, 0.8)',
          cursor: 'move',
          display: 'flex',
          alignItems: 'center',
          justifyContent: elem.align || 'left',
          padding: '4px',
          fontSize: `${elem.fontSize}px`,
          color: elem.color,
          fontWeight: elem.bold ? 'bold' : 'normal',
          overflow: 'hidden',
          userSelect: 'none',
        }}
      >
        {elem.type === ELEMENT_TYPES.TEXT && (
          <span style={{ textAlign: elem.align || 'left', width: '100%' }}>
            {FIELD_MAPPINGS[elem.field] || elem.field}
          </span>
        )}
        {elem.type === ELEMENT_TYPES.BARCODE && (
          <div style={{ textAlign: 'center', width: '100%', fontSize: '10px' }}>條碼</div>
        )}
      </div>
    );
  };

  const selectedElem = elements.find(e => e.id === selectedElement);

  return (
    <div style={{ display: 'flex', height: '70vh', gap: '1rem' }}>
      {/* 左側工具欄 */}
      <div style={{ width: '200px', background: '#f9fafb', padding: '1rem', borderRadius: '8px', overflowY: 'auto' }}>
        <h4 style={{ marginTop: 0, fontSize: '0.9rem', marginBottom: '0.75rem' }}>添加元素</h4>
        <button 
          onClick={() => addElement(ELEMENT_TYPES.TEXT)}
          style={{ 
            width: '100%', 
            padding: '0.5rem', 
            marginBottom: '0.5rem',
            display: 'flex',
            alignItems: 'center',
            gap: '0.5rem',
            background: '#fff',
            border: '1px solid #d1d5db',
            borderRadius: '4px',
            cursor: 'pointer',
            fontSize: '0.85rem'
          }}
        >
          <Type size={16} /> 文本
        </button>
        <button 
          onClick={() => addElement(ELEMENT_TYPES.BARCODE)}
          style={{ 
            width: '100%', 
            padding: '0.5rem', 
            marginBottom: '0.5rem',
            display: 'flex',
            alignItems: 'center',
            gap: '0.5rem',
            background: '#fff',
            border: '1px solid #d1d5db',
            borderRadius: '4px',
            cursor: 'pointer',
            fontSize: '0.85rem'
          }}
        >
          <Barcode size={16} /> 條碼
        </button>

        {selectedElem && (
          <>
            <hr style={{ margin: '1rem 0', border: 'none', borderTop: '1px solid #e5e7eb' }} />
            <h4 style={{ marginTop: 0, fontSize: '0.9rem', marginBottom: '0.75rem' }}>元素操作</h4>
            <button 
              onClick={duplicateElement}
              style={{ 
                width: '100%', 
                padding: '0.5rem', 
                marginBottom: '0.5rem',
                display: 'flex',
                alignItems: 'center',
                gap: '0.5rem',
                background: '#fff',
                border: '1px solid #d1d5db',
                borderRadius: '4px',
                cursor: 'pointer',
                fontSize: '0.85rem'
              }}
            >
              <Copy size={16} /> 複製
            </button>
            <button 
              onClick={deleteElement}
              style={{ 
                width: '100%', 
                padding: '0.5rem',
                display: 'flex',
                alignItems: 'center',
                gap: '0.5rem',
                background: '#fee',
                border: '1px solid #fcc',
                borderRadius: '4px',
                cursor: 'pointer',
                fontSize: '0.85rem',
                color: '#b91c1c'
              }}
            >
              <Trash2 size={16} /> 刪除
            </button>
          </>
        )}
      </div>

      {/* 中間畫布區域 */}
      <div style={{ flex: 1, display: 'flex', flexDirection: 'column' }}>
        <div style={{ 
          flex: 1, 
          background: '#e5e7eb', 
          display: 'flex', 
          alignItems: 'center', 
          justifyContent: 'center',
          overflow: 'auto',
          borderRadius: '8px',
          padding: '2rem'
        }}>
          <div
            ref={canvasRef}
            onMouseMove={handleMouseMove}
            onMouseUp={handleMouseUp}
            onMouseLeave={handleMouseUp}
            onClick={() => setSelectedElement(null)}
            style={{
              position: 'relative',
              width: `${template.width}px`,
              height: `${template.height}px`,
              background: '#ffffff',
              boxShadow: '0 4px 12px rgba(0,0,0,0.15)',
              cursor: isDragging ? 'move' : 'default',
            }}
          >
            {elements.map(renderElement)}
          </div>
        </div>

        {/* 底部操作按鈕 */}
        <div style={{ display: 'flex', gap: '0.5rem', marginTop: '1rem', justifyContent: 'flex-end' }}>
          <button 
            onClick={onCancel}
            style={{
              padding: '0.5rem 1rem',
              background: '#f3f4f6',
              border: 'none',
              borderRadius: '4px',
              cursor: 'pointer'
            }}
          >
            取消
          </button>
          <button 
            onClick={handleSave}
            style={{
              padding: '0.5rem 1rem',
              background: '#3b82f6',
              color: '#fff',
              border: 'none',
              borderRadius: '4px',
              cursor: 'pointer',
              fontWeight: 500
            }}
          >
            保存模板
          </button>
        </div>
      </div>

      {/* 右側屬性面板 */}
      <div style={{ width: '240px', background: '#f9fafb', padding: '1rem', borderRadius: '8px', overflowY: 'auto' }}>
        {selectedElem ? (
          <>
            <h4 style={{ marginTop: 0, fontSize: '0.9rem', marginBottom: '0.75rem' }}>元素屬性</h4>
            
            {selectedElem.type === ELEMENT_TYPES.TEXT && (
              <div style={{ marginBottom: '0.75rem' }}>
                <label style={{ display: 'block', fontSize: '0.75rem', marginBottom: '0.25rem', color: '#374151' }}>數據字段</label>
                <select 
                  value={selectedElem.field}
                  onChange={(e) => updateElement(selectedElem.id, { field: e.target.value })}
                  style={{ width: '100%', padding: '0.4rem', fontSize: '0.85rem', border: '1px solid #d1d5db', borderRadius: '4px' }}
                >
                  {Object.entries(FIELD_MAPPINGS).map(([key, label]) => (
                    <option key={key} value={key}>{label}</option>
                  ))}
                </select>
              </div>
            )}

            <div style={{ display: 'grid', gridTemplateColumns: '1fr 1fr', gap: '0.5rem', marginBottom: '0.75rem' }}>
              <div>
                <label style={{ display: 'block', fontSize: '0.75rem', marginBottom: '0.25rem', color: '#374151' }}>X</label>
                <input 
                  type="number" 
                  value={Math.round(selectedElem.x)}
                  onChange={(e) => updateElement(selectedElem.id, { x: parseInt(e.target.value) || 0 })}
                  style={{ width: '100%', padding: '0.4rem', fontSize: '0.85rem', border: '1px solid #d1d5db', borderRadius: '4px' }}
                />
              </div>
              <div>
                <label style={{ display: 'block', fontSize: '0.75rem', marginBottom: '0.25rem', color: '#374151' }}>Y</label>
                <input 
                  type="number" 
                  value={Math.round(selectedElem.y)}
                  onChange={(e) => updateElement(selectedElem.id, { y: parseInt(e.target.value) || 0 })}
                  style={{ width: '100%', padding: '0.4rem', fontSize: '0.85rem', border: '1px solid #d1d5db', borderRadius: '4px' }}
                />
              </div>
            </div>

            <div style={{ display: 'grid', gridTemplateColumns: '1fr 1fr', gap: '0.5rem', marginBottom: '0.75rem' }}>
              <div>
                <label style={{ display: 'block', fontSize: '0.75rem', marginBottom: '0.25rem', color: '#374151' }}>寬度</label>
                <input 
                  type="number" 
                  value={selectedElem.width}
                  onChange={(e) => updateElement(selectedElem.id, { width: parseInt(e.target.value) || 10 })}
                  style={{ width: '100%', padding: '0.4rem', fontSize: '0.85rem', border: '1px solid #d1d5db', borderRadius: '4px' }}
                />
              </div>
              <div>
                <label style={{ display: 'block', fontSize: '0.75rem', marginBottom: '0.25rem', color: '#374151' }}>高度</label>
                <input 
                  type="number" 
                  value={selectedElem.height}
                  onChange={(e) => updateElement(selectedElem.id, { height: parseInt(e.target.value) || 10 })}
                  style={{ width: '100%', padding: '0.4rem', fontSize: '0.85rem', border: '1px solid #d1d5db', borderRadius: '4px' }}
                />
              </div>
            </div>

            {selectedElem.type === ELEMENT_TYPES.TEXT && (
              <>
                <div style={{ marginBottom: '0.75rem' }}>
                  <label style={{ display: 'block', fontSize: '0.75rem', marginBottom: '0.25rem', color: '#374151' }}>字體大小</label>
                  <input 
                    type="number" 
                    value={selectedElem.fontSize}
                    onChange={(e) => updateElement(selectedElem.id, { fontSize: parseInt(e.target.value) || 12 })}
                    style={{ width: '100%', padding: '0.4rem', fontSize: '0.85rem', border: '1px solid #d1d5db', borderRadius: '4px' }}
                  />
                </div>

                <div style={{ marginBottom: '0.75rem' }}>
                  <label style={{ display: 'block', fontSize: '0.75rem', marginBottom: '0.25rem', color: '#374151' }}>顏色</label>
                  <div style={{ display: 'flex', gap: '0.5rem' }}>
                    <input 
                      type="color" 
                      value={selectedElem.color}
                      onChange={(e) => updateElement(selectedElem.id, { color: e.target.value })}
                      style={{ width: '40px', height: '32px', border: '1px solid #d1d5db', borderRadius: '4px', cursor: 'pointer' }}
                    />
                    <input 
                      type="text" 
                      value={selectedElem.color}
                      onChange={(e) => updateElement(selectedElem.id, { color: e.target.value })}
                      style={{ flex: 1, padding: '0.4rem', fontSize: '0.85rem', border: '1px solid #d1d5db', borderRadius: '4px' }}
                    />
                  </div>
                </div>

                <div style={{ marginBottom: '0.75rem' }}>
                  <label style={{ display: 'block', fontSize: '0.75rem', marginBottom: '0.25rem', color: '#374151' }}>對齊</label>
                  <select 
                    value={selectedElem.align || 'left'}
                    onChange={(e) => updateElement(selectedElem.id, { align: e.target.value })}
                    style={{ width: '100%', padding: '0.4rem', fontSize: '0.85rem', border: '1px solid #d1d5db', borderRadius: '4px' }}
                  >
                    <option value="left">左對齊</option>
                    <option value="center">居中</option>
                    <option value="right">右對齊</option>
                  </select>
                </div>

                <div style={{ marginBottom: '0.75rem' }}>
                  <label style={{ display: 'flex', alignItems: 'center', gap: '0.5rem', fontSize: '0.85rem', cursor: 'pointer' }}>
                    <input 
                      type="checkbox" 
                      checked={selectedElem.bold}
                      onChange={(e) => updateElement(selectedElem.id, { bold: e.target.checked })}
                    />
                    粗體
                  </label>
                </div>
              </>
            )}
          </>
        ) : (
          <div style={{ textAlign: 'center', color: '#9ca3af', fontSize: '0.85rem', marginTop: '2rem' }}>
            選擇一個元素以編輯其屬性
          </div>
        )}
      </div>
    </div>
  );
}
