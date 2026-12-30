package render

type preview struct {
	width, visible, top, cursor int
	dividerGap                  int
	title, subtitle             string
	header, rows                []string
	headerGap                   bool
}

// Height for a full roster, headings and the divider with both gaps.
func previewHeight(mode string) int {
	switch mode {
	case "1on1":
		return 8
	case "2on2":
		return 10
	default:
		return 14
	}
}

func (v List) preview(l Layout) preview {
	d := preview{
		width:      l.Width - 2,
		visible:    l.PlayerRows(),
		dividerGap: l.dividerGap,
		top:        v.Roster.Top, cursor: v.Roster.Cursor,
	}
	d.headerGap = d.visible > len(v.Roster.Players)

	if v.Tab == Demos {
		d.demoDetails(v.Games[v.Cursor], v.Roster)
	} else {
		d.serverDetails(*v.SelectedServer, v.Roster.Players)
	}
	return d
}

func (d preview) divider() string {
	return border.edge(
		d.width+6, "├", "─", "┤", muted.Render(d.title),
		muted.Render(d.subtitle),
	)
}

func (d preview) draw(lines []string, indent string) {
	blank := indent + d.line("", false)
	if d.dividerGap > 0 {
		lines[0], lines[2] = blank, blank
	}
	lines[d.dividerGap] = indent + d.divider()

	body := lines[1+2*d.dividerGap:]
	for i, line := range d.header {
		body[i] = indent + d.line(line, false)
	}

	for i := range body[len(d.header):] {
		row := d.top + i
		line := blank
		if row < len(d.rows) {
			line = indent + d.line(d.rows[row], row == d.cursor)
		}
		body[len(d.header)+i] = line
	}
}

func (d preview) line(text string, selected bool) string {
	field := fit(text, d.width)
	if selected {
		return framed(highlight.Render("> " + field))
	}
	return framed("  " + field)
}
