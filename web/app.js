/* Catppuccin Mocha Cytoscape theme */
const cyStyle = [
  {
    selector: 'node[type="pkg"]',
    style: {
      'background-color': '#181825',
      'background-opacity': 0.55,
      'border-color': '#313244',
      'border-style': 'dashed',
      'border-width': 1,
      'label': 'data(label)',
      'color': '#7f849c',
      'font-size': 11,
      'font-family': 'ui-monospace, SFMono-Regular, monospace',
      'text-valign': 'top',
      'text-halign': 'left',
      'text-margin-x': 10,
      'text-margin-y': -6,
      'padding': 22,
      'shape': 'round-rectangle',
    },
  },
  {
    selector: 'node[type="fn"]',
    style: {
      'background-color': '#1e1e2e',
      'border-color': '#45475a',
      'border-width': 1.5,
      'label': 'data(label)',
      'color': '#cdd6f4',
      'font-size': 12,
      'font-family': 'Inter, system-ui, sans-serif',
      'font-weight': 500,
      'text-valign': 'center',
      'text-halign': 'center',
      'width': 'label',
      'height': 38,
      'padding': '16px',
      'shape': 'round-rectangle',
    },
  },
  {
    selector: 'node.entry',
    style: {
      'background-color': '#1b2b27',
      'border-color': '#a6e3a1',
      'border-width': 2.2,
      'color': '#a6e3a1',
    },
  },
  {
    selector: 'node.unreachable',
    style: {
      'border-color': '#f38ba8',
      'border-style': 'dashed',
      'border-width': 2,
    },
  },
  {
    selector: 'node.boundary',
    style: {
      'background-color': '#242038',
      'border-color': '#cba6f7',
      'color': '#cba6f7',
      'shape': 'round-rectangle',
    },
  },
  {
    selector: 'node.touched',
    style: {
      'background-color': '#322626',
      'border-color': '#fab387',
      'border-width': 2.2,
      'color': '#fab387',
    },
  },
  {
    selector: 'node.touched.entry',
    style: {
      'background-color': '#322626',
      'border-color': '#a6e3a1',
      'border-width': 2.6,
      'color': '#a6e3a1',
    },
  },
  {
    selector: 'node.generated',
    style: {
      'background-color': '#313244',
      'color': '#6c7086',
    },
  },
  {
    selector: 'node[type="fn"]:selected',
    style: {
      'border-color': '#89b4fa',
      'border-width': 2.5,
      'background-color': '#262b44',
      'color': '#cdd6f4',
    },
  },
  {
    selector: 'edge',
    style: {
      'width': 1.6,
      'line-color': '#89b4fa',
      'line-opacity': 0.45,
      'target-arrow-color': '#89b4fa',
      'target-arrow-shape': 'triangle',
      'curve-style': 'bezier',
      'control-point-step-size': 48,
      'arrow-scale': 0.85,
    },
  },
  {
    selector: 'edge.dynamic',
    style: {
      'line-color': '#74c7ec',
      'line-opacity': 0.75,
      'target-arrow-color': '#74c7ec',
      'line-style': 'dashed',
      'label': 'dynamic',
      'font-size': 10,
      'color': '#a6adc8',
      'text-background-color': '#1e1e2e',
      'text-background-opacity': 0.95,
      'text-background-padding': 4,
      'text-background-shape': 'roundrectangle',
      'text-border-color': '#313244',
      'text-border-width': 1,
      'text-border-opacity': 1,
    },
  },
  {
    selector: 'edge.candidate',
    style: {
      'line-color': '#f9e2af',
      'line-opacity': 0.85,
      'target-arrow-color': '#f9e2af',
      'line-style': 'dotted',
      'label': 'candidate',
      'font-size': 10,
      'color': '#f9e2af',
      'text-background-color': '#1e1e2e',
      'text-background-opacity': 0.95,
      'text-background-padding': 4,
      'text-background-shape': 'roundrectangle',
      'text-border-color': '#45475a',
      'text-border-width': 1,
      'text-border-opacity': 1,
    },
  },
  {
    selector: 'edge.upstream',
    style: {
      'line-color': '#fab387',
      'target-arrow-color': '#fab387',
      'line-opacity': 1,
      'width': 2.6,
      'z-index': 10,
    },
  },
  {
    selector: 'edge.downstream',
    style: {
      'line-color': '#94e2d5',
      'target-arrow-color': '#94e2d5',
      'line-opacity': 1,
      'width': 2.6,
      'z-index': 10,
    },
  },
  {
    selector: '.dimmed',
    style: {
      'opacity': 0.16,
    },
  },
  /* Semantic zoom: Obsidian-style constellation when zoomed out */
  {
    selector: 'node[type="pkg"].overview',
    style: {
      'background-opacity': 0.16,
      'border-opacity': 0.35,
      'font-size': 18,
      'color': '#a6adc8',
    },
  },
  {
    selector: 'node[type="fn"].overview',
    style: {
      'shape': 'ellipse',
      'width': 'data(dotSize)',
      'height': 'data(dotSize)',
      'padding': 0,
      'background-color': '#89b4fa',
      'border-color': '#11111b',
      'border-width': 2,
      'text-opacity': 0,
    },
  },
  {
    selector: 'node.touched.overview',
    style: { 'background-color': '#fab387' },
  },
  {
    selector: 'node.entry.overview',
    style: { 'background-color': '#a6e3a1' },
  },
  {
    selector: 'node.touched.entry.overview',
    style: {
      'background-color': '#fab387',
      'border-color': '#a6e3a1',
      'border-width': 3,
    },
  },
  {
    selector: 'node.unreachable.overview',
    style: { 'background-color': '#f38ba8' },
  },
  {
    selector: 'node.boundary.overview',
    style: { 'background-color': '#cba6f7' },
  },
  {
    selector: 'node.generated.overview',
    style: { 'background-color': '#6c7086' },
  },
  {
    selector: 'node[type="fn"].overview.hovered, node[type="fn"].overview:selected',
    style: {
      'text-opacity': 1,
      'text-valign': 'bottom',
      'text-margin-y': 10,
      'font-size': 16,
      'color': '#cdd6f4',
      'text-background-color': '#1e1e2e',
      'text-background-opacity': 0.94,
      'text-background-padding': 5,
      'text-background-shape': 'roundrectangle',
      'border-color': '#cdd6f4',
      'border-width': 3,
      'z-index': 20,
    },
  },
  {
    selector: 'edge.overview',
    style: {
      'width': 1.1,
      'line-opacity': 0.28,
      'target-arrow-shape': 'none',
      'text-opacity': 0,
    },
  },
  {
    selector: 'edge.overview.upstream',
    style: {
      'width': 2.6,
      'line-opacity': 0.95,
      'line-color': '#fab387',
    },
  },
  {
    selector: 'edge.overview.downstream',
    style: {
      'width': 2.6,
      'line-opacity': 0.95,
      'line-color': '#94e2d5',
    },
  },
];

