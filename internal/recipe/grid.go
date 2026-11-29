package recipe

import (
	"sort"
	"strings"
)

// GridNode is a step combining its children, or an ingredient if it has none.
type GridNode struct {
	Text     string
	Children []*GridNode
}

func parseGrid(lines []string) []*GridNode {
	type frame struct {
		indent int
		node   *GridNode
	}
	var roots []*GridNode
	var stack []frame
	var last *GridNode
	for _, line := range lines {
		t := strings.TrimSpace(line)
		if t == "" {
			continue
		}
		if !bulletRe.MatchString(t) {
			if last != nil {
				last.Text += " " + t
			}
			continue
		}
		indent := len(strings.ReplaceAll(line, "\t", "    ")) - len(strings.TrimLeft(strings.ReplaceAll(line, "\t", "    "), " "))
		n := &GridNode{Text: bulletRe.ReplaceAllString(t, "")}
		for len(stack) > 0 && stack[len(stack)-1].indent >= indent {
			stack = stack[:len(stack)-1]
		}
		if len(stack) == 0 {
			roots = append(roots, n)
		} else {
			p := stack[len(stack)-1].node
			p.Children = append(p.Children, n)
		}
		stack = append(stack, frame{indent, n})
		last = n
	}
	return roots
}

func writeGrid(b *strings.Builder, nodes []*GridNode, depth int) {
	for _, n := range nodes {
		b.WriteString(strings.Repeat("  ", depth) + "- " + n.Text + "\n")
		writeGrid(b, n.Children, depth+1)
	}
}

// GridCell is one table cell. Ingredients sit in column 0 and stretch right
// to the step that uses them; a step spans the rows of all its ingredients.
type GridCell struct {
	Text             string
	Ingredient       bool
	Row, Col         int
	Rowspan, Colspan int
}

func GridLayout(roots []*GridNode) (rows [][]GridCell, cols int) {
	var colOf func(*GridNode) int
	colOf = func(n *GridNode) int {
		c := 0
		for _, ch := range n.Children {
			c = max(c, colOf(ch)+1)
		}
		return c
	}
	for _, r := range roots {
		cols = max(cols, colOf(r)+1)
	}
	var cells []GridCell
	row := 0
	var place func(n *GridNode, parentCol int, root bool) int
	place = func(n *GridNode, parentCol int, root bool) int {
		start, col := row, colOf(n)
		if len(n.Children) == 0 {
			row++
		}
		for _, ch := range n.Children {
			place(ch, col, false)
		}
		cells = append(cells, GridCell{
			Text: n.Text, Ingredient: len(n.Children) == 0 && !root,
			Row: start, Col: col, Rowspan: row - start, Colspan: parentCol - col,
		})
		return start
	}
	for _, r := range roots {
		place(r, cols, true)
	}
	rows = make([][]GridCell, row)
	for _, c := range cells {
		rows[c.Row] = append(rows[c.Row], c)
	}
	for _, r := range rows {
		sort.Slice(r, func(i, j int) bool { return r[i].Col < r[j].Col })
	}
	return rows, cols
}
