package main

import (
	"bufio"
	"flag"
	"fmt"
	"go/parser"
	"go/token"
	"io/fs"
	"os"
	"path/filepath"
	"sort"
	"strconv"
	"strings"
)

const baselineFile = ".comment-baseline"

type count struct {
	comments  int
	wholeLine int
}

func main() {
	update := flag.Bool("update", false, "lower the baseline to the current counts")
	report := flag.Bool("report", false, "print every file's comment lines and exit")
	flag.Parse()

	current, err := countAll(".")
	if err != nil {
		fail(err)
	}
	if *report {
		printReport(current)
		return
	}
	baseline, err := readBaseline(baselineFile)
	if err != nil {
		fail(err)
	}

	var over []string
	lowered := false
	for path, c := range current {
		allowed := baseline[path]
		switch {
		case c.comments > allowed:
			over = append(over, fmt.Sprintf("%s: %d comment lines, baseline allows %d", path, c.comments, allowed))
		case c.comments < allowed:
			lowered = true
		}
	}
	for path := range baseline {
		if _, ok := current[path]; !ok {
			lowered = true
		}
	}
	sort.Strings(over)

	if len(over) > 0 {
		fmt.Fprintln(os.Stderr, "Comments are banned in this repository (see 'No code comments' in docs/ADR.md).")
		fmt.Fprintln(os.Stderr, "Put the reason in a well-named function, a test or docs/ADR.md instead:")
		for _, o := range over {
			fmt.Fprintln(os.Stderr, "  "+o)
		}
		os.Exit(1)
	}
	if *update {
		if err := writeBaseline(baselineFile, current); err != nil {
			fail(err)
		}
		fmt.Println("baseline updated")
		return
	}
	if lowered {
		fmt.Println("Fewer comments than the baseline. Lock it in: go run ./tools/commentratchet -update")
	}
}

func countAll(root string) (map[string]count, error) {
	out := map[string]count{}
	err := filepath.WalkDir(root, func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		name := d.Name()
		if d.IsDir() {
			if path != root && strings.HasPrefix(name, ".") && name != ".github" || name == "vendor" {
				return filepath.SkipDir
			}
			return nil
		}
		var c count
		switch filepath.Ext(name) {
		case ".go":
			c, err = countGo(path)
		case ".yml", ".yaml":
			c, err = countYAML(path)
		default:
			return nil
		}
		if err != nil {
			return fmt.Errorf("%s: %w", path, err)
		}
		if c.comments > 0 {
			out[filepath.ToSlash(path)] = c
		}
		return nil
	})
	return out, err
}

func countGo(path string) (count, error) {
	src, err := os.ReadFile(path)
	if err != nil {
		return count{}, err
	}
	fset := token.NewFileSet()
	f, err := parser.ParseFile(fset, path, src, parser.ParseComments)
	if err != nil {
		return count{}, err
	}
	lines := strings.Split(string(src), "\n")
	var c count
	for _, g := range f.Comments {
		for _, cm := range g.List {
			start := fset.Position(cm.Pos())
			end := fset.Position(cm.End())
			n := end.Line - start.Line + 1
			c.comments += n
			if strings.TrimSpace(lines[start.Line-1][:start.Column-1]) == "" {
				c.wholeLine += n
			}
		}
	}
	return c, nil
}

func countYAML(path string) (count, error) {
	f, err := os.Open(path)
	if err != nil {
		return count{}, err
	}
	defer f.Close()
	var c count
	s := bufio.NewScanner(f)
	for s.Scan() {
		line := s.Text()
		i := yamlCommentStart(line)
		if i < 0 {
			continue
		}
		c.comments++
		if strings.TrimSpace(line[:i]) == "" {
			c.wholeLine++
		}
	}
	return c, s.Err()
}

func yamlCommentStart(line string) int {
	var quote rune
	for i, r := range line {
		switch {
		case quote != 0:
			if r == quote {
				quote = 0
			}
		case r == '"' || r == '\'':
			quote = r
		case r == '#' && (i == 0 || line[i-1] == ' ' || line[i-1] == '\t'):
			return i
		}
	}
	return -1
}

func readBaseline(path string) (map[string]int, error) {
	out := map[string]int{}
	b, err := os.ReadFile(path)
	if os.IsNotExist(err) {
		return out, nil
	}
	if err != nil {
		return nil, err
	}
	for i, line := range strings.Split(string(b), "\n") {
		fields := strings.Fields(line)
		if len(fields) == 0 {
			continue
		}
		if len(fields) != 2 {
			return nil, fmt.Errorf("%s:%d: want \"<count> <path>\"", path, i+1)
		}
		n, err := strconv.Atoi(fields[0])
		if err != nil {
			return nil, fmt.Errorf("%s:%d: %w", path, i+1, err)
		}
		out[fields[1]] = n
	}
	return out, nil
}

func writeBaseline(path string, current map[string]count) error {
	paths := sortedPaths(current)
	var b strings.Builder
	for _, p := range paths {
		fmt.Fprintf(&b, "%d %s\n", current[p].comments, p)
	}
	return os.WriteFile(path, []byte(b.String()), 0o644)
}

func printReport(current map[string]count) {
	total, whole := 0, 0
	for _, p := range sortedPaths(current) {
		c := current[p]
		total += c.comments
		whole += c.wholeLine
		fmt.Printf("%4d comment lines (%d on their own line)  %s\n", c.comments, c.wholeLine, p)
	}
	fmt.Printf("%4d comment lines (%d on their own line)  total\n", total, whole)
}

func sortedPaths(m map[string]count) []string {
	paths := make([]string, 0, len(m))
	for p := range m {
		paths = append(paths, p)
	}
	sort.Strings(paths)
	return paths
}

func fail(err error) {
	fmt.Fprintln(os.Stderr, err)
	os.Exit(1)
}
