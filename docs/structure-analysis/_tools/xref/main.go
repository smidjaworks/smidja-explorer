// xref: cross-border uses for a proposed cut of package app.
// usage: xref -dir <pkgdir> -spec <specfile> [-pkg reflib/internal/app]
package main

import (
	"bufio"
	"flag"
	"fmt"
	"go/ast"
	"go/token"
	"go/types"
	"os"
	"path/filepath"
	"sort"
	"strings"

	"golang.org/x/tools/go/packages"
)

type decl struct {
	file   string
	name   string
	recv   string
	pos    token.Pos
	end    token.Pos
	moved  bool
	lower  bool
	lines  int
}

type spec struct {
	files    map[string]bool
	names    map[string]bool // file.go:Name or Recv.Name or Recv.*
	excludes map[string]bool
}

func readSpec(path string) spec {
	s := spec{map[string]bool{}, map[string]bool{}, map[string]bool{}}
	f, err := os.Open(path)
	if err != nil {
		panic(err)
	}
	defer f.Close()
	sc := bufio.NewScanner(f)
	for sc.Scan() {
		l := strings.TrimSpace(sc.Text())
		if i := strings.Index(l, "#"); i >= 0 {
			l = strings.TrimSpace(l[:i])
		}
		if l == "" {
			continue
		}
		switch {
		case strings.HasPrefix(l, "-"):
			s.excludes[l[1:]] = true
		case strings.Contains(l, ":") || (!strings.HasSuffix(l, ".go")):
			s.names[l] = true
		default:
			s.files[l] = true
		}
	}
	return s
}

func recvName(fd *ast.FuncDecl) string {
	if fd.Recv == nil || len(fd.Recv.List) == 0 {
		return ""
	}
	t := fd.Recv.List[0].Type
	if st, ok := t.(*ast.StarExpr); ok {
		t = st.X
	}
	switch x := t.(type) {
	case *ast.IndexExpr:
		t = x.X
	case *ast.IndexListExpr:
		t = x.X
	}
	if id, ok := t.(*ast.Ident); ok {
		return id.Name
	}
	return "?"
}

func (s spec) isMoved(d *decl) bool {
	full := d.name
	if d.recv != "" {
		full = d.recv + "." + d.name
	}
	key := d.file + ":" + full
	if s.excludes[key] || s.excludes[full] {
		return false
	}
	if s.files[d.file] {
		return true
	}
	if s.names[key] || s.names[full] {
		return true
	}
	if d.recv != "" && (s.names[d.recv+".*"] || s.names[d.file+":"+d.recv+".*"]) {
		return true
	}
	return false
}

type use struct {
	file string
	test bool
}

type objInfo struct {
	obj   types.Object
	decl  *decl
	users map[string]int
	ntest int
	nprod int
}

func kindOf(o types.Object) string {
	switch x := o.(type) {
	case *types.Func:
		if sig, ok := x.Type().(*types.Signature); ok && sig.Recv() != nil {
			return "method"
		}
		return "func"
	case *types.Var:
		if x.IsField() {
			return "field"
		}
		return "var"
	case *types.Const:
		return "const"
	case *types.TypeName:
		return "type"
	}
	return "other"
}

func qual(o types.Object) string {
	switch x := o.(type) {
	case *types.Func:
		if sig, ok := x.Type().(*types.Signature); ok && sig.Recv() != nil {
			return typeName(sig.Recv().Type()) + "." + x.Name()
		}
	case *types.Var:
		if x.IsField() {
			return "(field)." + x.Name()
		}
	}
	return o.Name()
}

func typeName(t types.Type) string {
	if p, ok := t.(*types.Pointer); ok {
		t = p.Elem()
	}
	switch n := t.(type) {
	case *types.Named:
		return n.Obj().Name()
	case *types.Alias:
		return n.Obj().Name()
	}
	return t.String()
}

