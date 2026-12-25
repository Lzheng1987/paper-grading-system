/* 无限画板引擎：支持触控手写、无限拖拽、缩放、铅笔/橡皮、图层合成 */
window.Board = (function () {
  class Stroke {
    constructor(tool, color, size) {
      this.tool = tool; // 'pen' | 'eraser'
      this.color = color;
      this.size = size;
      this.points = [];
    }
  }

  class Board {
    constructor(canvas, opts = {}) {
      this.canvas = canvas;
      this.ctx = canvas.getContext('2d');
      this.strokes = [];
      this.current = null;
      this.tool = 'pen';
      this.penColor = opts.penColor || '#000000';
      this.penSize = 3;
      this.eraserSize = 30;
      this.readOnly = false;
      this.baseCanvas = null;   // 预渲染的底图
      this.baseImg = null;
      this.baseW = 0;
      this.baseH = 0;
      this.hasBase = false;
      this.onDirty = opts.onDirty || null;
      this.mode = 'draw'; // draw | pan
      this.pointers = new Map();
      this.pinch = null;
      // view transform: screen = world*scale + (tx,ty)
      this.scale = 1;
      this.tx = 0;
      this.ty = 0;
      this.fitTimer = null;
      this.fitAtLoad = true;
      this._pan3 = null; // 三指拖动：上一次质心

      this._bindEvents();
      this.resize();
    }

    _resizeCanvas() {
      const dpr = window.devicePixelRatio || 1;
      const w = this.canvas.clientWidth, h = this.canvas.clientHeight;
      if (this.canvas.width !== w * dpr || this.canvas.height !== h * dpr) {
        this.canvas.width = w * dpr;
        this.canvas.height = h * dpr;
      }
      this._dpr = dpr;
    }

    setTool(tool) { this.tool = tool; this.mode = tool === 'hand' ? 'pan' : 'draw'; }

    setPenColor(color) { this.penColor = color; }

    setSizes(pen, eraser) {
      if (pen != null) this.penSize = pen;
      if (eraser != null) this.eraserSize = eraser;
    }

    setReadOnly(v) { this.readOnly = v; this.setTool('hand'); }

    clear() {
      this.strokes = [];
      this.render();
      if (this.onDirty) this.onDirty();
    }

    async loadBase(url, opts = {}) {
      return new Promise((resolve) => {
        const img = new Image();
        img.onload = () => {
          this.baseImg = img;
          this.baseW = img.naturalWidth;
          this.baseH = img.naturalHeight;
          // 预渲染底图
          this.baseCanvas = document.createElement('canvas');
          this.baseCanvas.width = this.baseW;
          this.baseCanvas.height = this.baseH;
          const c = this.baseCanvas.getContext('2d');
          c.drawImage(img, 0, 0, this.baseW, this.baseH);
          this.hasBase = true;
          if (opts.center) this._fit();
          this.render();
          resolve();
        };
        img.onerror = () => {
          this.hasBase = false;
          this.render();
          resolve();
        };
        img.src = url;
      });
    }

    // 空白草稿纸
    async loadBlank(width, height, center) {
      this.baseCanvas = document.createElement('canvas');
      this.baseCanvas.width = width;
      this.baseCanvas.height = height;
      const c = this.baseCanvas.getContext('2d');
      c.fillStyle = '#ffffff';
      c.fillRect(0, 0, width, height);
      this.baseW = width; this.baseH = height; this.hasBase = true; this.baseImg = null;
      if (center) this._fit();
      this.render();
    }

    _fit() {
      const w = this.canvas.clientWidth, h = this.canvas.clientHeight;
      if (!w || !h || !this.baseW || !this.baseH) { this.scale = 1; this.tx = 0; this.ty = 0; return; }
      const pad = 40;
      const s = Math.max(Math.min((w - pad * 2) / this.baseW, (h - pad * 2) / this.baseH), 0.05);
      this.scale = s;
      this.tx = (w - this.baseW * s) / 2;
      this.ty = (h - this.baseH * s) / 2;
    }

    fitNow() {
      this._fit();
      this.render();
    }

    resize() {
      this._resizeCanvas();
      this.render();
    }

    render() {
      this._resizeCanvas();
      const ctx = this.ctx;
      const dpr = this._dpr;
      ctx.setTransform(dpr, 0, 0, dpr, 0, 0);
      const w = this.canvas.clientWidth, h = this.canvas.clientHeight;
      // 背景
      ctx.fillStyle = '#e9e7e2';
      ctx.fillRect(0, 0, w, h);

      const s = this.scale, tx = this.tx, ty = this.ty;
      ctx.setTransform(dpr * s, 0, 0, dpr * s, dpr * tx, dpr * ty);

      // 网格（浅色）
      ctx.strokeStyle = 'rgba(0,0,0,0.06)';
      ctx.lineWidth = 1 / s;
      ctx.beginPath();
      const gw = 30;
      const x0 = Math.floor(-tx / s / gw) * gw, y0 = Math.floor(-ty / s / gw) * gw;
      for (let x = x0; x < (w - tx) / s + gw; x += gw) { ctx.moveTo(x, (y0)); ctx.lineTo(x, (-ty / s) + h / s + gw); }
      for (let y = y0; y < (h - ty) / s + gw; y += gw) { ctx.moveTo(x0, y); ctx.lineTo(-tx / s + w / s, y); }
      ctx.stroke();

      // 底图
      if (this.baseCanvas) ctx.drawImage(this.baseCanvas, 0, 0);

      // 笔画（先渲染到 scratch，铅笔覆盖、橡皮擦除）
      if (this.strokes.length || this.current) {
        // 笔画离屏层：scratch 已是设备像素尺寸，需以单位变换合成
        const scratch = document.createElement('canvas');
        scratch.width = Math.max(2, Math.ceil(w * dpr));
        scratch.height = Math.max(2, Math.ceil(h * dpr));
        const sc = scratch.getContext('2d');
        sc.setTransform(dpr * s, 0, 0, dpr * s, dpr * tx, dpr * ty);
        const all = this.strokes.concat(this.current ? [this.current] : []);
        for (const st of all) this._drawStroke(sc, st, s);
        ctx.setTransform(1, 0, 0, 1, 0, 0);
        ctx.drawImage(scratch, 0, 0);
        ctx.setTransform(dpr * s, 0, 0, dpr * s, dpr * tx, dpr * ty);
      }
      ctx.setTransform(dpr, 0, 0, dpr, 0, 0);
    }

    _drawStroke(ctx, st, s) {
      if (st.points.length < 1) return;
      if (st.tool === 'eraser') {
        ctx.globalCompositeOperation = 'destination-out';
        ctx.lineCap = 'round';
        ctx.lineJoin = 'round';
        ctx.lineWidth = st.size;
        ctx.strokeStyle = 'rgba(0,0,0,1)';
      } else {
        ctx.globalCompositeOperation = 'source-over';
        ctx.lineCap = 'round';
        ctx.lineJoin = 'round';
        ctx.lineWidth = st.size;
        ctx.strokeStyle = st.color;
      }
      ctx.beginPath();
      ctx.moveTo(st.points[0].x, st.points[0].y);
      for (let i = 1; i < st.points.length; i++) ctx.lineTo(st.points[i].x, st.points[i].y);
      ctx.stroke();
      ctx.globalCompositeOperation = 'source-over';
    }

    _screenToWorld(sx, sy) {
      return { x: (sx - this.tx) / this.scale, y: (sy - this.ty) / this.scale };
    }

    _bindEvents() {
      const cv = this.canvas;
      cv.addEventListener('pointerdown', (e) => this._onPointerDown(e));
      cv.addEventListener('pointermove', (e) => this._onPointerMove(e));
      cv.addEventListener('pointerup', (e) => this._onPointerUp(e));
      cv.addEventListener('pointercancel', (e) => this._onPointerUp(e));
      cv.addEventListener('wheel', (e) => this._onWheel(e), { passive: false });
      cv.addEventListener('pointerleave', (e) => this._onPointerLeave(e));
    }

    _onPointerDown(e) {
      e.preventDefault();
      cvFocus(this.canvas);
      this.canvas.setPointerCapture(e.pointerId);
      const p = { id: e.pointerId, sx: e.offsetX, sy: e.offsetY };
      this.pointers.set(e.pointerId, p);

      const n = this.pointers.size;
      if (n >= 3) {
        // 三指（及以上）拖动画布
        this.current = null;
        this.pinch = null;
        this._pan3 = this._centroid();
        this.render();
        return;
      }
      if (n === 2) {
        this._beginPinch();
        this.current = null;
        this.render();
        return;
      }
      // 单指
      if (this.mode === 'pan' || this.readOnly) {
        this._lastPan = { sx: p.sx, sy: p.sy };
      } else {
        const w = this._screenToWorld(p.sx, p.sy);
        this.current = new Stroke(this.tool === 'eraser' ? 'eraser' : 'pen',
          this.penColor, this.tool === 'eraser' ? this.eraserSize : this.penSize);
        this.current.points.push(w);
        this.render();
      }
    }

    _beginPinch() {
      const pts = Array.from(this.pointers.values());
      const d = Math.hypot(pts[0].sx - pts[1].sx, pts[0].sy - pts[1].sy);
      this.pinch = {
        dist: d,
        scale: this.scale,
        mx: (pts[0].sx + pts[1].sx) / 2,
        my: (pts[0].sy + pts[1].sy) / 2,
        tx: this.tx, ty: this.ty
      };
    }

    // 当前活动指针的质心（用于三指拖动）
    _centroid() {
      const pts = Array.from(this.pointers.values());
      let x = 0, y = 0;
      for (const p of pts) { x += p.sx; y += p.sy; }
      const n = pts.length || 1;
      return { x: x / n, y: y / n };
    }

    _onPointerMove(e) {
      const p = this.pointers.get(e.pointerId);
      if (!p) return;
      const nsx = e.offsetX, nsy = e.offsetY;
      const dx = nsx - p.sx, dy = nsy - p.sy;
      p.sx = nsx; p.sy = nsy;

      const n = this.pointers.size;
      if (n >= 3) {
        // 三指（及以上）按质心位移拖动画布
        const c = this._centroid();
        const prev = this._pan3 || c;
        this.tx += c.x - prev.x;
        this.ty += c.y - prev.y;
        this._pan3 = c;
        this.render();
        return;
      }

      if (n === 2) {
        if (!this.pinch) this._beginPinch();
        const pts = Array.from(this.pointers.values());
        const d = Math.hypot(pts[0].sx - pts[1].sx, pts[0].sy - pts[1].sy);
        const cmx = (pts[0].sx + pts[1].sx) / 2, cmy = (pts[0].sy + pts[1].sy) / 2;
        const factor = d / this.pinch.dist;
        let ns = this.pinch.scale * factor;
        ns = Math.max(0.05, Math.min(8, ns));
        // 保持中点参考点固定
        const deltaScale = ns / this.scale;
        this.tx = cmx - (cmx - this.tx) * deltaScale;
        this.ty = cmy - (cmy - this.ty) * deltaScale;
        this.scale = ns;
        this.render();
        return;
      }

      if (this.mode === 'pan' || this.readOnly) {
        if (this._lastPan) {
          this.tx += dx; this.ty += dy;
          this._lastPan = { sx: nsx, sy: nsy };
          this.render();
        }
        return;
      }

      if (this.current) {
        const w = this._screenToWorld(nsx, nsy);
        this.current.points.push(w);
        this.render();
      }
    }

    _onPointerUp(e) {
      if (this.current) {
        // 合并过近的点，去重
        this.strokes.push(this.current);
        const st = this.current;
        this._cleanupStroke(st);
        if (this.onDirty) this.onDirty();
        this.current = null;
      }
      this.pointers.delete(e.pointerId);
      if (this.pointers.size < 3) this._pan3 = null;
      if (this.pointers.size < 2) this.pinch = null;
      if (this.pointers.size === 0) this._lastPan = null;
      this.render();
    }

    _cleanupStroke(st) {
      const pts = st.points;
      const out = [pts[0]];
      for (let i = 1; i < pts.length; i++) {
        const a = out[out.length - 1], b = pts[i];
        if (Math.hypot(b.x - a.x, b.y - a.y) > 0.8) out.push(b);
      }
      st.points = out;
      if (st.points.length === 1) {
        // 单点画一个点
      }
    }

    _onPointerLeave(e) {
      if (this.current) {
        this.strokes.push(this.current);
        this.current = null;
        if (this.onDirty) this.onDirty();
      }
      this.pointers.delete(e.pointerId);
      if (this.pointers.size < 3) this._pan3 = null;
      if (this.pointers.size < 2) this.pinch = null;
      if (this.pointers.size === 0) this._lastPan = null;
      this.render();
    }

    _onWheel(e) {
      e.preventDefault();
      const rect = this.canvas.getBoundingClientRect();
      const sx = e.clientX - rect.left, sy = e.clientY - rect.top;
      const factor = e.deltaY < 0 ? 1.1 : 1 / 1.1;
      this._zoomAt(sx, sy, factor);
    }

    _zoomAt(sx, sy, factor) {
      let ns = this.scale * factor;
      ns = Math.max(0.05, Math.min(8, ns));
      const wx = (sx - this.tx) / this.scale;
      const wy = (sy - this.ty) / this.scale;
      this.tx = sx - wx * ns;
      this.ty = sy - wy * ns;
      this.scale = ns;
      this.render();
    }

    zoomIn() { this._zoomAt(this.canvas.clientWidth / 2, this.canvas.clientHeight / 2, 1.2); }
    zoomOut() { this._zoomAt(this.canvas.clientWidth / 2, this.canvas.clientHeight / 2, 1 / 1.2); }

    // 导出合成结果 PNG blob (底图 + 笔画)
    toBlob(cb) {
      const c = document.createElement('canvas');
      let w = this.baseW, h = this.baseH;
      if (!w || !h) { w = 800; h = 1100; }
      c.width = Math.max(1, w);
      c.height = Math.max(1, h);
      const ctx = c.getContext('2d');
      ctx.fillStyle = '#ffffff';
      ctx.fillRect(0, 0, c.width, c.height);
      if (this.baseCanvas) ctx.drawImage(this.baseCanvas, 0, 0);
      // 仅在底图范围内的笔画可导出；超出部分裁切
      ctx.save();
      ctx.beginPath();
      ctx.rect(0, 0, c.width, c.height);
      ctx.clip();
      for (const st of this.strokes) this._drawStroke(ctx, st, 1);
      ctx.restore();
      c.toBlob(cb, 'image/png');
    }

    // 中心对准草稿纸
    centerContent() { this._fit(); this.render(); }
  }

  function cvFocus(cv) {
    try { cv.focus(); } catch (e) {}
    if (cv.scrollIntoView) { try { cv.scrollIntoView({ block: 'center' }); } catch (e) {} }
  }

  return { Board };
})();