const OVERVIEW_ZOOM = 0.55;

let graphData = null;
let cy = null;
let toastTimer = null;
let scopeMode = 'diff'; // 'diff' | 'all'
let layoutMode = 'flow'; // 'flow' (ELK) | 'constellation' (cose)
let layoutDirection = 'RIGHT';
let showPkgBoxes = null; // null = auto (>1 package)
let currentDepth = 1;
let selectedFn = null;
let lastSource = null;
let isolatedId = null;
let inOverview = false;
const pinnedPositions = new Map();

let wheelTargetZoom = null;
let wheelAnchor = null;
let wheelRaf = null;

function showToast(msg) {
  const el = document.getElementById('toast');
  el.textContent = msg;
  el.classList.remove('hidden');
  clearTimeout(toastTimer);
  toastTimer = setTimeout(() => el.classList.add('hidden'), 2400);
}

async function copyFallback(target, prefix = '') {
  try {
    await navigator.clipboard.writeText(target);
    showToast(prefix ? `${prefix}; copied ${target}` : `Copied ${target}`);
  } catch {
    showToast(prefix ? `${prefix} (${target})` : target);
  }
}

async function openLocation(file, line) {
  if (!file || !line) return;
  const target = `${file}:${line}`;
  try {
    const res = await fetch('/api/open', {
      method: 'POST',
      headers: { 'Content-Type': 'application/json' },
      body: JSON.stringify({ file, line }),
    });
    if (!res.ok) {
      const reason = (await res.text()).trim() || `HTTP ${res.status}`;
      await copyFallback(target, reason);
      return;
    }
    const data = await res.json();
    if (data.opened) {
      showToast(`Opened ${data.target} in nvim`);
    } else {
      await copyFallback(data.target);
    }
  } catch (err) {
    await copyFallback(target, `open failed: ${err.message}`);
  }
}

