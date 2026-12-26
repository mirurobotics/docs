package importused

import (
	"strings"
	"testing"
)

func TestCheck_NoViolations(t *testing.T) {
	t.Run("name used as self-closing JSX", func(t *testing.T) {
		content := `import Framed from '/snippets/components/framed.jsx';

<Framed />`
		violations := Check("test.mdx", strings.Split(content, "\n"))
		if len(violations) != 0 {
			t.Errorf("expected 0 violations, got %d: %v", len(violations), violations)
		}
	})

	t.Run("name used as open tag", func(t *testing.T) {
		content := `import Framed from '/snippets/components/framed.jsx';

<Framed>some content</Framed>`
		violations := Check("test.mdx", strings.Split(content, "\n"))
		if len(violations) != 0 {
			t.Errorf("expected 0 violations, got %d: %v", len(violations), violations)
		}
	})

	t.Run("name with dollar sign", func(t *testing.T) {
		content := `import $Framed from '/snippets/components/framed.jsx';

<$Framed />`
		violations := Check("test.mdx", strings.Split(content, "\n"))
		if len(violations) != 0 {
			t.Errorf("expected 0 violations, got %d: %v", len(violations), violations)
		}
	})

	t.Run("name with non-ASCII letter", func(t *testing.T) {
		content := `import Café from '/snippets/components/cafe.jsx';

<Café />`
		violations := Check("test.mdx", strings.Split(content, "\n"))
		if len(violations) != 0 {
			t.Errorf("expected 0 violations, got %d: %v", len(violations), violations)
		}
	})

	t.Run("no imports", func(t *testing.T) {
		violations := Check("test.mdx", []string{"# Hello"})
		if len(violations) != 0 {
			t.Errorf("expected 0 violations, got %d", len(violations))
		}
	})
}

func TestCheck_UnusedDefaultImport(t *testing.T) {
	t.Run("name not in body", func(t *testing.T) {
		content := `import Unused from '/snippets/foo.mdx';

Some text without the component.`
		violations := Check("test.mdx", strings.Split(content, "\n"))
		if len(violations) != 1 {
			t.Errorf("expected 1 violation, got %d", len(violations))
		}
	})

	t.Run("name only inside a longer identifier is unused", func(t *testing.T) {
		content := `import Framed from '/snippets/components/framed.jsx';

<FramedImage /> <$Framed />`
		violations := Check("test.mdx", strings.Split(content, "\n"))
		if len(violations) != 1 {
			t.Errorf("expected 1 violation, got %d: %v", len(violations), violations)
		}
	})

	t.Run("name in frontmatter only is unused", func(t *testing.T) {
		content := `---
title: "Framed content"
---
import Framed from '/snippets/components/framed.jsx';

No component used here.`
		violations := Check("test.mdx", strings.Split(content, "\n"))
		if len(violations) != 1 {
			t.Errorf(
				"expected 1 violation (frontmatter excluded), got %d: %v",
				len(violations), violations,
			)
		}
	})
}

func TestCheck_UnusedNamedImport(t *testing.T) {
	content := `import { A, B } from '/snippets/components/field-badges.jsx';

<A />`
	violations := Check("test.mdx", strings.Split(content, "\n"))
	if len(violations) != 1 {
		t.Errorf("expected 1 violation, got %d: %v", len(violations), violations)
	}
	if len(violations) > 0 && violations[0].Line != 1 {
		t.Errorf("expected violation on line 1, got line %d", violations[0].Line)
	}
}
