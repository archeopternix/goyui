package yui

import (
	"fmt"
	"strings"
	"sync"
	"unicode"

	"github.com/gogpu/ui/core/scrollview"
	"github.com/gogpu/ui/geometry"
	"github.com/gogpu/ui/plugin"
	"github.com/gogpu/ui/primitives"
	"github.com/gogpu/ui/widget"
	"golang.org/x/image/font/gofont/gomono"
)

const markdownListGutter = 20

// MarkdownViewer displays basic Markdown as native widgets, including headings,
// paragraphs, nested bullet lists and fenced code. Links are displayed as text.
func MarkdownViewer(markdown string) Component {
	var rows []Component
	var paragraph, code []string
	var list []int
	var offset, fenceIndent int
	var bullet bool
	var fence string
	appendBlock := func(body Component) {
		if bullet {
			body = Row().Children(Box(BoxStyle{Width: markdownListGutter}, Text("•").Size(13)), body)
			bullet = false
		}
		rows = append(rows, markdownIndent(body, offset))
	}
	flushParagraph := func() {
		if len(paragraph) == 0 {
			return
		}
		appendBlock(markdownText(strings.Join(paragraph, " "), 13, false))
		paragraph = nil
	}
	flushCode := func() {
		appendBlock(CodeBlock(strings.Join(code, "\n") + "\n"))
		code = nil
		fence = ""
	}
	for line := range strings.SplitSeq(strings.TrimSuffix(markdown, "\n"), "\n") {
		line = strings.TrimSuffix(line, "\r")
		indent, text := markdownLeadingSpace(line, 0)
		marker, info := markdownFence(text)
		if fence != "" {
			switch {
			case len(list) > 0 && text != "" && indent < list[len(list)-1]:
				flushCode()
			case strings.HasPrefix(marker, fence) && strings.TrimSpace(info) == "" && indent <= fenceIndent+3:
				flushCode()
				continue
			default:
				code = append(code, strings.Repeat(" ", max(0, indent-fenceIndent))+text)
				continue
			}
		}

		if text == "" {
			flushParagraph()
			continue
		}
		if len(text) > 1 && strings.ContainsRune("-+*", rune(text[0])) && (text[1] == ' ' || text[1] == '\t') {
			flushParagraph()
			for len(list) > 0 && indent < list[len(list)-1] {
				list = list[:len(list)-1]
			}
			contentIndent, body := markdownLeadingSpace(text[1:], indent+1)
			list = append(list, contentIndent)
			offset = 12 + (len(list)-1)*markdownListGutter
			bullet = true
			if marker, _ := markdownFence(body); marker != "" {
				fence, fenceIndent = marker, contentIndent
			} else {
				paragraph = append(paragraph, strings.TrimSpace(body))
			}
			continue
		}

		heading := strings.TrimLeft(text, "#")
		headingLevel := len(text) - len(heading)
		isHeading := headingLevel >= 1 && headingLevel <= 6 && strings.HasPrefix(heading, " ")
		if marker != "" || isHeading || len(paragraph) == 0 {
			flushParagraph()
			for len(list) > 0 && indent < list[len(list)-1] {
				list = list[:len(list)-1]
			}
			offset = 0
			if len(list) > 0 {
				offset = 12 + len(list)*markdownListGutter
			}
		}
		if marker != "" {
			fence, fenceIndent = marker, indent
			continue
		}
		if isHeading {
			size := 16
			if headingLevel == 1 {
				size = 21
			}
			body := markdownText(strings.TrimSpace(heading), size, true)
			rows = append(rows, markdownIndent(Box(BoxStyle{PaddingY: 3}, body), offset))
			continue
		}
		paragraph = append(paragraph, strings.TrimSpace(text))
	}
	flushParagraph()
	if fence != "" {
		flushCode()
	}
	return Column().Gap(7).Children(rows...)
}

func markdownLeadingSpace(line string, width int) (int, string) {
	for i, r := range line {
		switch r {
		case ' ':
			width++
		case '\t':
			width += 4 - width%4
		default:
			return width, line[i:]
		}
	}
	return width, ""
}

func markdownFence(line string) (marker, info string) {
	if line == "" || (line[0] != '`' && line[0] != '~') {
		return "", ""
	}
	info = strings.TrimLeft(line, line[:1])
	marker = line[:len(line)-len(info)]
	if len(marker) < 3 || (marker[0] == '`' && strings.ContainsRune(info, '`')) {
		return "", ""
	}
	return marker, info
}

func markdownIndent(content Component, width int) Component {
	if width == 0 {
		return content
	}
	return Row().Children(Box(BoxStyle{Width: width}), content)
}

func markdownText(text string, size int, bold bool) Component {
	return nativeFactory(func(p painters) widget.Widget {
		return &markdownParagraph{TextWidget: primitives.Text(text), size: float32(size), bold: bold, appearance: AppearanceContext{p}}
	})
}

