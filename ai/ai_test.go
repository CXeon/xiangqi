package ai

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/CXeon/xiangqi/core"
)

func TestEvaluateInitialSymmetry(t *testing.T) {
	b := core.NewInitialBoard()
	if score := Evaluate(&b, core.Red); score != 0 {
		t.Errorf("initial Red eval = %d, want 0", score)
	}
	if score := Evaluate(&b, core.Black); score != 0 {
		t.Errorf("initial Black eval = %d, want 0", score)
	}
}

func TestChooseMoveFindsMateInOne(t *testing.T) {
	// 红方双车绝杀：唯一一步杀棋为 a7a9
	g, err := core.NewGameFromFEN("4k4/1R7/R8/9/9/9/9/9/9/3K5 w - - 0 1")
	if err != nil {
		t.Fatalf("NewGameFromFEN: %v", err)
	}

	for _, level := range []Difficulty{LevelEasy, LevelNormal, LevelHard} {
		t.Run(level.String(), func(t *testing.T) {
			engine := NewEngine(level)
			move, err := engine.ChooseMove(context.Background(), g.Board(), g.Turn(), g.History())
			if err != nil {
				t.Fatalf("ChooseMove failed: %v", err)
			}
			clone, _ := core.NewGameFromFEN(g.FEN())
			res, err := clone.ApplyMove(move)
			if err != nil {
				t.Fatalf("AI returned illegal move %s: %v", move, err)
			}
			if res.Status != core.StatusRedWin || (res.EndReason != core.EndReasonCheckmate && res.EndReason != core.EndReasonStalemate) {
				t.Errorf("level %s chose %s (status=%v reason=%v), want immediate win (checkmate or stalemate)", level, move, res.Status, res.EndReason)
			}
		})
	}
}

func TestChooseMoveCapturesFreeChariot(t *testing.T) {
	// 黑车放在 e5(4,5) 毫无保护，红车在 e2(4,2) 可白吃
	g, err := core.NewGameFromFEN("3ak4/9/9/9/4r4/9/9/4R4/9/3K1A3 w - - 0 1")
	if err != nil {
		t.Fatalf("NewGameFromFEN: %v", err)
	}

	engine := NewEngine(LevelNormal)
	move, err := engine.ChooseMove(context.Background(), g.Board(), g.Turn(), g.History())
	if err != nil {
		t.Fatalf("ChooseMove failed: %v", err)
	}
	if move.UCCI() != "e2e5" {
		t.Errorf("expected AI to capture free chariot e2e5, got %s", move.UCCI())
	}
}

func TestChooseMoveBlocksMateThreat(t *testing.T) {
	// 轮到黑方走：红方双车在 a7/b8 威胁下一步 a7a9 绝杀（红帅在 e0、红仕在 e1 挡住中路）；
	// 黑车在 a3(0,3) 必须吃掉 a7(0,7) 红车解杀并赢子！
	g, err := core.NewGameFromFEN("4k4/1R7/R8/9/9/9/r8/9/4A4/4K4 b - - 0 1")
	if err != nil {
		t.Fatalf("NewGameFromFEN: %v", err)
	}

	engine := NewEngine(LevelNormal)
	move, err := engine.ChooseMove(context.Background(), g.Board(), g.Turn(), g.History())
	if err != nil {
		t.Fatalf("ChooseMove failed: %v", err)
	}
	if move.UCCI() != "a3a7" {
		t.Errorf("expected Black to capture threatening chariot a3a7, got %s", move.UCCI())
	}
}

