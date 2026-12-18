package core

import (
	"errors"
	"testing"
)

func TestNewGameInitialLegalMoveCount(t *testing.T) {
	g := NewGame()
	if g.Turn() != Red {
		t.Fatalf("initial turn = %v, want Red", g.Turn())
	}
	if g.Status() != StatusPlaying {
		t.Fatalf("initial status = %v, want StatusPlaying", g.Status())
	}
	// 中国象棋标准开局红方合法着法恒为 44 步
	moves := g.AllLegalMoves()
	if len(moves) != 44 {
		t.Fatalf("initial legal moves = %d, want 44", len(moves))
	}
}

func TestOpeningFlowNotationAndUndo(t *testing.T) {
	g := NewGame()

	// 红方 炮二平五 (h2e2)
	res, err := g.ApplyUCCI("h2e2")
	if err != nil {
		t.Fatalf("ApplyUCCI h2e2 failed: %v", err)
	}
	if res.Record.Notation != "炮二平五" {
		t.Errorf("notation = %q, want 炮二平五", res.Record.Notation)
	}
	if g.Turn() != Black {
		t.Fatalf("turn = %v, want Black", g.Turn())
	}

	// 黑方 象３进５ (c9e7)，为后续中炮打中卒提供炮架
	res, err = g.ApplyUCCI("c9e7")
	if err != nil {
		t.Fatalf("ApplyUCCI c9e7 failed: %v", err)
	}
	if res.Record.Notation != "象３进５" {
		t.Errorf("notation = %q, want 象３进５", res.Record.Notation)
	}

	// 红方 炮五进四吃中卒，隔黑象将军 (e2e6)
	res, err = g.ApplyUCCI("e2e6")
	if err != nil {
		t.Fatalf("ApplyUCCI e2e6 failed: %v", err)
	}
	if res.Record.Notation != "炮五进四" {
		t.Errorf("notation = %q, want 炮五进四", res.Record.Notation)
	}
	if res.Record.Captured != (Piece{Black, Soldier}) {
		t.Errorf("captured = %+v, want Black Soldier", res.Record.Captured)
	}
	if !res.InCheck {
		t.Errorf("expected Black to be in check")
	}

	// 黑方被将军时乱走车应被拒（不能送将）
	if _, err := g.ApplyUCCI("a9a8"); !errors.Is(err, ErrSelfCheck) {
		t.Errorf("ignoring check got %v, want ErrSelfCheck", err)
	}

	// 悔棋恢复吃子、回合与计数
	undone, err := g.Undo()
	if err != nil {
		t.Fatalf("Undo failed: %v", err)
	}
	if undone.Move.UCCI() != "e2e6" {
		t.Errorf("undone move = %s, want e2e6", undone.Move.UCCI())
	}
	if g.Turn() != Red {
		t.Errorf("turn after undo = %v, want Red", g.Turn())
	}
	if g.Board().At(Coord{4, 6}) != (Piece{Black, Soldier}) {
		t.Errorf("captured soldier was not restored")
	}
	if len(g.Snapshot().CapturedByRed) != 0 {
		t.Errorf("capturedByRed should be empty after undo")
	}

	// 连续悔到开局后再次悔棋应报错
	_, _ = g.Undo()
	_, _ = g.Undo()
	if g.FEN() != InitialFEN {
		t.Errorf("FEN after full undo = %q, want %q", g.FEN(), InitialFEN)
	}
	if _, err := g.Undo(); !errors.Is(err, ErrNothingToUndo) {
		t.Errorf("undo empty history got %v, want ErrNothingToUndo", err)
	}
}

func TestCheckmateDetectionAndUndoReopensGame(t *testing.T) {
	// 白脸将双车杀局：黑将 e9(4,9)，红帅 d0(3,0)，红车 a8(0,8) 与 b7(1,7)
	// 红车走 a8->a9 不够（黑将可去 f9）；改为红帅 e0(4,0)，黑将 d9(3,9)，红车 a8(0,8) 与 c7(2,7)
	// 黑将 d9 受红车 c7 控制 c 列？不，经典“白脸将”杀：
	// 黑将 e9(4,9)，红帅 e0(4,0)（中间有红炮 e5(4,5)），红车 d8(3,8) 直接 d8->d9 将死！
	// 检验：红车到 d9 后，黑将 e9 被 d9 红车将军；
	// 黑将无法吃 d9（被红帅 e0 或另一车保护：若再放红车 d7(3,7) 保护 d9），
	// 黑将无法下 e8（e8 仍被红炮？不，更简单：红车 f8(5,8) 封 8 线，红车 a9(0,9) 底线将死！）
	// 具体验证：黑将 e9(4,9)，红车 b8(1,8)，红车 a7(0,7)，红帅 d0(3,0)。
	// 红走 a7->a9（双车错绝杀）：
	// 黑将 e9 被 a9 车将军；e9->d9/f9 仍被 a9 车将；e9->e8 被 b8 车将；无他子可垫可吃 -> 将死！
	g, err := NewGameFromFEN("4k4/1R7/R8/9/9/9/9/9/9/3K5 w - - 0 1")
	if err != nil {
		t.Fatalf("NewGameFromFEN: %v", err)
	}

	res, err := g.ApplyUCCI("a7a9")
	if err != nil {
		t.Fatalf("ApplyUCCI a7a9 failed: %v", err)
	}
	if !res.InCheck {
		t.Errorf("expected InCheck=true")
	}
	if res.Status != StatusRedWin || res.EndReason != EndReasonCheckmate {
		t.Fatalf("got status=%v reason=%v, want RedWin/Checkmate", res.Status, res.EndReason)
	}
	// 终局后禁止继续走子
	if _, err := g.ApplyUCCI("e9e8"); !errors.Is(err, ErrGameOver) {
		t.Errorf("move after checkmate got %v, want ErrGameOver", err)
	}

	// 悔棋应恢复对局进行中状态
	if _, err := g.Undo(); err != nil {
		t.Fatalf("Undo after checkmate failed: %v", err)
	}
	if g.Status() != StatusPlaying || g.EndReason() != EndReasonNone {
		t.Errorf("after undo status=%v reason=%v, want Playing/None", g.Status(), g.EndReason())
	}
}

