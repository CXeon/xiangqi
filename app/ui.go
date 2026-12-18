package app

import (
	"image/color"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/text/v2"
	"github.com/hajimehoshi/ebiten/v2/vector"
)

var (
	colorHeaderBg    = color.RGBA{R: 62, G: 39, B: 35, A: 255}
	colorBoardBg     = color.RGBA{R: 243, G: 225, B: 190, A: 255}
	colorFooterBg    = color.RGBA{R: 237, G: 224, B: 200, A: 255}
	colorDivider     = color.RGBA{R: 194, G: 168, B: 132, A: 255}
	colorTextDark    = color.RGBA{R: 51, G: 33, B: 24, A: 255}
	colorTextMuted   = color.RGBA{R: 120, G: 96, B: 78, A: 255}
	colorTextLight   = color.RGBA{R: 255, G: 248, B: 236, A: 255}
	colorRedAccent   = color.RGBA{R: 185, G: 28, B: 28, A: 255}
	colorRedHover    = color.RGBA{R: 208, G: 44, B: 44, A: 255}
	colorBlackAccent = color.RGBA{R: 38, G: 38, B: 38, A: 255}
	colorBlackHover  = color.RGBA{R: 64, G: 64, B: 64, A: 255}
	colorCheckBadge  = color.RGBA{R: 211, G: 47, B: 47, A: 255}

	colorSelected     = color.RGBA{R: 25, G: 118, B: 210, A: 235}
	colorLastMove     = color.RGBA{R: 217, G: 119, B: 6, A: 220}
	colorLegalDot     = color.RGBA{R: 46, G: 125, B: 50, A: 185}
	colorCaptureRing  = color.RGBA{R: 211, G: 47, B: 47, A: 225}
	colorCheckWarning = color.RGBA{R: 220, G: 38, B: 38, A: 235}

	colorBtnBg         = color.RGBA{R: 121, G: 85, B: 72, A: 255}
	colorBtnHover      = color.RGBA{R: 141, G: 100, B: 85, A: 255}
	colorBtnSecondary  = color.RGBA{R: 224, G: 208, B: 182, A: 255}
	colorBtnSecHover   = color.RGBA{R: 210, G: 190, B: 160, A: 255}
	colorBtnActive     = color.RGBA{R: 158, G: 96, B: 50, A: 255}
	colorBtnDisabled   = color.RGBA{R: 196, G: 184, B: 168, A: 255}
	colorBtnBorder     = color.RGBA{R: 78, G: 52, B: 46, A: 255}
	colorBtnTextDis    = color.RGBA{R: 138, G: 124, B: 112, A: 255}
	colorOverlayMask   = color.RGBA{R: 20, G: 14, B: 10, A: 150}
	colorOverlayCardBg = color.RGBA{R: 250, G: 242, B: 226, A: 250}
	colorOverlayBorder = color.RGBA{R: 121, G: 85, B: 72, A: 255}
)

type buttonStyle uint8

const (
	btnStyleDefault buttonStyle = iota
	btnStyleRed
	btnStyleBlack
	btnStyleSecondary
	btnStyleActive
)

type uiButton struct {
	x       int
	y       int
	w       int
	h       int
	label   string
	enabled bool
	style   buttonStyle
}

func (b *uiButton) Contains(mx, my int) bool {
	if !b.enabled {
		return false
	}
	return mx >= b.x && mx < b.x+b.w && my >= b.y && my < b.y+b.h
}

func (b *uiButton) Draw(screen *ebiten.Image, face *text.GoTextFace, hovered bool) {
	bg := colorBtnBg
	txtClr := colorTextLight
	border := colorBtnBorder

	if !b.enabled {
		bg = colorBtnDisabled
		txtClr = colorBtnTextDis
	} else {
		switch b.style {
		case btnStyleRed:
			bg = colorRedAccent
			if hovered {
				bg = colorRedHover
			}
		case btnStyleBlack:
			bg = colorBlackAccent
			if hovered {
				bg = colorBlackHover
			}
		case btnStyleSecondary:
			bg = colorBtnSecondary
			txtClr = colorTextDark
			if hovered {
				bg = colorBtnSecHover
			}
		case btnStyleActive:
			bg = colorBtnActive
			txtClr = colorTextLight
		default:
			if hovered {
				bg = colorBtnHover
			}
		}
	}

	vector.DrawFilledRect(screen, float32(b.x), float32(b.y), float32(b.w), float32(b.h), bg, false)
	vector.StrokeRect(screen, float32(b.x), float32(b.y), float32(b.w), float32(b.h), 1.5, border, false)
	drawTextAligned(
		screen,
		b.label,
		face,
		float64(b.x)+float64(b.w)/2,
		float64(b.y)+float64(b.h)/2,
		txtClr,
		text.AlignCenter,
		text.AlignCenter,
	)
}

func drawTextAligned(
	screen *ebiten.Image,
	str string,
	face *text.GoTextFace,
	x, y float64,
	clr color.Color,
	primary, secondary text.Align,
) {
	if face == nil || len(str) == 0 {
		return
	}
	op := &text.DrawOptions{}
	op.PrimaryAlign = primary
	op.SecondaryAlign = secondary
	op.GeoM.Translate(x, y)
	op.ColorScale.ScaleWithColor(clr)
	text.Draw(screen, str, face, op)
}

// drawCornerBrackets 在棋盘交叉点四周绘制传统象棋风格的四角框（用于选中态与上一步落点标记）。
func drawCornerBrackets(screen *ebiten.Image, cx, cy int, half, arm, stroke float32, clr color.Color) {
	left := float32(cx) - half
	right := float32(cx) + half
	top := float32(cy) - half
	bottom := float32(cy) + half

	// 左上
	vector.StrokeLine(screen, left, top, left+arm, top, stroke, clr, true)
	vector.StrokeLine(screen, left, top, left, top+arm, stroke, clr, true)
	// 右上
	vector.StrokeLine(screen, right, top, right-arm, top, stroke, clr, true)
	vector.StrokeLine(screen, right, top, right, top+arm, stroke, clr, true)
	// 左下
	vector.StrokeLine(screen, left, bottom, left+arm, bottom, stroke, clr, true)
	vector.StrokeLine(screen, left, bottom, left, bottom-arm, stroke, clr, true)
	// 右下
	vector.StrokeLine(screen, right, bottom, right-arm, bottom, stroke, clr, true)
	vector.StrokeLine(screen, right, bottom, right, bottom-arm, stroke, clr, true)
}
