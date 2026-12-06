// Command commentlint bans code comments with a ratchet. It counts the comment
// lines of every Go file and fails when a file has more than the baseline
// allows, or fewer without the baseline lowered to match. See
// docs/adr/0007-no-code-comments.md.
package main

import (
	"bufio"
	"errors"
	"flag"
	"fmt"
	"go/ast"
	"go/parser"
	"go/token"
	"io/fs"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strconv"
	"strings"
)

const baselineFile = ".comments-baseline"

var errCheck = errors.New("commentlint: check failed")

type comment struct {
	line  int
	lines int
	text  string
}

func main() {
	update := flag.Bool("update", false, "lower "+baselineFile+" to the current counts")
	list := flag.Bool("list", false, "print every banned comment")
	flag.Parse()
	if err := run(*update, *list); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}

func run(update, list bool) error {
	found, err := scan(".")
	if err != nil {
		return err
	}
	if list {
		printAll(found)
		return nil
	}
	baseline, exists, err := readBaseline(baselineFile)
	if err != nil {
		return err
	}
	if update {
		return writeBaseline(baselineFile, found, baseline, exists)
	}
	return compare(found, baseline)
}

func scan(root string) (map[string][]comment, error) {
	found := map[string][]comment{}
	err := filepath.WalkDir(root, func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if d.IsDir() {
			if path != root && (strings.HasPrefix(d.Name(), ".") || d.Name() == "testdata" || d.Name() == "vendor") {
				return filepath.SkipDir
			}
			return nil
		}
		if !strings.HasSuffix(path, ".go") {
			return nil
		}
		comments, err := bannedIn(path)
		if err != nil {
			return err
		}
		if len(comments) > 0 {
			found[filepath.ToSlash(path)] = comments
		}
		return nil
	})
	if err != nil {
		return nil, fmt.Errorf("commentlint: %w", err)
	}
	return found, nil
}

func bannedIn(path string) ([]comment, error) {
	fset := token.NewFileSet()
	f, err := parser.ParseFile(fset, path, nil, parser.ParseComments)
	if err != nil {
		return nil, fmt.Errorf("parse %s: %w", path, err)
	}
	allowed := map[*ast.CommentGroup]bool{}
	if !strings.HasSuffix(path, "_test.go") {
		allowAPIDocs(f, allowed)
	}
	var out []comment
	for _, g := range f.Comments {
		if allowed[g] {
			continue
		}
		for _, c := range g.List {
			if directive.MatchString(c.Text) {
				continue
			}
			out = append(out, comment{
				line:  fset.Position(c.Pos()).Line,
				lines: strings.Count(c.Text, "\n") + 1,
				text:  c.Text,
			})
		}
	}
	return out, nil
}

var directive = regexp.MustCompile(`^//(go:|nolint|lint:|export |extern |line |[a-z0-9]+:[a-z])`)

func allowAPIDocs(f *ast.File, allowed map[*ast.CommentGroup]bool) {
	allowed[f.Doc] = true
	for _, decl := range f.Decls {
		switch d := decl.(type) {
		case *ast.FuncDecl:
			if d.Name.IsExported() && (d.Recv == nil || exportedRecv(d.Recv)) {
				allowed[d.Doc] = true
			}
		case *ast.GenDecl:
			allowGenDecl(d, allowed)
		}
	}
}

func allowGenDecl(d *ast.GenDecl, allowed map[*ast.CommentGroup]bool) {
	for _, spec := range d.Specs {
		switch s := spec.(type) {
		case *ast.TypeSpec:
			if !s.Name.IsExported() {
				continue
			}
			allowed[d.Doc], allowed[s.Doc], allowed[s.Comment] = true, true, true
			if st, ok := s.Type.(*ast.StructType); ok {
				allowFields(st.Fields, allowed)
			}
			if it, ok := s.Type.(*ast.InterfaceType); ok {
				allowFields(it.Methods, allowed)
			}
		case *ast.ValueSpec:
			if slices.ContainsFunc(s.Names, func(n *ast.Ident) bool { return n.IsExported() }) {
				allowed[d.Doc], allowed[s.Doc], allowed[s.Comment] = true, true, true
			}
		}
	}
}