const GO_KEYWORDS = new Set([
  'break', 'case', 'chan', 'const', 'continue', 'default', 'defer', 'else',
  'fallthrough', 'for', 'func', 'go', 'goto', 'if', 'import', 'interface',
  'map', 'package', 'range', 'return', 'select', 'struct', 'switch', 'type', 'var',
]);

const GO_BUILTINS = new Set([
  'any', 'append', 'bool', 'byte', 'cap', 'clear', 'close', 'comparable',
  'complex', 'complex64', 'complex128', 'copy', 'delete', 'error', 'false',
  'float32', 'float64', 'imag', 'int', 'int8', 'int16', 'int32', 'int64',
  'iota', 'len', 'make', 'max', 'min', 'new', 'nil', 'panic', 'print',
  'println', 'real', 'recover', 'rune', 'string', 'true', 'uint', 'uint8',
  'uint16', 'uint32', 'uint64', 'uintptr',
]);

const GO_TOKEN_RE = /(\/\/[^\n]*|\/\*[\s\S]*?\*\/|"(?:\\.|[^"\\])*"|`[^`]*`|'(?:\\.|[^'\\])*'|\b0[xX][0-9a-fA-F_]+\b|\b\d+(?:\.\d+)?\b|\b[A-Za-z_][A-Za-z0-9_]*\b)/g;

function highlightGoLine(line, container) {
  let last = 0;
  GO_TOKEN_RE.lastIndex = 0;
  let m;
  while ((m = GO_TOKEN_RE.exec(line)) !== null) {
    if (m.index > last) {
      container.appendChild(document.createTextNode(line.slice(last, m.index)));
    }
    const tok = m[0];
    let cls = '';
    if (tok.startsWith('//') || tok.startsWith('/*')) {
      cls = 'tok-com';
    } else if (tok[0] === '"' || tok[0] === '`' || tok[0] === "'") {
      cls = 'tok-str';
    } else if (tok[0] >= '0' && tok[0] <= '9') {
      cls = 'tok-num';
    } else if (GO_KEYWORDS.has(tok)) {
      cls = 'tok-kw';
    } else if (GO_BUILTINS.has(tok)) {
      cls = 'tok-bi';
    } else if (line[GO_TOKEN_RE.lastIndex] === '(') {
      cls = 'tok-fn';
    } else if (tok[0] >= 'A' && tok[0] <= 'Z') {
      cls = 'tok-type';
    }
    if (cls) {
      const span = document.createElement('span');
      span.className = cls;
      span.textContent = tok;
      container.appendChild(span);
    } else {
      container.appendChild(document.createTextNode(tok));
    }
    last = GO_TOKEN_RE.lastIndex;
  }
  if (last < line.length) {
    container.appendChild(document.createTextNode(line.slice(last)));
  }
}

function renderCodeLines(box, data) {
  box.innerHTML = '';
  data.lines.forEach((line, idx) => {
    const row = document.createElement('div');
    row.className = 'code-line';
    const ln = document.createElement('span');
    ln.className = 'code-ln';
    ln.textContent = String(data.start + idx);
    const txt = document.createElement('span');
    txt.className = 'code-txt';
    highlightGoLine(line, txt);
    row.append(ln, txt);
    box.appendChild(row);
  });
}

async function loadSourcePreview(fn) {
  const section = document.getElementById('source-section');
  const box = document.getElementById('detail-source');
  lastSource = null;
  if (!fn.file || !fn.line) {
    section.classList.add('hidden');
    return;
  }
  section.classList.remove('hidden');
  box.textContent = 'Loading…';
  try {
    const params = new URLSearchParams({
      file: fn.file,
      start: String(fn.line),
      end: String(fn.endLine || fn.line + 40),
    });
    const res = await fetch(`/api/source?${params}`);
    if (!res.ok) {
      box.textContent = `Could not load source (HTTP ${res.status})`;
      return;
    }
    lastSource = await res.json();
    renderCodeLines(box, lastSource);
  } catch (err) {
    box.textContent = `Could not load source: ${err.message}`;
  }
}

function openCodeModal() {
  if (!selectedFn || !lastSource) return;
  document.getElementById('modal-title').textContent = selectedFn.id;
  document.getElementById('modal-sub').textContent = `${selectedFn.file}:${selectedFn.line}–${selectedFn.endLine || selectedFn.line}`;
  renderCodeLines(document.getElementById('modal-source'), lastSource);
  document.getElementById('code-modal').classList.remove('hidden');
}

