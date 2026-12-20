const cyStyle = [
  {
    selector: 'node[type="pkg"]',
    style: {
      'background-color': '#151924',
      'border-color': '#30384d',
      'border-width': 1,
      'label': 'data(label)',
      'color': '#8b93a7',
      'font-size': 11,
      'font-family': 'ui-monospace, monospace',
      'text-valign': 'top',
      'text-halign': 'left',
      'text-margin-x': 6,
      'text-margin-y': -4,
      'padding': 16,
      'shape': 'round-rectangle',
    },
  },
  {
    selector: 'node[type="fn"]',
    style: {
      'background-color': '#1e2433',
      'border-color': '#4b5563',
      'border-width': 1.5,
      'label': 'data(label)',
      'color': '#e6e9ef',
      'font-size': 12,
      'font-family': 'ui-monospace, monospace',
      'text-valign': 'center',
      'text-halign': 'center',
      'width': 'label',
      'height': 28,
      'padding': '10px',
      'shape': 'round-rectangle',
    },
  },
  {
    selector: 'node.touched',
    style: {
      'background-color': '#452c0e',
      'border-color': '#f59e0b',
      'border-width': 2.5,
    },
  },
  {
    selector: 'node.generated',
    style: {
      'background-color': '#252830',
      'color': '#8b93a7',
    },
  },
  {
    selector: 'node.entry',
    style: {
      'border-color': '#34d399',
      'border-width': 2.5,
    },
  },
  {
    selector: 'node.unreachable',
    style: {
      'border-color': '#f87171',
      'border-style': 'dashed',
      'border-width': 2,
    },
  },
  {
    selector: 'node.boundary',
    style: {
      'background-color': '#262b38',
      'border-color': '#6b7280',
      'color': '#cbd5e1',
      'shape': 'round-tag',
    },
  },
  {
    selector: 'edge',
    style: {
      'width': 1.6,
      'line-color': '#64748b',
      'target-arrow-color': '#64748b',
      'target-arrow-shape': 'triangle',
      'curve-style': 'taxi',
      'arrow-scale': 0.9,
    },
  },
  {
    selector: 'edge.dynamic',
    style: {
      'line-color': '#60a5fa',
      'target-arrow-color': '#60a5fa',
      'line-style': 'dashed',
      'label': 'dynamic',
      'font-size': 9,
      'color': '#60a5fa',
      'text-background-color': '#0f1117',
      'text-background-opacity': 0.85,
      'text-background-padding': 2,
    },
  },
  {
    selector: 'edge.candidate',
    style: {
      'line-color': '#f59e0b',
      'target-arrow-color': '#f59e0b',
      'line-style': 'dotted',
      'label': 'candidate',
      'font-size': 9,
      'color': '#f59e0b',
      'text-background-color': '#0f1117',
      'text-background-opacity': 0.85,
      'text-background-padding': 2,
    },
  },
];

let graphData = null;
let cy = null;
let toastTimer = null;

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

function buildElements(data, maxDepth) {
  const visible = new Set();
  const pkgs = new Set();
  const elements = [];

  for (const fn of data.functions) {
    if (fn.depth > maxDepth) continue;
    visible.add(fn.id);
    if (fn.pkg) pkgs.add(fn.pkg);
  }

  for (const pkg of [...pkgs].sort()) {
    elements.push({
      data: { id: `pkg:${pkg}`, label: pkg, type: 'pkg' },
    });
  }

  for (const fn of data.functions) {
    if (!visible.has(fn.id)) continue;
    const classes = [];
    if (fn.touched) classes.push('touched');
    if (fn.entryPoint) classes.push('entry');
    if (fn.unreachable) classes.push('unreachable');
    if (fn.boundary) classes.push('boundary');
    if (fn.generated) classes.push('generated');
    const nodeData = {
      id: fn.id,
      label: fn.label,
      type: 'fn',
      file: fn.file || '',
      line: fn.line || 0,
    };
    if (fn.pkg) nodeData.parent = `pkg:${fn.pkg}`;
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

function renderGraph(maxDepth) {
  const elements = buildElements(graphData, maxDepth);
  document.getElementById('empty-state').classList.toggle('hidden', elements.length > 0);
  if (cy) cy.destroy();
  cy = cytoscape({
    container: document.getElementById('cy'),
    elements,
    style: cyStyle,
    layout: {
      name: 'elk',
      elk: {
        algorithm: 'layered',
        'elk.direction': 'DOWN',
        'elk.hierarchyHandling': 'INCLUDE_CHILDREN',
        'elk.spacing.nodeNode': 24,
        'elk.layered.spacing.nodeNodeBetweenLayers': 40,
      },
      fit: true,
      padding: 24,
    },
  });
  cy.on('tap', 'node[type="fn"]', (evt) => {
    const d = evt.target.data();
    openLocation(d.file, d.line);
  });
}

function renderSidebar(data) {
  document.getElementById('test-count').textContent = data.testCode.length;
  const testList = document.getElementById('test-list');
  testList.innerHTML = '';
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
  for (const u of data.unresolved) {
    const li = document.createElement('li');
    li.textContent = u;
    unresolvedList.appendChild(li);
  }

  const otherPanel = document.getElementById('other-unresolved-panel');
  if (data.otherUnresolved.length > 0) {
    otherPanel.classList.remove('hidden');
    document.getElementById('other-unresolved-count').textContent = data.otherUnresolved.length;
    const otherList = document.getElementById('other-unresolved-list');
    otherList.innerHTML = '';
    for (const u of data.otherUnresolved) {
      const li = document.createElement('li');
      li.textContent = u;
      otherList.appendChild(li);
    }
  }

  document.getElementById('stats-footer').textContent = data.stats;
}

async function init() {
  try {
    const res = await fetch('/api/graph');
    if (!res.ok) {
      const text = (await res.text()).trim();
      throw new Error(text ? `HTTP ${res.status}: ${text}` : `HTTP ${res.status}`);
    }
    graphData = await res.json();
  } catch (err) {
    const empty = document.getElementById('empty-state');
    empty.textContent = `Failed to load graph: ${err.message}`;
    empty.classList.remove('hidden');
    showToast(`Failed to load graph: ${err.message}`);
    return;
  }

  document.getElementById('base-label').textContent = graphData.base;
  document.getElementById('summary-pill').textContent =
    `${graphData.transitiveCount} transitive callers · ${graphData.entryCount} entry points`;

  const slider = document.getElementById('depth-slider');
  const depthValue = document.getElementById('depth-value');
  const maxD = Math.max(1, graphData.maxDepth);
  slider.min = '1';
  slider.max = String(maxD);
  slider.value = '1';
  slider.disabled = maxD <= 1;
  depthValue.textContent = `1 / ${maxD}`;

  slider.addEventListener('input', () => {
    const d = Number(slider.value);
    depthValue.textContent = `${d} / ${maxD}`;
    renderGraph(d);
  });

  document.getElementById('fit-btn').addEventListener('click', () => {
    if (cy) cy.fit(undefined, 24);
  });

  renderSidebar(graphData);
  renderGraph(1);
}

init();