func main() {
	dir := flag.String("dir", ".", "package dir")
	specPath := flag.String("spec", "", "spec file")
	lowerPath := flag.String("lower", "", "spec of decls already in lower packages")
	helpersPath := flag.String("helpers", "", "helper spec: report users by cluster and deps")
	clustersPath := flag.String("clusters", "", "cluster rules")
	fieldsOf := flag.String("fields", "", "report the fields of this struct type")
	flag.Parse()
	sp := spec{map[string]bool{}, map[string]bool{}, map[string]bool{}}
	if *specPath != "" {
		sp = readSpec(*specPath)
	}
	var lp *spec
	if *lowerPath != "" {
		l := readSpec(*lowerPath)
		lp = &l
	}
	cfg := &packages.Config{Mode: packages.LoadAllSyntax, Dir: *dir, Tests: true}
	pkgs, err := packages.Load(cfg, ".")
	if err != nil {
		panic(err)
	}
	var pkg *packages.Package
	for _, p := range pkgs {
		if strings.HasSuffix(p.ID, ".test]") && !strings.HasSuffix(p.PkgPath, "_test") && !strings.HasSuffix(p.ID, ".test") {
			pkg = p
		}
	}
	if pkg == nil {
		for _, p := range pkgs {
			fmt.Fprintln(os.Stderr, "pkg", p.ID)
		}
		panic("no test variant")
	}
	for _, e := range pkg.Errors {
		fmt.Fprintln(os.Stderr, "ERR", e)
	}
	if *fieldsOf != "" {
		fieldReport(pkg, *fieldsOf, readClusters(*clustersPath))
		return
	}
	fset := pkg.Fset
	var decls []*decl
	fileOf := map[*ast.File]string{}
	for _, f := range pkg.Syntax {
		fn := filepath.Base(fset.File(f.Pos()).Name())
		fileOf[f] = fn
		for _, d := range f.Decls {
			switch x := d.(type) {
			case *ast.FuncDecl:
				decls = append(decls, &decl{file: fn, name: x.Name.Name, recv: recvName(x), pos: x.Pos(), end: x.End()})
			case *ast.GenDecl:
				for _, s := range x.Specs {
					pos, end := s.Pos(), s.End()
					if len(x.Specs) == 1 {
						pos, end = x.Pos(), x.End()
					}
					switch y := s.(type) {
					case *ast.TypeSpec:
						decls = append(decls, &decl{file: fn, name: y.Name.Name, pos: pos, end: end})
					case *ast.ValueSpec:
						for _, n := range y.Names {
							decls = append(decls, &decl{file: fn, name: n.Name, pos: pos, end: end})
						}
					}
				}
			}
		}
	}
	for _, d := range decls {
		d.moved = sp.isMoved(d)
		if lp != nil && !d.moved && lp.isMoved(d) {
			d.lower = true
		}
		d.lines = fset.Position(d.end).Line - fset.Position(d.pos).Line + 1
	}
	sort.Slice(decls, func(i, j int) bool { return decls[i].pos < decls[j].pos })
	find := func(p token.Pos) *decl {
		i := sort.Search(len(decls), func(i int) bool { return decls[i].end >= p })
		for ; i < len(decls); i++ {
			if decls[i].pos <= p && p <= decls[i].end {
				return decls[i]
			}
			if decls[i].pos > p {
				break
			}
		}
		return nil
	}
	if *helpersPath != "" {
		helperReport(pkg, decls, find, readSpec(*helpersPath), readClusters(*clustersPath))
		return
	}
	// report moved decls
	movedFiles := map[string]int{}
	for _, d := range decls {
		if d.moved {
			movedFiles[d.file] += 0
		}
	}
	fmt.Println("## MOVED DECLS (file: names)")
	byFile := map[string][]string{}
	for _, d := range decls {
		if d.moved {
			n := d.name
			if d.recv != "" {
				n = d.recv + "." + n
			}
			byFile[d.file] = append(byFile[d.file], n)
		}
	}
	keys := sortedKeys(byFile)
	for _, k := range keys {
		whole := true
		for _, d := range decls {
			if d.file == k && !d.moved {
				whole = false
			}
		}
		if whole {
			fmt.Printf("%s: WHOLE FILE (%d decls)\n", k, len(byFile[k]))
		} else {
			fmt.Printf("%s: PART %s\n", k, strings.Join(byFile[k], ", "))
		}
	}
	info := pkg.TypesInfo
	out := map[types.Object]*objInfo{} // moved objs used by stay
	in := map[types.Object]*objInfo{}  // stay objs used by moved
	low := map[types.Object]*objInfo{}
	bad := map[types.Object]*objInfo{}
	pkgTypes := pkg.Types
	for id, o := range info.Uses {
		if o == nil || o.Pkg() != pkgTypes {
			continue
		}
		switch x := o.(type) {
		case *types.Func:
			o = x.Origin()
		case *types.Var:
			o = x.Origin()
		}
		if o.Parent() != nil && o.Parent() != pkgTypes.Scope() && kindOf(o) != "field" && kindOf(o) != "method" {
			continue // local
		}
		ud := find(id.Pos())
		od := find(o.Pos())
		if ud == nil || od == nil {
			continue
		}
		uf := filepath.Base(fset.Position(id.Pos()).Filename)
		var m map[types.Object]*objInfo
		switch {
		case ud.moved && od.lower:
			m = low
		case ud.lower && od.moved:
			m = bad
		case ud.lower || od.lower || ud.moved == od.moved:
			continue
		case od.moved:
			m = out
		default:
			m = in
		}
		oi := m[o]
		if oi == nil {
			oi = &objInfo{obj: o, decl: od, users: map[string]int{}}
			m[o] = oi
		}
		oi.users[uf]++
		if strings.HasSuffix(uf, "_test.go") {
			oi.ntest++
		} else {
			oi.nprod++
		}
	}
	printMap("## MOVED objects used from STAYING side (need export/forward/stay)", out)
	printMap("## STAYING objects used by MOVED side (must move / be handed / cut wrong)", in)
	printMap("## LOWER-package objects used by MOVED side (unexported ones must be exported there)", low)
	printMap("## ERROR: LOWER uses MOVED", bad)
	// methods whose receiver is on the other side
	fmt.Println("## METHODS split from their receiver type")
	typeSide := map[string]bool{}
	for _, d := range decls {
		if d.recv == "" {
			if _, ok := pkgTypes.Scope().Lookup(d.name).(*types.TypeName); ok {
				typeSide[d.name] = d.moved
			}
		}
	}
	for _, d := range decls {
		if d.recv != "" {
			if ts, ok := typeSide[d.recv]; ok && ts != d.moved {
				fmt.Printf("  %s.%s in %s (method moved=%v, type moved=%v)\n", d.recv, d.name, d.file, d.moved, ts)
			}
		}
	}
	// composite literals across
	fmt.Println("## COMPOSITE LITERALS of a type across the border")
	for _, f := range pkg.Syntax {
		ast.Inspect(f, func(n ast.Node) bool {
			cl, ok := n.(*ast.CompositeLit)
			if !ok {
				return true
			}
			tv, ok := info.Types[cl]
			if !ok {
				return true
			}
			t := tv.Type
			if p, ok := t.(*types.Pointer); ok {
				t = p.Elem()
			}
			nt, ok := t.(*types.Named)
			if !ok || nt.Obj().Pkg() != pkgTypes {
				return true
			}
			od := find(nt.Obj().Pos())
			ud := find(cl.Pos())
			if od == nil || ud == nil || od.moved == ud.moved {
				return true
			}
			keyed := len(cl.Elts) == 0
			if len(cl.Elts) > 0 {
				_, keyed = cl.Elts[0].(*ast.KeyValueExpr)
			}
			fields := []string{}
			for _, e := range cl.Elts {
				if kv, ok := e.(*ast.KeyValueExpr); ok {
					if id, ok := kv.Key.(*ast.Ident); ok {
						fields = append(fields, id.Name)
					}
				}
			}
			pos := fset.Position(cl.Pos())
			fmt.Printf("  %s{%s} at %s:%d (type moved=%v) keyed=%v\n", nt.Obj().Name(), strings.Join(fields, ","), filepath.Base(pos.Filename), pos.Line, od.moved, keyed)
			return true
		})
	}
}