type markdownParagraph struct {
	*primitives.TextWidget
	size       float32
	bold       bool
	appearance AppearanceContext
	lines      []string
}

func (p *markdownParagraph) Layout(_ widget.Context, limits geometry.Constraints) geometry.Size {
	// The native canvas draws one line at a time. Leave room for wide glyphs
	// when estimating the line breaks before the canvas is available.
	p.lines = p.lines[:0]
	var line strings.Builder
	var width, widest float32
	space := p.size * .29
	glyphWidth := func(r rune) float32 {
		switch {
		case unicode.IsMark(r):
			return 0
		case r > 0x2e80 || strings.ContainsRune("MW@%", r):
			return p.size
		case strings.ContainsRune("Iijl.,:;!|'`", r):
			return p.size * .32
		case unicode.IsUpper(r) || unicode.IsDigit(r):
			return p.size * .72
		default:
			return p.size * .60
		}
	}
	flush := func() {
		p.lines = append(p.lines, line.String())
		widest = max(widest, width)
		line.Reset()
		width = 0
	}
	for _, word := range strings.Fields(p.Content()) {
		var wordWidth float32
		for _, r := range word {
			wordWidth += glyphWidth(r)
		}
		if width > 0 && width+space+wordWidth > limits.MaxWidth {
			flush()
		}
		if width > 0 {
			line.WriteByte(' ')
			width += space
		}
		for _, r := range word {
			next := glyphWidth(r)
			if width > 0 && width+next > limits.MaxWidth {
				flush()
			}
			line.WriteRune(r)
			width += next
		}
	}
	if line.Len() > 0 {
		flush()
	}
	if limits.HasBoundedWidth() {
		widest = limits.MaxWidth
	}
	size := limits.Constrain(geometry.Sz(widest, float32(len(p.lines))*p.size*1.4))
	p.SetBounds(geometry.FromPointSize(p.Position(), size))
	return size
}

func (p *markdownParagraph) Draw(_ widget.Context, canvas widget.Canvas) {
	bounds := p.Bounds()
	if !p.IsVisible() || bounds.IsEmpty() {
		return
	}
	lineHeight := p.size * 1.4
	color := p.appearance.Snapshot().Text
	canvas.PushClip(bounds)
	defer canvas.PopClip()
	for i, line := range p.lines {
		y := bounds.Min.Y + float32(i)*lineHeight
		canvas.DrawText(line, geometry.NewRect(bounds.Min.X, y, bounds.Width(), lineHeight), p.size, color, p.bold, widget.TextAlignLeft)
	}
}

// CodeBlock displays preformatted source in a themed, horizontally scrollable block.
func CodeBlock(source string) Component { return codeBlock(source) }

type codeBlock string

const codeFont = "GoYUI Go Mono"

var registerCodeFont = sync.OnceValue(func() error {
	return plugin.NewDefaultPluginContext().Assets.LoadFont(codeFont, gomono.TTF)
})

func (c codeBlock) Build() (Node, error) {
	if err := registerCodeFont(); err != nil {
		return Node{}, fmt.Errorf("load code block font: %w", err)
	}
	var rows []Component
	for line := range strings.SplitSeq(strings.TrimSuffix(string(c), "\n"), "\n") {
		line = strings.ReplaceAll(strings.TrimSuffix(line, "\r"), "\t", "    ")
		if line == "" {
			line = " "
		}
		rows = append(rows, Native(func() widget.Widget { return primitives.Text(line).FontSize(13).FontFamily(codeFont) }))
	}
	lines := Column().Gap(2).Align(Start).Children(rows...)
	viewport := composition{[]Component{lines}, func(p painters, children []widget.Widget) widget.Widget {
		content := children[0]
		return &markdownCodeScroll{Widget: scrollview.New(content, scrollview.DirectionOpt(scrollview.Horizontal),
			scrollview.PainterOpt(controlPainter{p})), content: content}
	}}
	return Box(BoxStyle{PaddingX: 10, PaddingY: 8, Radius: 5, Align: Start, Surface: AccentTint, Border: true}, viewport).Build()
}

type markdownCodeScroll struct {
	*scrollview.Widget
	content widget.Widget
}

func (s *markdownCodeScroll) Layout(ctx widget.Context, limits geometry.Constraints) geometry.Size {
	natural := widget.LayoutChild(s.content, ctx, geometry.Loose(geometry.Sz(geometry.Infinity, geometry.Infinity)))
	if natural.Width > limits.MaxWidth {
		natural.Height += 12 // Keep the horizontal scrollbar below the last line.
	}
	size := s.Widget.Layout(ctx, geometry.Tight(limits.Constrain(natural)))
	s.SetBounds(geometry.FromPointSize(s.Position(), size))
	return size
}
