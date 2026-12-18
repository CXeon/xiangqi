package app

import (
	"bytes"
	"image"
	_ "image/png"
	"testing"

	"github.com/CXeon/xiangqi/assets"
	"github.com/CXeon/xiangqi/core"
)

func TestCoordinateRoundTrip(t *testing.T) {
	for _, flipped := range []bool{false, true} {
		for y := 0; y < core.BoardRows; y++ {
			for x := 0; x < core.BoardCols; x++ {
				want := core.Coord{X: x, Y: y}
				px, py := coordToScreenCenter(want, flipped)
				got, ok := screenToNearestCoord(px, py, flipped)
				if !ok || got != want {
					t.Fatalf("flipped=%v coord=%v -> (%d,%d) -> (%v, %v)", flipped, want, px, py, got, ok)
				}
			}
		}
	}
}

func TestEdgeToleranceAndOutOfBounds(t *testing.T) {
	// 左上角棋子中心为 (32, 80)，点击其外缘偏左位置 (10, 62) 仍应命中 (0, 9)
	got, ok := screenToNearestCoord(10, 62, false)
	if !ok || got != (core.Coord{X: 0, Y: 9}) {
		t.Fatalf("edge click got (%v, %v), want ({0 9}, true)", got, ok)
	}

	// 顶部标题栏区域不应命中棋盘
	if _, ok := screenToNearestCoord(100, headerHeight-1, false); ok {
		t.Fatalf("header click should not hit board")
	}
	// 底部操作栏区域不应命中棋盘
	if _, ok := screenToNearestCoord(100, headerHeight+boardAreaHeight, false); ok {
		t.Fatalf("footer click should not hit board")
	}
}

func TestExtractAlphaMaskRegression(t *testing.T) {
	// 回归测试：确保透明圆角区域 Alpha 为 0，中心棋子区域 Alpha > 0（修复原 bXxx.At Bug）
	pieceAssets := [][]byte{
		assets.BlackJu,
		assets.RedJu,
		assets.RedShuai,
		assets.BlackJiang,
	}
	for i, raw := range pieceAssets {
		img, _, err := image.Decode(bytes.NewReader(raw))
		if err != nil {
			t.Fatalf("asset[%d] decode failed: %v", i, err)
		}
		mask := extractAlphaMask(img)
		s := &spriteAsset{alpha: mask, w: img.Bounds().Dx(), h: img.Bounds().Dy()}
		if s.HitTest(0, 0) {
			t.Errorf("asset[%d]: transparent corner (0,0) should not hit", i)
		}
		if !s.HitTest(s.w/2, s.h/2) {
			t.Errorf("asset[%d]: center (%d,%d) should hit", i, s.w/2, s.h/2)
		}
		if s.HitTest(-1, 0) || s.HitTest(s.w, s.h) {
			t.Errorf("asset[%d]: out-of-bounds should not hit", i)
		}
	}
}

func TestUIButtonContains(t *testing.T) {
	btn := &uiButton{x: 10, y: 20, w: 100, h: 40, enabled: true}
	if !btn.Contains(10, 20) || !btn.Contains(109, 59) {
		t.Errorf("expected points inside button to match")
	}
	if btn.Contains(9, 20) || btn.Contains(110, 20) || btn.Contains(10, 60) {
		t.Errorf("expected points outside button not to match")
	}
	btn.enabled = false
	if btn.Contains(50, 40) {
		t.Errorf("disabled button should not accept hits")
	}
}