func sortedKeys[V any](m map[string]V) []string {
	k := make([]string, 0, len(m))
	for x := range m {
		k = append(k, x)
	}
	sort.Strings(k)
	return k
}

func printMap(title string, m map[types.Object]*objInfo) {
	fmt.Println(title)
	list := make([]*objInfo, 0, len(m))
	for _, v := range m {
		list = append(list, v)
	}
	sort.Slice(list, func(i, j int) bool {
		if list[i].decl.file != list[j].decl.file {
			return list[i].decl.file < list[j].decl.file
		}
		return qual(list[i].obj) < qual(list[j].obj)
	})
	for _, v := range list {
		exp := "unexp"
		if v.obj.Exported() {
			exp = "EXP"
		}
		owner := ""
		if kindOf(v.obj) == "field" {
			owner = " in " + v.decl.name
		}
		users := sortedKeys(v.users)
		parts := []string{}
		for _, u := range users {
			parts = append(parts, fmt.Sprintf("%s(%d)", u, v.users[u]))
		}
		fmt.Printf("  %-6s %-5s %-40s [%s%s] prod=%d test=%d <- %s\n", kindOf(v.obj), exp, qual(v.obj), v.decl.file, owner, v.nprod, v.ntest, strings.Join(parts, " "))
	}
}
