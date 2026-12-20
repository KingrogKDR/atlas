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
