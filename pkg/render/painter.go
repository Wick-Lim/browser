package render

import (
	"image/color"

	"gioui.org/layout"
	"gioui.org/unit"
	"gioui.org/widget/material"
	"github.com/wick/browser/pkg/dom"
	layoutpkg "github.com/wick/browser/pkg/layout"
)

// Painter handles rendering of layout boxes to screen
type Painter struct {
	theme *material.Theme
}

// NewPainter creates a new painter
func NewPainter() *Painter {
	return &Painter{
		theme: material.NewTheme(),
	}
}

// Paint renders a layout box tree
func (p *Painter) Paint(gtx layout.Context, box *layoutpkg.Box) layout.Dimensions {
	return p.paintBox(gtx, box)
}

// paintBox recursively paints a box and its children
func (p *Painter) paintBox(gtx layout.Context, box *layoutpkg.Box) layout.Dimensions {
	if box == nil || box.Node == nil {
		return layout.Dimensions{}
	}

	// Handle different node types
	switch box.Node.Type {
	case dom.TextNode:
		return p.paintText(gtx, box)
	case dom.ElementNode:
		return p.paintElement(gtx, box)
	case dom.DocumentNode:
		return p.paintChildren(gtx, box)
	default:
		return layout.Dimensions{}
	}
}

// paintText renders text
func (p *Painter) paintText(gtx layout.Context, box *layoutpkg.Box) layout.Dimensions {
	// Create text widget
	fontSize := float64(layoutpkg.DefaultFontSize)
	if box.Node.Parent != nil && box.Node.Parent.Type == dom.ElementNode {
		fontSize = float64(layoutpkg.GetFontSize(box.Node.Parent.Tag))
	}

	label := material.Label(p.theme, unit.Sp(fontSize), box.Node.Text)
	label.Color = color.NRGBA{R: 0, G: 0, B: 0, A: 255} // Black text

	return label.Layout(gtx)
}

// paintElement renders an element and its children
func (p *Painter) paintElement(gtx layout.Context, box *layoutpkg.Box) layout.Dimensions {
	// For block elements, stack children vertically
	return p.paintChildren(gtx, box)
}

// paintChildren paints all children vertically
func (p *Painter) paintChildren(gtx layout.Context, box *layoutpkg.Box) layout.Dimensions {
	return layout.Flex{
		Axis:    layout.Vertical,
		Spacing: layout.SpaceEnd,
	}.Layout(gtx,
		func() []layout.FlexChild {
			children := make([]layout.FlexChild, len(box.Children))
			for i, child := range box.Children {
				child := child // capture for closure
				children[i] = layout.Rigid(func(gtx layout.Context) layout.Dimensions {
					return p.paintBox(gtx, child)
				})
			}
			return children
		}()...,
	)
}

// Helper function to export GetFontSize from layout package
func GetFontSize(tag string) float32 {
	switch tag {
	case "h1":
		return layoutpkg.HeadingH1Size
	case "h2":
		return layoutpkg.HeadingH2Size
	case "h3":
		return layoutpkg.HeadingH3Size
	default:
		return layoutpkg.DefaultFontSize
	}
}
