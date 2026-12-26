package importused

import (
	"fmt"
	"regexp"
	"slices"
	"strings"

	"github.com/mirurobotics/docs/tools/lint/linter/analysis"
)

// Check verifies that every imported name is used in the document body.
func Check(file string, lines []string) []analysis.Violation {
	imports := analysis.ParseImports(lines)
	if len(imports) == 0 {
		return nil
	}
	body := strings.Join(analysis.BodyLines(lines), "\n")
	identifiers := identifierRe().FindAllString(body, -1)
	var violations []analysis.Violation
	for _, imp := range imports {
		violations = append(violations, checkUsed(file, imp, identifiers)...)
	}
	return violations
}

func identifierRe() *regexp.Regexp {
	return regexp.MustCompile(`[\p{L}\p{M}\p{N}\p{Pc}$]+`)
}

func checkUsed(
	file string,
	imp analysis.ParsedImport,
	identifiers []string,
) []analysis.Violation {
	var violations []analysis.Violation
	for _, binding := range imp.Names {
		if slices.Contains(identifiers, binding.Name) {
			continue
		}
		msg := fmt.Sprintf("import-used: %q is imported but never used", binding.Name)
		violations = append(violations, analysis.Violation{
			File: file, Line: imp.Line, Col: 1, Message: msg,
		})
	}
	return violations
}
