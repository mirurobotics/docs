package analysis

import "strings"

// ParsedImport holds the parsed representation of one MDX import line.
type ParsedImport struct {
	Line  int            // 1-based line number
	Raw   string         // original line text
	Names []ImportedName // extracted bindings
	Path  string         // import path without quotes or trailing semicolon
}

// ParseImports extracts all successfully parsed imports from a slice of lines.
func ParseImports(lines []string) []ParsedImport {
	var imports []ParsedImport
	for i, line := range lines {
		if !IsImportLine(line) {
			continue
		}
		if imp := ParseSingleImport(i+1, line); imp != nil {
			imports = append(imports, *imp)
		}
	}
	return imports
}

// ParseSingleImport parses one import line. Returns nil if unparseable.
func ParseSingleImport(lineNum int, line string) *ParsedImport {
	if !strings.HasPrefix(line, "import ") {
		return nil
	}
	rest := strings.TrimLeft(strings.TrimPrefix(line, "import "), " \t")
	bindings, ok := parseImportBindings(rest)
	if !ok {
		return nil
	}
	path, ok := ExtractImportPath(bindings.rest)
	if !ok {
		return nil
	}
	return &ParsedImport{Line: lineNum, Raw: line, Names: bindings.names, Path: path}
}

// ImportedName represents a single binding from an import statement.
type ImportedName struct {
	Name    string
	IsNamed bool // true if from { } syntax (named import)
}

type importBindings struct {
	names []ImportedName
	rest  string
}

func parseImportBindings(rest string) (importBindings, bool) {
	if strings.HasPrefix(rest, "{") {
		return parseNamedBindings(rest)
	}
	fromIdx := strings.Index(rest, " from ")
	if fromIdx < 0 {
		return importBindings{}, false
	}
	token := strings.TrimSpace(rest[:fromIdx])
	if token == "" {
		return importBindings{}, false
	}
	names := []ImportedName{{Name: token}}
	return importBindings{names: names, rest: rest[fromIdx:]}, true
}

func parseNamedBindings(rest string) (importBindings, bool) {
	end := strings.Index(rest, "}")
	if end < 0 {
		return importBindings{}, false
	}
	var names []ImportedName
	for _, part := range strings.Split(rest[1:end], ",") {
		if name := strings.TrimSpace(part); name != "" {
			names = append(names, ImportedName{Name: name, IsNamed: true})
		}
	}
	return importBindings{names: names, rest: rest[end+1:]}, true
}

// ExtractImportPath returns the contents of the last quoted string in rest, if any.
func ExtractImportPath(rest string) (string, bool) {
	lastQuote := -1
	var quoteChar byte
	for i := len(rest) - 1; i >= 0; i-- {
		if rest[i] == '\'' || rest[i] == '"' {
			lastQuote = i
			quoteChar = rest[i]
			break
		}
	}
	if lastQuote < 0 {
		return "", false
	}
	for i := lastQuote - 1; i >= 0; i-- {
		if rest[i] == quoteChar {
			return rest[i+1 : lastQuote], true
		}
	}
	return "", false
}

// BodyLines returns non-frontmatter, non-import lines for word-search purposes.
func BodyLines(lines []string) []string {
	fmEnd := FrontmatterEnd(lines)
	var body []string
	for i, line := range lines {
		if fmEnd >= 0 && i <= fmEnd {
			continue
		}
		if IsImportLine(line) {
			continue
		}
		body = append(body, line)
	}
	return body
}

// FrontmatterEnd returns the 0-based index of the closing "---" line, or -1 if none.
func FrontmatterEnd(lines []string) int {
	if len(lines) == 0 || strings.TrimRight(lines[0], " \t") != "---" {
		return -1
	}
	for i := 1; i < len(lines); i++ {
		if strings.TrimRight(lines[i], " \t") == "---" {
			return i
		}
	}
	return -1
}

// IsImportLine returns true if the line starts with "import ".
func IsImportLine(line string) bool { return strings.HasPrefix(line, "import ") }