function closeCodeModal() {
  document.getElementById('code-modal').classList.add('hidden');
}

function selectNodeById(id, openInEditor = false) {
  if (!cy) return;
  const node = cy.getElementById(id);
  if (node.empty()) return;
  cy.elements().unselect();
  node.select();
  highlightChain(node);
  showDetails(node);
  if (openInEditor) {
    const fn = node.data('meta');
    openLocation(fn.file, fn.line);
  } else {
    cy.animate({ center: { eles: node } }, { duration: 180 });
  }
}

function highlightChain(node) {
  cy.elements().removeClass('upstream downstream dimmed');
  const up = node.predecessors();
  const down = node.successors();
  const chain = node.union(up).union(down);
  cy.elements('node[type="fn"], edge').not(chain).addClass('dimmed');
  up.edges().addClass('upstream');
  down.edges().addClass('downstream');
}

function showDetails(node) {
  const fn = node.data('meta');
  selectedFn = fn;

  // Ensure Inspector panel is visible on Details tab.
  document.getElementById('inspector-card').classList.remove('hidden');
  document.getElementById('panel-open-btn').classList.add('hidden');
  document.querySelectorAll('.tab').forEach((t) => t.classList.toggle('active', t.dataset.tab === 'details'));
  document.getElementById('tab-details').classList.remove('hidden');
  document.getElementById('tab-tests').classList.add('hidden');
  document.getElementById('tab-unresolved').classList.add('hidden');

  document.getElementById('details-empty').classList.add('hidden');
  document.getElementById('details-content').classList.remove('hidden');
  document.getElementById('detail-name').textContent = fn.id;
  document.getElementById('detail-loc').textContent = fn.file ? `${fn.file}:${fn.line}` : (fn.boundary ? 'external boundary' : '—');

  const tags = document.getElementById('detail-tags');
  tags.innerHTML = '';
  const addTag = (text, tip, cls = '') => {
    const span = document.createElement('span');
    span.className = `tag has-tip ${cls}`.trim();
    span.textContent = text;
    span.dataset.tip = tip;
    tags.appendChild(span);
  };
  if (fn.pkg) addTag(fn.pkg, 'Go package defining this function.');
  if (scopeMode === 'diff') addTag(`depth ${fn.depth}`, 'Shortest call-hop distance from a touched function (0 = touched).');
  if (fn.touched) addTag('touched', 'Source lines changed between base and your working tree.', 'touched');
  if (fn.entryPoint) addTag('entry point', 'No production function calls it: main, init, exported API, or a framework callback.', 'entry');
  if (fn.unreachable) addTag('unreachable', 'No production caller or framework callback reaches this function.', 'unreachable');
  if (fn.boundary) addTag('boundary', 'External dependency module or stdlib package.', 'boundary');
  if (fn.generated) addTag('generated', 'Defined in a file marked "Code generated … DO NOT EDIT."', 'generated');

  document.getElementById('detail-open-btn').disabled = !fn.file || !fn.line;
  const focusBtn = document.getElementById('detail-focus-btn');
  focusBtn.classList.toggle('active', isolatedId === fn.id);
  focusBtn.textContent = isolatedId === fn.id ? 'Show all' : 'Focus chain';

  const callers = node.incomers('node[type="fn"]').map((n) => n.data('meta'));
  const callees = node.outgoers('node[type="fn"]').map((n) => n.data('meta'));
  renderNavChips('detail-callers', 'callers-count', callers, 'caller');
  renderNavChips('detail-callees', 'callees-count', callees, 'callee');

  loadSourcePreview(fn);
}

function renderNavChips(containerId, countId, list, cls) {
  document.getElementById(countId).textContent = String(list.length);
  const el = document.getElementById(containerId);
  el.innerHTML = '';
  if (list.length === 0) {
    const empty = document.createElement('span');
    empty.className = 'panel-empty';
    empty.textContent = 'None';
    el.appendChild(empty);
    return;
  }
  for (const fn of list) {
    const btn = document.createElement('button');
    btn.type = 'button';
    btn.className = `nav-chip ${cls}`;
    btn.textContent = fn.label;
    btn.title = fn.id;
    btn.addEventListener('click', () => selectNodeById(fn.id, false));
    el.appendChild(btn);
  }
}