func allowFields(fields *ast.FieldList, allowed map[*ast.CommentGroup]bool) {
	for _, field := range fields.List {
		exported := len(field.Names) == 0 ||
			slices.ContainsFunc(field.Names, func(n *ast.Ident) bool { return n.IsExported() })
		if exported {
			allowed[field.Doc], allowed[field.Comment] = true, true
		}
	}
}

func exportedRecv(recv *ast.FieldList) bool {
	t := recv.List[0].Type
	for {
		switch x := t.(type) {
		case *ast.StarExpr:
			t = x.X
		case *ast.IndexExpr:
			t = x.X
		case *ast.IndexListExpr:
			t = x.X
		case *ast.Ident:
			return x.IsExported()
		default:
			return false
		}
	}
}

func count(comments []comment) int {
	n := 0
	for _, c := range comments {
		n += c.lines
	}
	return n
}

func printAll(found map[string][]comment) {
	total := 0
	for _, path := range sortedKeys(found) {
		for _, c := range found[path] {
			fmt.Printf("%s:%d: %s\n", path, c.line, firstLine(c.text))
		}
		total += count(found[path])
	}
	fmt.Printf("%d banned comment lines\n", total)
}

func compare(found map[string][]comment, baseline map[string]int) error {
	var failures []string
	for _, path := range sortedKeys(found) {
		if got, allowed := count(found[path]), baseline[path]; got > allowed {
			failures = append(failures,
				fmt.Sprintf("%s: %d comment lines, the baseline allows %d:", path, got, allowed))
			for _, c := range found[path] {
				failures = append(failures, fmt.Sprintf("  %s:%d: %s", path, c.line, firstLine(c.text)))
			}
		}
	}
	for _, path := range sortedKeys(baseline) {
		if got := count(found[path]); got < baseline[path] {
			failures = append(failures, fmt.Sprintf(
				"%s: %d comment lines, below the baseline of %d: run go run ./internal/commentlint -update",
				path, got, baseline[path]))
		}
	}
	if len(failures) == 0 {
		return nil
	}
	return fmt.Errorf("%w\n%s\nCode comments are banned: see docs/adr/0007-no-code-comments.md",
		errCheck, strings.Join(failures, "\n"))
}

func readBaseline(path string) (map[string]int, bool, error) {
	f, err := os.Open(path)
	if errors.Is(err, fs.ErrNotExist) {
		return map[string]int{}, false, nil
	}
	if err != nil {
		return nil, false, fmt.Errorf("commentlint: %w", err)
	}
	defer f.Close()
	out := map[string]int{}
	sc := bufio.NewScanner(f)
	for sc.Scan() {
		fields := strings.Fields(sc.Text())
		if len(fields) == 0 {
			continue
		}
		n, convErr := strconv.Atoi(fields[len(fields)-1])
		if len(fields) != 2 || convErr != nil {
			return nil, false, fmt.Errorf("%w: %s: bad line %q", errCheck, path, sc.Text())
		}
		out[fields[0]] = n
	}
	if scanErr := sc.Err(); scanErr != nil {
		return nil, false, fmt.Errorf("commentlint: %w", scanErr)
	}
	return out, true, nil
}

func writeBaseline(path string, found map[string][]comment, old map[string]int, exists bool) error {
	var b strings.Builder
	var rising []string
	for _, p := range sortedKeys(found) {
		n := count(found[p])
		if exists && n > old[p] {
			rising = append(rising, fmt.Sprintf("%s: %d > %d", p, n, old[p]))
			continue
		}
		fmt.Fprintf(&b, "%s %d\n", p, n)
	}
	if len(rising) > 0 {
		return fmt.Errorf("%w: -update only lowers the baseline; delete these comments:\n%s",
			errCheck, strings.Join(rising, "\n"))
	}
	if err := os.WriteFile(path, []byte(b.String()), 0o600); err != nil {
		return fmt.Errorf("commentlint: %w", err)
	}
	return nil
}

func firstLine(s string) string {
	line, _, _ := strings.Cut(s, "\n")
	return line
}

func sortedKeys[V any](m map[string]V) []string {
	keys := make([]string, 0, len(m))
	for k := range m {
		keys = append(keys, k)
	}
	slices.Sort(keys)
	return keys
}
