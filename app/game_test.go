package app

import (
	"bytes"
	"image"
	_ "image/png"
	"testing"

	"github.com/CXeon/xiangqi/ai"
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
	got, ok := screenToNearestCoord(10, 62, false)
	if !ok || got != (core.Coord{X: 0, Y: 9}) {
		t.Fatalf("edge click got (%v, %v), want ({0 9}, true)", got, ok)
	}

	if _, ok := screenToNearestCoord(100, headerHeight-1, false); ok {
		t.Fatalf("header click should not hit board")
	}
	if _, ok := screenToNearestCoord(100, headerHeight+boardAreaHeight, false); ok {
		t.Fatalf("footer click should not hit board")
	}
}

func TestExtractAlphaMaskRegression(t *testing.T) {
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

func TestPvESideSelectionAndUndoRules(t *testing.T) {
	g := &Game{
		engine:          core.NewGame(),
		mode:            modePvE,
		humanSide:       core.Red,
		difficulty:      ai.LevelEasy,
		setupDifficulty: ai.LevelEasy,
		showSetup:       true,
	}
	g.initButtons()
	defer g.Close()

	// 开局弹窗打开期间，底部全部 4 个功能按钮均应置灰禁用，避免误导点击
	initSnap := g.engine.Snapshot()
	g.syncButtonStates(&initSnap)
	if g.btnUndo.enabled || g.btnFlip.enabled || g.btnResign.enabled || g.btnReset.enabled {
		t.Fatalf("all footer buttons should be disabled while setup modal is open")
	}

	// 选择执红先行：红在下，不翻转，立即轮到玩家
	g.startPvEGame(core.Red)
	if g.flipped || g.humanSide != core.Red || g.showSetup {
		t.Fatalf("unexpected Red PvE state: flipped=%v side=%v showSetup=%v", g.flipped, g.humanSide, g.showSetup)
	}
	if !g.isHumanTurn(g.engine.Turn()) {
		t.Fatalf("expected human turn immediately after picking Red")
	}

	// 取消选中后底部提示应恢复为当前局面信息，而非停留在“已选中”
	g.setNotice("已选中 炮，请选择目标落点", false)
	s := g.engine.Snapshot()
	g.restoreIdleNotice(&s)
	if g.notice == "已选中 炮，请选择目标落点" {
		t.Fatalf("notice should reset after clearing selection")
	}

	// 选中棋子后打开“新局”弹窗再关闭，不应残留“已选中”提示文字
	sel := core.Coord{X: 7, Y: 2}
	g.selected = &sel
	g.setNotice("已选中 炮，请选择目标落点", false)
	g.openSetupModal()
	if g.selected != nil || g.notice == "已选中 炮，请选择目标落点" {
		t.Fatalf("openSetupModal should clear selection and reset stale notice, got selected=%v notice=%q", g.selected, g.notice)
	}
	g.showSetup = false

	// 中途打开新局弹窗改选难度后点“返回对局”，不应修改当前对局难度
	g.openSetupModal()
	g.setupDifficulty = ai.LevelHard
	g.showSetup = false
	if g.difficulty != ai.LevelEasy {
		t.Fatalf("difficulty mutated after closing setup modal: got %v, want Easy", g.difficulty)
	}

	// 玩家走一步 + 电脑走一步，悔棋应连撤两步回到玩家（红方）回合
	if _, err := g.engine.ApplyUCCI("h2e2"); err != nil {
		t.Fatalf("ApplyUCCI h2e2: %v", err)
	}
	if _, err := g.engine.ApplyUCCI("h9g7"); err != nil {
		t.Fatalf("ApplyUCCI h9g7: %v", err)
	}
	g.handleUndo()
	if g.engine.Turn() != core.Red || len(g.engine.History()) != 0 {
		t.Fatalf("after PvE undo: turn=%v history=%d, want Red / 0", g.engine.Turn(), len(g.engine.History()))
	}

	// 选择执黑后行：自动翻转棋盘（黑在下），且在电脑仅走第 1 步时不允许悔棋
	g.startPvEGame(core.Black)
	g.cancelAITurn() // 测试中不等待异步协程，手动模拟电脑开局一步
	if !g.flipped || g.humanSide != core.Black {
		t.Fatalf("expected flipped=true and humanSide=Black")
	}
	if _, err := g.engine.ApplyUCCI("h2e2"); err != nil {
		t.Fatalf("ApplyUCCI h2e2: %v", err)
	}
	snap := g.engine.Snapshot()
	if g.canUndo(&snap) {
		t.Fatalf("Black player should not be able to undo AI's opening move before moving")
	}

	// 玩家黑方走一步后即可悔棋回到黑方回合
	if _, err := g.engine.ApplyUCCI("h9g7"); err != nil {
		t.Fatalf("ApplyUCCI h9g7: %v", err)
	}
	snap = g.engine.Snapshot()
	if !g.canUndo(&snap) {
		t.Fatalf("Black player should be able to undo after making a move")
	}
	g.handleUndo()
	if g.engine.Turn() != core.Black || len(g.engine.History()) != 1 {
		t.Fatalf("after Black undo: turn=%v history=%d, want Black / 1", g.engine.Turn(), len(g.engine.History()))
	}
}