function buildElements(data, maxDepth, focusIds = null) {
  const visible = new Set();
  const pkgs = new Set();
  const elements = [];

  for (const fn of data.functions) {
    if (scopeMode === 'diff' && fn.depth > maxDepth) continue;
    if (focusIds && !focusIds.has(fn.id)) continue;
    visible.add(fn.id);
    if (fn.pkg) pkgs.add(fn.pkg);
  }

  const useBoxes = showPkgBoxes === null ? pkgs.size > 1 : showPkgBoxes;
  document.getElementById('pkg-btn').classList.toggle('active', useBoxes);

  if (useBoxes) {
    for (const pkg of [...pkgs].sort()) {
      elements.push({
        data: { id: `pkg:${pkg}`, label: pkg, type: 'pkg' },
      });
    }
  }

  const degree = new Map();
  for (const e of data.edges) {
    if (!visible.has(e.caller) || !visible.has(e.callee)) continue;
    degree.set(e.caller, (degree.get(e.caller) || 0) + 1);
    degree.set(e.callee, (degree.get(e.callee) || 0) + 1);
  }

  for (const fn of data.functions) {
    if (!visible.has(fn.id)) continue;
    const classes = [];
    if (fn.touched) classes.push('touched');
    if (fn.entryPoint) classes.push('entry');
    if (fn.unreachable) classes.push('unreachable');
    if (fn.boundary) classes.push('boundary');
    if (fn.generated) classes.push('generated');
    const deg = degree.get(fn.id) || 0;
    const dotSize = 14 + Math.min(deg * 4, 28) + (fn.touched || fn.entryPoint ? 6 : 0);
    const nodeData = {
      id: fn.id,
      label: fn.label,
      type: 'fn',
      dotSize,
      meta: fn,
    };
    if (useBoxes && fn.pkg) nodeData.parent = `pkg:${fn.pkg}`;
    elements.push({ data: nodeData, classes: classes.join(' ') });
  }

  for (const e of data.edges) {
    if (!visible.has(e.caller) || !visible.has(e.callee)) continue;
    elements.push({
      data: {
        id: `${e.caller}->${e.callee}`,
        source: e.caller,
        target: e.callee,
      },
      classes: e.kind,
    });
  }
  return elements;
}

function syncOverviewMode() {
  if (!cy) return;
  const shouldOverview = layoutMode === 'constellation' || cy.zoom() < OVERVIEW_ZOOM;
  if (shouldOverview === inOverview) return;
  inOverview = shouldOverview;
  cy.elements().toggleClass('overview', inOverview);
}

function makeLayout() {
  if (layoutMode === 'constellation') {
    return {
      name: 'cose',
      animate: false,
      fit: true,
      padding: 64,
      nodeRepulsion: () => 8000,
      idealEdgeLength: () => 80,
      gravity: 0.35,
    };
  }
  return {
    name: 'elk',
    elk: {
      algorithm: 'layered',
      'elk.direction': layoutDirection,
      'elk.hierarchyHandling': 'INCLUDE_CHILDREN',
      'elk.spacing.nodeNode': 38,
      'elk.layered.spacing.nodeNodeBetweenLayers': 96,
    },
    fit: true,
    padding: 64,
  };
}

function bindSmoothWheel(container) {
  container.addEventListener('wheel', (e) => {
    if (!cy) return;
    e.preventDefault();
    const rect = container.getBoundingClientRect();
    wheelAnchor = { x: e.clientX - rect.left, y: e.clientY - rect.top };
    if (wheelTargetZoom === null) wheelTargetZoom = cy.zoom();

    const delta = Math.max(-80, Math.min(80, e.deltaY));
    const speed = e.ctrlKey ? 0.003 : 0.00065;
    const next = wheelTargetZoom * Math.exp(-delta * speed);
    wheelTargetZoom = Math.max(cy.minZoom(), Math.min(cy.maxZoom(), next));

    if (wheelRaf !== null) return;
    const step = () => {
      if (!cy || wheelTargetZoom === null) {
        wheelRaf = null;
        return;
      }
      const cur = cy.zoom();
      const diff = wheelTargetZoom - cur;
      if (Math.abs(diff) < 0.0008) {
        cy.zoom({ level: wheelTargetZoom, renderedPosition: wheelAnchor });
        wheelTargetZoom = null;
        wheelRaf = null;
        return;
      }
      cy.zoom({ level: cur + diff * 0.25, renderedPosition: wheelAnchor });
      wheelRaf = requestAnimationFrame(step);
    };
    wheelRaf = requestAnimationFrame(step);
  }, { passive: false });
}

