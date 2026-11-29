package recipe

import (
	"fmt"
	"strings"
	"testing"
)

const gridRecipe = `---
name: Pancakes
---

## Ingredients

- 200 g flour

## Grid

- Preheat the pan
- Fry in butter
  - Rest 5 min
    - Whisk until just combined
      - Whisk together
        - 200 g flour
        - 2 tsp baking powder
      - 2 eggs
      - 3 dl milk
`

func TestGridParseAndRoundTrip(t *testing.T) {
	r, err := Parse("p", []byte(gridRecipe))
	if err != nil {
		t.Fatal(err)
	}
	if len(r.Grid) != 2 || r.Grid[1].Text != "Fry in butter" || r.Grid[1].Children[0].Children[0].Children[1].Text != "2 eggs" {
		t.Fatalf("tree: %+v", r.Grid)
	}
	md, _ := r.Markdown()
	r2, err := Parse("p", md)
	if err != nil {
		t.Fatal(err)
	}
	md2, _ := r2.Markdown()
	if string(md) != string(md2) || !strings.Contains(string(md), "## Grid\n\n- Preheat the pan\n- Fry in butter\n  - Rest 5 min\n") {
		t.Errorf("round trip:\n%s", md)
	}
}

func TestGridLayout(t *testing.T) {
	r, _ := Parse("p", []byte(gridRecipe))
	rows, cols := GridLayout(r.Grid)
	if cols != 5 || len(rows) != 5 {
		t.Fatalf("cols=%d rows=%d", cols, len(rows))
	}
	got := ""
	for _, row := range rows {
		for _, c := range row {
			got += fmt.Sprintf("[%s r%d c%d %dx%d]", c.Text, c.Row, c.Col, c.Rowspan, c.Colspan)
		}
		got += "\n"
	}
	want := `[Preheat the pan r0 c0 1x5]
[200 g flour r1 c0 1x1][Whisk together r1 c1 2x1][Whisk until just combined r1 c2 4x1][Rest 5 min r1 c3 4x1][Fry in butter r1 c4 4x1]
[2 tsp baking powder r2 c0 1x1]
[2 eggs r3 c0 1x2]
[3 dl milk r4 c0 1x2]
`
	if got != want {
		t.Errorf("layout:\n%s\nwant:\n%s", got, want)
	}
	if rows[0][0].Ingredient || !rows[1][0].Ingredient || rows[1][1].Ingredient {
		t.Error("ingredient flags wrong")
	}
}

func TestGridInheritedAndDanishHeading(t *testing.T) {
	files := map[string]*Recipe{}
	for name, body := range map[string]string{
		"p.md":    gridRecipe,
		"p.da.md": "---\nname: Pandekager\n---\n",
	} {
		slug, lang := splitFilename(name)
		r, _ := Parse("", []byte(body))
		r.Slug, r.Lang = slug, lang
		files[name] = r
	}
	da := buildEntries(files)[0].Pick("da")
	if len(da.Grid) != 2 {
		t.Error("grid not inherited")
	}
	r, _ := Parse("x", []byte("---\nname: X\n---\n\n## Oversigt\n\n- Bland\n  - mel\n"))
	if len(r.Grid) != 1 || r.HeadingLang != "da" {
		t.Errorf("oversigt: %+v %q", r.Grid, r.HeadingLang)
	}
}