func TestStalemateDetection(t *testing.T) {
	// 困毙：黑将 d9(3,9) 未被将军，但所有逃路全部被封锁：
	// - 红帅 e0(4,0) 封死 e 列（d9->e9 照面）
	// - 红车 a8(0,8) 封死 8 行（d9->d8 送将）
	// 轮到黑方走子前，红方从 a7->a8 完成封锁，此时黑将不被将军但无任何合法着法 -> 红方困毙胜！
	g, err := NewGameFromFEN("3k5/9/R8/9/9/9/9/9/9/4K4 w - - 0 1")
	if err != nil {
		t.Fatalf("NewGameFromFEN: %v", err)
	}
	res, err := g.ApplyUCCI("a7a8")
	if err != nil {
		t.Fatalf("ApplyUCCI a7a8 failed: %v", err)
	}
	if res.InCheck {
		t.Errorf("stalemate should have InCheck=false")
	}
	if res.Status != StatusRedWin || res.EndReason != EndReasonStalemate {
		t.Fatalf("got status=%v reason=%v, want RedWin/Stalemate", res.Status, res.EndReason)
	}
}

func TestDrawConditions(t *testing.T) {
	t.Run("InsufficientMaterial", func(t *testing.T) {
		// 仅剩将帅与仕象，无法将死，吃掉最后一颗进攻子后立即判和
		g, err := NewGameFromFEN("3ak4/9/4b4/9/9/4p4/4R4/9/9/3K1A3 w - - 0 1")
		if err != nil {
			t.Fatalf("NewGameFromFEN: %v", err)
		}
		// 红车吃黑卒后仍有红车，继续对弈
		if _, err := g.ApplyUCCI("e3e4"); err != nil {
			t.Fatalf("ApplyUCCI e3e4: %v", err)
		}
		if g.Status() != StatusPlaying {
			t.Fatalf("status should still be playing")
		}
		// 纯防守子力局面直接加载判和
		g2, err := NewGameFromFEN("3ak4/9/4b4/9/9/9/9/4B4/9/3K1A3 w - - 0 1")
		if err != nil {
			t.Fatalf("NewGameFromFEN: %v", err)
		}
		if g2.Status() != StatusDraw || g2.EndReason() != EndReasonDrawByInsufficientMaterial {
			t.Errorf("got status=%v reason=%v, want Draw/InsufficientMaterial", g2.Status(), g2.EndReason())
		}
	})

	t.Run("SixtyMoveRule", func(t *testing.T) {
		// halfMoveClock = 119，再走一步无吃子满 120 半步判和
		g, err := NewGameFromFEN("4k4/9/9/9/9/9/9/R8/9/3K5 w - - 119 60")
		if err != nil {
			t.Fatalf("NewGameFromFEN: %v", err)
		}
		res, err := g.ApplyUCCI("a2a3")
		if err != nil {
			t.Fatalf("ApplyUCCI a2a3: %v", err)
		}
		if res.Status != StatusDraw || res.EndReason != EndReasonDrawBySixtyMove {
			t.Errorf("got status=%v reason=%v, want Draw/SixtyMove", res.Status, res.EndReason)
		}
	})
}

func TestResignAndAgreeDraw(t *testing.T) {
	g := NewGame()
	if err := g.Resign(Red); err != nil {
		t.Fatalf("Resign failed: %v", err)
	}
	if g.Status() != StatusBlackWin || g.EndReason() != EndReasonResign {
		t.Errorf("got status=%v reason=%v, want BlackWin/Resign", g.Status(), g.EndReason())
	}
	if err := g.AgreeDraw(); !errors.Is(err, ErrGameOver) {
		t.Errorf("AgreeDraw after game over got %v, want ErrGameOver", err)
	}

	g.Reset()
	if err := g.AgreeDraw(); err != nil {
		t.Fatalf("AgreeDraw failed: %v", err)
	}
	if g.Status() != StatusDraw || g.EndReason() != EndReasonDrawAgreement {
		t.Errorf("got status=%v reason=%v, want Draw/Agreement", g.Status(), g.EndReason())
	}
}

func TestSnapshotIsolation(t *testing.T) {
	g := NewGame()
	snap := g.Snapshot()
	// 篡改快照副本不应影响内核
	snap.Board.Set(Coord{4, 0}, Piece{})
	if g.Board().At(Coord{4, 0}) != (Piece{Red, General}) {
		t.Fatalf("mutating snapshot board affected internal game board")
	}
}

func TestChineseNotationDisambiguation(t *testing.T) {
	// 红方同列双车在 e2(4,2) 和 e6(4,6)（位于 5 路）
	b, _, _, _, err := ParseFEN("3k5/9/9/4R4/9/9/9/4R4/9/4K4 w - - 0 1")
	if err != nil {
		t.Fatalf("ParseFEN: %v", err)
	}
	if got := FormatChineseNotation(&b, Move{From: Coord{4, 6}, To: Coord{5, 6}}); got != "前车平四" {
		t.Errorf("front chariot notation = %q, want 前车平四", got)
	}
	if got := FormatChineseNotation(&b, Move{From: Coord{4, 2}, To: Coord{4, 4}}); got != "后车进二" {
		t.Errorf("back chariot notation = %q, want 后车进二", got)
	}
}