function renderGraph(maxDepth, focusIds = null) {
  currentDepth = maxDepth;
  inOverview = false;
  wheelTargetZoom = null;
  const elements = buildElements(graphData, maxDepth, focusIds);
  document.getElementById('empty-state').classList.toggle('hidden', elements.length > 0);
  if (cy) cy.destroy();
  cy = cytoscape({
    container: document.getElementById('cy'),
    elements,
    style: cyStyle,
    minZoom: 0.12,
    maxZoom: 2.5,
    userZoomingEnabled: false,
    layout: makeLayout(),
  });

  cy.one('layoutstop', () => {
    if (!focusIds && pinnedPositions.size > 0) {
      cy.batch(() => {
        for (const [id, pos] of pinnedPositions) {
          const n = cy.getElementById(id);
          if (n.nonempty()) n.position(pos);
        }
      });
    }
    syncOverviewMode();
    if (isolatedId) {
      const n = cy.getElementById(isolatedId);
      if (n.nonempty()) {
        n.select();
        highlightChain(n);
      }
    }
  });

  cy.on('zoom', syncOverviewMode);
  syncOverviewMode();

  cy.on('dragfree', 'node[type="fn"]', (evt) => {
    const n = evt.target;
    pinnedPositions.set(n.id(), { ...n.position() });
  });

  cy.on('mouseover', 'node[type="fn"]', (evt) => {
    evt.target.addClass('hovered');
  });
  cy.on('mouseout', 'node[type="fn"]', (evt) => {
    evt.target.removeClass('hovered');
  });

  cy.on('tap', 'node[type="fn"]', (evt) => {
    const node = evt.target;
    highlightChain(node);
    showDetails(node);
    const fn = node.data('meta');
    openLocation(fn.file, fn.line);
  });

  cy.on('tap', (evt) => {
    if (evt.target === cy) {
      cy.elements().removeClass('upstream downstream dimmed');
    }
  });
}

function renderLists(data) {
  const datalist = document.getElementById('fn-datalist');
  datalist.innerHTML = '';
  for (const fn of data.functions) {
    const opt = document.createElement('option');
    opt.value = fn.id;
    datalist.appendChild(opt);
  }

  document.getElementById('test-count').textContent = data.testCode.length;
  const testList = document.getElementById('test-list');
  testList.innerHTML = '';
  if (data.testCode.length === 0) {
    const li = document.createElement('li');
    li.className = 'panel-empty';
    li.textContent = 'No test code reaches the change.';
    testList.appendChild(li);
  }
  for (const t of data.testCode) {
    const li = document.createElement('li');
    li.textContent = t.name;
    if (t.file && t.line) {
      li.className = 'clickable';
      li.title = `${t.file}:${t.line}`;
      li.addEventListener('click', () => openLocation(t.file, t.line));
    }
    testList.appendChild(li);
  }

  document.getElementById('unresolved-count').textContent = data.unresolved.length;
  const unresolvedList = document.getElementById('unresolved-list');
  unresolvedList.innerHTML = '';
  if (data.unresolved.length === 0) {
    const li = document.createElement('li');
    li.className = 'panel-empty';
    li.textContent = 'None in blast radius.';
    unresolvedList.appendChild(li);
  }
  for (const u of data.unresolved) {
    const li = document.createElement('li');
    li.textContent = u;
    unresolvedList.appendChild(li);
  }

  const otherPanel = document.getElementById('other-unresolved-panel');
  otherPanel.classList.toggle('hidden', data.otherUnresolved.length === 0);
  if (data.otherUnresolved.length > 0) {
    document.getElementById('other-unresolved-count').textContent = data.otherUnresolved.length;
    const otherList = document.getElementById('other-unresolved-list');
    otherList.innerHTML = '';
    for (const u of data.otherUnresolved) {
      const li = document.createElement('li');
      li.textContent = u;
      otherList.appendChild(li);
    }
  }
}

function exitIsolation() {
  isolatedId = null;
  document.getElementById('isolate-reset-btn').classList.add('hidden');
  renderGraph(currentDepth);
}

