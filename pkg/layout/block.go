package layout

import (
	"github.com/wick/browser/pkg/dom"
	"golang.org/x/image/font"
	"golang.org/x/image/font/basicfont"
)

const (
	DefaultFontSize  = 16.0
	HeadingH1Size    = 32.0
	HeadingH2Size    = 24.0
	HeadingH3Size    = 18.0
	DefaultLineHeight = 1.5
	DefaultMargin    = 8.0
)

// LayoutBlock performs block layout on a DOM tree
func LayoutBlock(node *dom.Node, containerWidth float32) *Box {
	box := NewBox(node)
	box.Width = containerWidth
	box.X = 0
	box.Y = 0

	// Calculate layout based on node type
	if node.Type == dom.TextNode {
		// Text node - measure text dimensions
		textWidth, textHeight := measureText(node.Text, DefaultFontSize)
		box.Width = textWidth
		box.Height = textHeight
		return box
	}

	if node.Type == dom.ElementNode {
		// Layout children vertically (block layout)
		var currentY float32 = DefaultMargin
		for _, child := range node.Children {
			childBox := LayoutBlock(child, containerWidth-DefaultMargin*2)
			childBox.X = DefaultMargin
			childBox.Y = currentY
			box.AppendChild(childBox)
			currentY += childBox.Height + DefaultMargin
		}

		box.Height = currentY
		return box
	}

	// Document or unknown type - just layout children
	var currentY float32 = 0
	for _, child := range node.Children {
		childBox := LayoutBlock(child, containerWidth)
		childBox.X = 0
		childBox.Y = currentY
		box.AppendChild(childBox)
		currentY += childBox.Height
	}

	box.Height = currentY
	return box
}

// measureText estimates text dimensions
func measureText(text string, fontSize float32) (width float32, height float32) {
	// Use basicfont for simple measurement
	face := basicfont.Face7x13

	// Measure width
	d := &font.Drawer{
		Face: face,
	}

	advance := d.MeasureString(text)
	widthPixels := float32(advance >> 6) // Convert from fixed.Int26_6 to pixels

	// Estimate height based on font size
	heightPixels := fontSize * DefaultLineHeight

	return widthPixels, heightPixels
}

// GetFontSize returns the font size for an HTML tag (exported)
func GetFontSize(tag string) float32 {
	switch tag {
	case "h1":
		return HeadingH1Size
	case "h2":
		return HeadingH2Size
	case "h3":
		return HeadingH3Size
	case "p", "div", "span", "body":
		return DefaultFontSize
	default:
		return DefaultFontSize
	}
}
