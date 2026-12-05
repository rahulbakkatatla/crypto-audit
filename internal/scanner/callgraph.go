package scanner

import (
	"bufio"
	"os"
	"regexp"
	"strings"

	"quantumready/internal/model"
)

// callgraph-lite: index method declarations across a repo, then record
// call sites into those methods. Answers "who calls the crypto code?"
// without a full parser — real call graphs land with tree-sitter (v1.5).
var reCallSite = regexp.MustCompile(`\b([a-zA-Z_]\w*)\s*\(`)

func buildJavaCallGraph(root string, javaFiles []string) []model.CallEdge {
	// pass 1: index every method declaration
	index := map[string][]string{} // name -> files declaring it
	for _, path := range javaFiles {
		forEachLine(path, func(line string) bool {
			if m := reMethodDecl.FindStringSubmatch(line); m != nil &&
				!methodKeywords[m[1]] && !strings.Contains(line, "=") {
				index[m[1]] = append(index[m[1]], rel(root, path))
			}
			return true
		})
	}
	if len(index) == 0 {
		return nil
	}

	// pass 2: track enclosing method, record calls into indexed methods
	var edges []model.CallEdge
	seen := map[string]bool{}
	for _, path := range javaFiles {
		relPath := rel(root, path)
		depth := 0
		lineNo := 0
		var stack []struct {
			name  string
			depth int
		}
		forEachLine(path, func(line string) bool {
			lineNo++
			for len(stack) > 0 && depth < stack[len(stack)-1].depth {
				stack = stack[:len(stack)-1]
			}
			isDecl := false
			if m := reMethodDecl.FindStringSubmatch(line); m != nil &&
				!methodKeywords[m[1]] && !strings.Contains(line, "=") {
				stack = append(stack, struct {
					name  string
					depth int
				}{m[1], depth + strings.Count(line, "{")})
				isDecl = true
			}
			if len(stack) > 0 && !isDecl {
				caller := stack[len(stack)-1].name
				for _, m := range reCallSite.FindAllStringSubmatch(line, -1) {
					callee := m[1]
					if callee == caller || methodKeywords[callee] {
						continue
					}
					declFiles, ok := index[callee]
					if !ok {
						continue // not a repo-defined method
					}
					key := relPath + "|" + caller + "|" + callee
					if seen[key] {
						continue
					}
					seen[key] = true
					edges = append(edges, model.CallEdge{
						Caller:     caller,
						CallerFile: relPath,
						Callee:     callee,
						CalleeFile: declFiles[0],
						Line:       lineNo,
					})
				}
			}
			depth += strings.Count(line, "{") - strings.Count(line, "}")
			return true
		})
	}
	return edges
}

func forEachLine(path string, fn func(string) bool) {
	f, err := os.Open(path)
	if err != nil {
		return
	}
	defer f.Close()
	sc := bufio.NewScanner(f)
	sc.Buffer(make([]byte, 1024*1024), 1024*1024)
	for sc.Scan() {
		if !fn(sc.Text()) {
			return
		}
	}
}