async function loadScope(scope) {
  scopeMode = scope;
  isolatedId = null;
  pinnedPositions.clear();
  document.getElementById('isolate-reset-btn').classList.add('hidden');
  document.getElementById('scope-diff-btn').classList.toggle('active', scope === 'diff');
  document.getElementById('scope-all-btn').classList.toggle('active', scope === 'all');

  const url = scope === 'all' ? '/api/graph?scope=all' : '/api/graph';
  const res = await fetch(url);
  if (!res.ok) {
    const text = (await res.text()).trim();
    throw new Error(text ? `HTTP ${res.status}: ${text}` : `HTTP ${res.status}`);
  }
  graphData = await res.json();

  document.getElementById('base-label').textContent = scope === 'all' ? 'whole module' : graphData.base;
  document.getElementById('summary-pill').textContent = scope === 'all'
    ? `${graphData.functions.length} functions & boundaries · ${graphData.edges.length} edges`
    : `${graphData.transitiveCount} transitive callers · ${graphData.entryCount} entry points`;
  document.getElementById('stats-chip').textContent = graphData.stats;

  const isDiff = scope === 'diff';
  document.getElementById('depth-wrap').classList.toggle('hidden', !isDiff);
  document.getElementById('depth-divider').classList.toggle('hidden', !isDiff);

  const slider = document.getElementById('depth-slider');
  const depthValue = document.getElementById('depth-value');
  const maxD = Math.max(1, graphData.maxDepth);
  slider.min = '1';
  slider.max = String(maxD);
  slider.value = '1';
  slider.disabled = maxD <= 1;
  depthValue.textContent = `1/${maxD}`;

  renderLists(graphData);
  renderGraph(1);
}

