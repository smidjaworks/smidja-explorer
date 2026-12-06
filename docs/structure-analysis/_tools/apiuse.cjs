// Lists value imports of ../api in views and classifies each api export as calling Go or pure.
const ts = require(process.argv[2] + "/node_modules/typescript");
const fs = require("fs");
const path = require("path");
const src = process.argv[2] + "/src";
const apiDir = src + "/api";

function parse(f) {
  return ts.createSourceFile(f, fs.readFileSync(f, "utf8"), ts.ScriptTarget.Latest, true, f.endsWith("x") ? ts.ScriptKind.TSX : ts.ScriptKind.TS);
}
function ids(node, out) {
  if (ts.isIdentifier(node)) out.add(node.text);
  if (ts.isTypeNode(node)) return;
  ts.forEachChild(node, (c) => ids(c, out));
  return out;
}
// api exports
const decls = {}; // name -> {file, refs:Set, kind}
const goRoots = new Set(); // identifiers in each file that are Go
const fileGo = {};
for (const f of fs.readdirSync(apiDir)) {
  if (!f.endsWith(".ts") || f.includes(".test.") || f === "index.ts") continue;
  const sf = parse(path.join(apiDir, f));
  const go = new Set(["Events", "on", "Call", "Browser", "Window", "Clipboard", "Application", "System", "Dialogs"]);
  for (const st of sf.statements) {
    if (ts.isImportDeclaration(st) && st.importClause && !st.importClause.isTypeOnly) {
      const m = st.moduleSpecifier.text;
      const isGo = (m.includes("bindings") && !m.endsWith("models")) || m.includes("@wailsio");
      const nb = st.importClause.namedBindings;
      if (nb && ts.isNamespaceImport(nb) && isGo) go.add(nb.name.text);
      if (nb && ts.isNamedImports(nb) && isGo) nb.elements.forEach((e) => !e.isTypeOnly && go.add(e.name.text));
    }
  }
  fileGo[f] = go;
  const add = (name, node, kind) => {
    decls[name] = { file: f, refs: ids(node, new Set()), kind, go };
  };
  for (const st of sf.statements) {
    const exp = st.modifiers && st.modifiers.some((m) => m.kind === ts.SyntaxKind.ExportKeyword);
    if (ts.isFunctionDeclaration(st) && st.name) add(st.name.text, st, exp ? "function" : "local");
    if (ts.isVariableStatement(st))
      st.declarationList.declarations.forEach((d) => ts.isIdentifier(d.name) && add(d.name.text, d, exp ? (d.initializer && (ts.isArrowFunction(d.initializer) || ts.isFunctionExpression(d.initializer)) ? "function" : "const") : "local"));
    if (ts.isClassDeclaration(st) && st.name) add(st.name.text, st, exp ? "class" : "local");
    if (ts.isEnumDeclaration(st)) add(st.name.text, st, exp ? "enum" : "local");
  }
}
const memo = {};
function callsGo(name, seen = new Set()) {
  if (name in memo) return memo[name];
  const d = decls[name];
  if (!d || seen.has(name)) return false;
  seen.add(name);
  let r = false;
  for (const i of d.refs) {
    if (i === name) continue;
    if (d.go.has(i)) { r = true; break; }
    if (decls[i] && callsGo(i, seen)) { r = true; break; }
  }
  memo[name] = r;
  return r;
}
// views
const out = [];
const vdir = src + "/views";
for (const f of fs.readdirSync(vdir).sort()) {
  if (!/\.tsx?$/.test(f) || f.includes(".test.")) continue;
  const sf = parse(path.join(vdir, f));
  const names = new Map();
  let ns = null;
  for (const st of sf.statements) {
    if (!ts.isImportDeclaration(st) || !st.importClause || st.importClause.isTypeOnly) continue;
    const m = st.moduleSpecifier.text;
    if (!/^\.\.\/api(\/|$)/.test(m)) continue;
    const nb = st.importClause.namedBindings;
    if (nb && ts.isNamespaceImport(nb)) ns = nb.name.text;
    if (nb && ts.isNamedImports(nb)) nb.elements.forEach((e) => !e.isTypeOnly && names.set((e.propertyName || e.name).text, []));
  }
  if (!ns && names.size === 0) continue;
  const walk = (n) => {
    if (ns && ts.isPropertyAccessExpression(n) && ts.isIdentifier(n.expression) && n.expression.text === ns) {
      const nm = n.name.text;
      if (!names.has(nm)) names.set(nm, []);
      names.get(nm).push(sf.getLineAndCharacterOfPosition(n.getStart()).line + 1);
    } else if (ts.isIdentifier(n) && names.has(n.text) && !ts.isImportSpecifier(n.parent)) {
      names.get(n.text).push(sf.getLineAndCharacterOfPosition(n.getStart()).line + 1);
    }
    ts.forEachChild(n, walk);
  };
  walk(sf);
  for (const [nm, lines] of names) {
    const d = decls[nm];
    const cls = d ? (callsGo(nm) ? "GO" : "pure-" + d.kind) : "type-or-unknown";
    if (cls === "type-or-unknown" && lines.length === 0) continue;
    out.push([f, nm, cls, d ? d.file : "?", [...new Set(lines)].join(",")].join("\t"));
  }
}
console.log(out.join("\n"));