func TestChooseMovePrefersMateOverCapture(t *testing.T) {
	// 黑车在 a3 既可吃 a7 红车，又可直接 a3d3 借助黑将 e9 形成白脸将绝杀，AI 应直接杀棋
	g, err := core.NewGameFromFEN("4k4/1R7/R8/9/9/9/r8/9/9/3K5 b - - 0 1")
	if err != nil {
		t.Fatalf("NewGameFromFEN: %v", err)
	}

	engine := NewEngine(LevelNormal)
	move, err := engine.ChooseMove(context.Background(), g.Board(), g.Turn(), g.History())
	if err != nil {
		t.Fatalf("ChooseMove failed: %v", err)
	}
	res, err := g.ApplyMove(move)
	if err != nil {
		t.Fatalf("ApplyMove(%s): %v", move, err)
	}
	if res.Status != core.StatusBlackWin || res.EndReason != core.EndReasonCheckmate {
		t.Errorf("expected Black mate-in-1 (a3d3), got %s (status=%v reason=%v)", move, res.Status, res.EndReason)
	}
}

func TestChooseMoveAllDifficultiesOpeningLatency(t *testing.T) {
	g := core.NewGame()
	for _, level := range []Difficulty{LevelEasy, LevelNormal, LevelHard} {
		t.Run(level.String(), func(t *testing.T) {
			start := time.Now()
			engine := NewEngine(level)
			move, err := engine.ChooseMove(context.Background(), g.Board(), g.Turn(), g.History())
			elapsed := time.Since(start)
			if err != nil {
				t.Fatalf("ChooseMove(%s) failed: %v", level, err)
			}
			b := g.Board()
			if err := core.ValidateMove(&b, g.Turn(), move); err != nil {
				t.Fatalf("ChooseMove(%s) returned illegal move %s: %v", level, move, err)
			}
			t.Logf("level=%s move=%s elapsed=%v", level, move, elapsed)
			if elapsed > 2500*time.Millisecond {
				t.Errorf("level %s took too long: %v", level, elapsed)
			}
		})
	}
}

func TestChooseMoveContextCancel(t *testing.T) {
	g := core.NewGame()
	ctx, cancel := context.WithCancel(context.Background())
	cancel()

	engine := NewEngine(LevelHard)
	if _, err := engine.ChooseMove(ctx, g.Board(), g.Turn(), g.History()); !errors.Is(err, context.Canceled) {
		t.Errorf("expected context.Canceled on initial board, got %v", err)
	}

	// 即便当前仅剩 1 步唯一合法着法，已取消的 ctx 也应优先返回 context.Canceled
	forced, err := core.NewGameFromFEN("3k5/9/9/9/9/9/9/9/1r7/3K5 w - - 0 1")
	if err != nil {
		t.Fatalf("NewGameFromFEN: %v", err)
	}
	if _, err := engine.ChooseMove(ctx, forced.Board(), forced.Turn(), forced.History()); !errors.Is(err, context.Canceled) {
		t.Errorf("expected context.Canceled on single-move board, got %v", err)
	}
}

func TestChooseMoveDoesNotBlunderIntoMateViaRepetition(t *testing.T) {
	// 回归测试：黑方子力落后（红方多一炮），若历史中已出现过“黑车在 a2、红方走棋可一步 a7a9 绝杀”的局面，
	// 再次轮到黑方时，绝不能因为重复局面截断产生虚假 +20 而走回 a3a2 送死，必须走 a3a7 吃车解杀。
	g, err := core.NewGameFromFEN("4k4/1R7/R8/9/9/9/r8/9/4A4/4K2C1 b - - 0 1")
	if err != nil {
		t.Fatalf("NewGameFromFEN: %v", err)
	}
	for _, ucci := range []string{"a3a2", "b8c8", "a2a3", "c8b8"} {
		if _, err := g.ApplyUCCI(ucci); err != nil {
			t.Fatalf("ApplyUCCI(%s): %v", ucci, err)
		}
	}

	engine := NewEngine(LevelNormal)
	move, err := engine.ChooseMove(context.Background(), g.Board(), g.Turn(), g.History())
	if err != nil {
		t.Fatalf("ChooseMove: %v", err)
	}
	if move.UCCI() != "a3a7" {
		t.Errorf("expected Black to capture a3a7 instead of repeating a3a2 into mate, got %s", move.UCCI())
	}
}