function setupControls() {
  bindSmoothWheel(document.getElementById('cy'));

  document.getElementById('scope-diff-btn').addEventListener('click', () => loadScope('diff'));
  document.getElementById('scope-all-btn').addEventListener('click', () => loadScope('all'));

  const search = document.getElementById('search-input');
  search.addEventListener('change', () => {
    const q = search.value.trim().toLowerCase();
    if (!q || !graphData) return;
    const match = graphData.functions.find((f) => f.id.toLowerCase() === q)
      || graphData.functions.find((f) => f.id.toLowerCase().includes(q));
    if (match) {
      if (scopeMode === 'diff' && match.depth > currentDepth) {
        document.getElementById('depth-slider').value = String(match.depth);
        document.getElementById('depth-value').textContent = `${match.depth}/${Math.max(1, graphData.maxDepth)}`;
        renderGraph(match.depth);
      }
      selectNodeById(match.id, false);
    }
  });
  document.addEventListener('keydown', (e) => {
    if (e.key === 'Escape') {
      closeCodeModal();
      return;
    }
    if (e.key === '/' && document.activeElement !== search) {
      e.preventDefault();
      search.focus();
      search.select();
    }
  });

  // Resizable inspector panel (drag left edge)
  const panelEl = document.getElementById('inspector-card');
  const resizer = document.getElementById('inspector-resizer');
  resizer.addEventListener('pointerdown', (e) => {
    e.preventDefault();
    resizer.classList.add('dragging');
    resizer.setPointerCapture(e.pointerId);
    const startX = e.clientX;
    const startW = panelEl.getBoundingClientRect().width;
    const onMove = (ev) => {
      const nextW = Math.max(280, Math.min(window.innerWidth * 0.75, startW + (startX - ev.clientX)));
      panelEl.style.width = `${nextW}px`;
    };
    const onUp = () => {
      resizer.classList.remove('dragging');
      resizer.removeEventListener('pointermove', onMove);
      resizer.removeEventListener('pointerup', onUp);
      resizer.removeEventListener('pointercancel', onUp);
    };
    resizer.addEventListener('pointermove', onMove);
    resizer.addEventListener('pointerup', onUp);
    resizer.addEventListener('pointercancel', onUp);
  });

  document.getElementById('source-expand-btn').addEventListener('click', openCodeModal);
  document.getElementById('modal-close-btn').addEventListener('click', closeCodeModal);
  document.getElementById('code-modal').addEventListener('click', (e) => {
    if (e.target.id === 'code-modal') closeCodeModal();
  });
  document.getElementById('modal-open-btn').addEventListener('click', () => {
    if (selectedFn) openLocation(selectedFn.file, selectedFn.line);
  });

  document.getElementById('zoom-in-btn').addEventListener('click', () => {
    if (!cy) return;
    wheelTargetZoom = null;
    cy.animate({ zoom: { level: Math.min(cy.maxZoom(), cy.zoom() * 1.15), renderedPosition: { x: cy.width() / 2, y: cy.height() / 2 } } }, { duration: 150 });
  });
  document.getElementById('zoom-out-btn').addEventListener('click', () => {
    if (!cy) return;
    wheelTargetZoom = null;
    cy.animate({ zoom: { level: Math.max(cy.minZoom(), cy.zoom() / 1.15), renderedPosition: { x: cy.width() / 2, y: cy.height() / 2 } } }, { duration: 150 });
  });
  document.getElementById('fit-btn').addEventListener('click', () => {
    if (!cy) return;
    wheelTargetZoom = null;
    cy.animate({ fit: { padding: 64 } }, { duration: 180 });
  });
  document.getElementById('grid-btn').addEventListener('click', (e) => {
    e.currentTarget.classList.toggle('active');
    document.getElementById('cy').classList.toggle('canvas-grid');
  });
  document.getElementById('pkg-btn').addEventListener('click', () => {
    const active = document.getElementById('pkg-btn').classList.contains('active');
    showPkgBoxes = !active;
    if (graphData) renderGraph(currentDepth);
  });
  document.getElementById('dir-btn').addEventListener('click', (e) => {
    pinnedPositions.clear();
    layoutMode = 'flow';
    document.getElementById('constellation-btn').classList.remove('active');
    layoutDirection = layoutDirection === 'RIGHT' ? 'DOWN' : 'RIGHT';
    e.currentTarget.classList.toggle('active', layoutDirection === 'DOWN');
    if (graphData) renderGraph(currentDepth);
  });
  document.getElementById('constellation-btn').addEventListener('click', (e) => {
    pinnedPositions.clear();
    layoutMode = layoutMode === 'constellation' ? 'flow' : 'constellation';
    e.currentTarget.classList.toggle('active', layoutMode === 'constellation');
    if (graphData) renderGraph(currentDepth);
  });

  document.getElementById('depth-slider').addEventListener('input', (e) => {
    const d = Number(e.target.value);
    document.getElementById('depth-value').textContent = `${d}/${Math.max(1, graphData.maxDepth)}`;
    isolatedId = null;
    document.getElementById('isolate-reset-btn').classList.add('hidden');
    renderGraph(d);
  });

  document.getElementById('isolate-reset-btn').addEventListener('click', exitIsolation);

  const panel = document.getElementById('inspector-card');
  const reopen = document.getElementById('panel-open-btn');
  document.getElementById('panel-toggle-btn').addEventListener('click', () => {
    panel.classList.add('hidden');
    reopen.classList.remove('hidden');
  });
  reopen.addEventListener('click', () => {
    panel.classList.remove('hidden');
    reopen.classList.add('hidden');
  });

  for (const tab of document.querySelectorAll('.tab')) {
    tab.addEventListener('click', () => {
      document.querySelectorAll('.tab').forEach((t) => t.classList.remove('active'));
      tab.classList.add('active');
      const target = tab.dataset.tab;
      document.getElementById('tab-details').classList.toggle('hidden', target !== 'details');
      document.getElementById('tab-tests').classList.toggle('hidden', target !== 'tests');
      document.getElementById('tab-unresolved').classList.toggle('hidden', target !== 'unresolved');
    });
  }

  document.getElementById('detail-open-btn').addEventListener('click', () => {
    if (selectedFn) openLocation(selectedFn.file, selectedFn.line);
  });

  document.getElementById('detail-focus-btn').addEventListener('click', () => {
    if (!selectedFn || !cy) return;
    if (isolatedId === selectedFn.id) {
      exitIsolation();
      return;
    }
    const node = cy.getElementById(selectedFn.id);
    if (node.empty()) return;
    const ids = new Set();
    node.union(node.predecessors()).union(node.successors()).nodes('[type="fn"]').forEach((n) => ids.add(n.id()));
    isolatedId = selectedFn.id;
    document.getElementById('isolate-reset-btn').classList.remove('hidden');
    document.getElementById('detail-focus-btn').classList.add('active');
    document.getElementById('detail-focus-btn').textContent = 'Show all';
    renderGraph(currentDepth, ids);
  });
}

async function init() {
  setupControls();
  try {
    await loadScope('diff');
    if (graphData.functions.length === 0) {
      await loadScope('all');
    }
  } catch (err) {
    const empty = document.getElementById('empty-state');
    empty.textContent = `Failed to load graph: ${err.message}`;
    empty.classList.remove('hidden');
    showToast(`Failed to load graph: ${err.message}`);
  }
}

init();
