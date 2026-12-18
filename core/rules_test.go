package core

import (
	"errors"
	"testing"
)

func TestPieceMoveRules(t *testing.T) {
	// 构造干净盘面，默认放好不照面的红帅(3,0)与黑将(5,9)
	newTestBoard := func() Board {
		var b Board
		b.Set(Coord{3, 0}, Piece{Red, General})
		b.Set(Coord{5, 9}, Piece{Black, General})
		return b
	}

	t.Run("General_NoDiagonalNoJumpNoLeavePalace", func(t *testing.T) {
		b := newTestBoard()
		b.Set(Coord{3, 0}, Piece{})
		b.Set(Coord{4, 1}, Piece{Red, General})

		cases := []struct {
			name    string
			to      Coord
			wantErr error
		}{
			{"上移一格", Coord{4, 2}, nil},
			{"下移一格", Coord{4, 0}, nil},
			{"左移一格", Coord{3, 1}, nil},
			{"右移一格导致照面", Coord{5, 1}, ErrSelfCheck},
			{"斜走一格应拒绝(原Bug回归)", Coord{3, 2}, ErrIllegalMove},
			{"斜走一格右下应拒绝", Coord{5, 0}, ErrIllegalMove},
			{"日字跳走应拒绝(原Bug回归)", Coord{3, 0}, ErrIllegalMove},
			{"两格直走应拒绝", Coord{4, 3}, ErrIllegalMove},
		}
		for _, tc := range cases {
			t.Run(tc.name, func(t *testing.T) {
				err := ValidateMove(&b, Red, Move{From: Coord{4, 1}, To: tc.to})
				if !errors.Is(err, tc.wantErr) {
					t.Errorf("got err %v, want %v", err, tc.wantErr)
				}
			})
		}

		// 移出九宫格
		b2 := newTestBoard()
		if err := ValidateMove(&b2, Red, Move{From: Coord{3, 0}, To: Coord{2, 0}}); !errors.Is(err, ErrIllegalMove) {
			t.Errorf("leaving palace got %v, want ErrIllegalMove", err)
		}
	})

	t.Run("Soldier_BeforeAndAfterRiverAndNoJump", func(t *testing.T) {
		b := newTestBoard()
		// 红兵未过河 (2,3)
		b.Set(Coord{2, 3}, Piece{Red, Soldier})
		// 红兵已过河 (4,5)
		b.Set(Coord{4, 5}, Piece{Red, Soldier})
		// 黑卒未过河 (2,6)
		b.Set(Coord{2, 6}, Piece{Black, Soldier})
		// 黑卒已过河 (4,4)
		b.Set(Coord{4, 4}, Piece{Black, Soldier})

		cases := []struct {
			name    string
			side    Side
			from    Coord
			to      Coord
			wantErr error
		}{
			{"红兵未过河前进", Red, Coord{2, 3}, Coord{2, 4}, nil},
			{"红兵未过河左移拒绝", Red, Coord{2, 3}, Coord{1, 3}, ErrIllegalMove},
			{"红兵未过河后退拒绝", Red, Coord{2, 3}, Coord{2, 2}, ErrIllegalMove},
			{"红兵斜走瞬移拒绝(原Bug回归)", Red, Coord{2, 3}, Coord{7, 4}, ErrIllegalMove},
			{"红兵斜走一格拒绝", Red, Coord{2, 3}, Coord{3, 4}, ErrIllegalMove},
			{"红兵过河前进", Red, Coord{4, 5}, Coord{4, 6}, nil},
			{"红兵过河左移", Red, Coord{4, 5}, Coord{3, 5}, nil},
			{"红兵过河右移", Red, Coord{4, 5}, Coord{5, 5}, nil},
			{"红兵过河后退拒绝", Red, Coord{4, 5}, Coord{4, 4}, ErrIllegalMove},
			{"红兵过河跨行斜移拒绝(原Bug回归)", Red, Coord{4, 5}, Coord{5, 8}, ErrIllegalMove},
			{"黑卒未过河前进", Black, Coord{2, 6}, Coord{2, 5}, nil},
			{"黑卒未过河横移拒绝", Black, Coord{2, 6}, Coord{3, 6}, ErrIllegalMove},
			{"黑卒过河横移", Black, Coord{4, 4}, Coord{3, 4}, nil},
			{"黑卒过河后退拒绝", Black, Coord{4, 4}, Coord{4, 5}, ErrIllegalMove},
		}
		for _, tc := range cases {
			t.Run(tc.name, func(t *testing.T) {
				err := ValidateMove(&b, tc.side, Move{From: tc.from, To: tc.to})
				if !errors.Is(err, tc.wantErr) {
					t.Errorf("got err %v, want %v", err, tc.wantErr)
				}
			})
		}
	})

	t.Run("Horse_EightDirectionsAndBlockingLegs", func(t *testing.T) {
		b := newTestBoard()
		center := Coord{4, 4}
		b.Set(center, Piece{Red, Horse})

		// 无蹩脚时 8 个方向全部合法
		if moves := LegalMovesFrom(&b, Red, center); len(moves) != 8 {
			t.Fatalf("unblocked horse moves = %d, want 8", len(moves))
		}

		// 在上方 (4,5) 与左方 (3,4) 放子蹩脚，屏蔽 4 个方向，剩余 4 个
		b.Set(Coord{4, 5}, Piece{Red, Soldier})
		b.Set(Coord{3, 4}, Piece{Black, Soldier})

		if err := ValidateMove(&b, Red, Move{From: center, To: Coord{5, 6}}); !errors.Is(err, ErrIllegalMove) {
			t.Errorf("blocked up-right horse got %v, want ErrIllegalMove", err)
		}
		if err := ValidateMove(&b, Red, Move{From: center, To: Coord{2, 3}}); !errors.Is(err, ErrIllegalMove) {
			t.Errorf("blocked left-down horse got %v, want ErrIllegalMove", err)
		}
		if err := ValidateMove(&b, Red, Move{From: center, To: Coord{6, 5}}); err != nil {
			t.Errorf("unblocked right-up horse got %v, want nil", err)
		}
		if moves := LegalMovesFrom(&b, Red, center); len(moves) != 4 {
			t.Errorf("half-blocked horse moves = %d, want 4", len(moves))
		}
	})

	t.Run("Elephant_RiverAndBlockingEye", func(t *testing.T) {
		b := newTestBoard()
		b.Set(Coord{2, 4}, Piece{Red, Elephant})
		// 不能过河
		if err := ValidateMove(&b, Red, Move{From: Coord{2, 4}, To: Coord{4, 6}}); !errors.Is(err, ErrIllegalMove) {
			t.Errorf("elephant cross river got %v, want ErrIllegalMove", err)
		}
		// 正常飞田
		if err := ValidateMove(&b, Red, Move{From: Coord{2, 4}, To: Coord{4, 2}}); err != nil {
			t.Errorf("elephant valid move got %v, want nil", err)
		}
		// 塞象眼
		b.Set(Coord{3, 3}, Piece{Black, Soldier})
		if err := ValidateMove(&b, Red, Move{From: Coord{2, 4}, To: Coord{4, 2}}); !errors.Is(err, ErrIllegalMove) {
			t.Errorf("blocked elephant eye got %v, want ErrIllegalMove", err)
		}
	})

	t.Run("Advisor_DiagonalInPalaceOnly", func(t *testing.T) {
		b := newTestBoard()
		b.Set(Coord{4, 1}, Piece{Red, Advisor})
		// 4 个角中 (3,0) 有己方帅，其余 3 个可走
		if moves := LegalMovesFrom(&b, Red, Coord{4, 1}); len(moves) != 3 {
			t.Errorf("advisor moves = %d, want 3", len(moves))
		}
		if err := ValidateMove(&b, Red, Move{From: Coord{4, 1}, To: Coord{4, 2}}); !errors.Is(err, ErrIllegalMove) {
			t.Errorf("advisor orthogonal got %v, want ErrIllegalMove", err)
		}
	})

	t.Run("Chariot_StraightLineAndBlocking", func(t *testing.T) {
		b := newTestBoard()
		b.Set(Coord{0, 0}, Piece{Red, Chariot})
		b.Set(Coord{0, 5}, Piece{Black, Soldier})
		b.Set(Coord{4, 0}, Piece{Red, Soldier})

		if err := ValidateMove(&b, Red, Move{From: Coord{0, 0}, To: Coord{0, 5}}); err != nil {
			t.Errorf("chariot capture enemy got %v, want nil", err)
		}
		if err := ValidateMove(&b, Red, Move{From: Coord{0, 0}, To: Coord{0, 6}}); !errors.Is(err, ErrIllegalMove) {
			t.Errorf("chariot jump over piece got %v, want ErrIllegalMove", err)
		}
		if err := ValidateMove(&b, Red, Move{From: Coord{0, 0}, To: Coord{4, 0}}); !errors.Is(err, ErrSameSideTarget) {
			t.Errorf("chariot capture ally got %v, want ErrSameSideTarget", err)
		}
	})

	t.Run("Cannon_MoveAndScreenCapture", func(t *testing.T) {
		b := newTestBoard()
		b.Set(Coord{1, 2}, Piece{Red, Cannon})
		b.Set(Coord{1, 5}, Piece{Red, Soldier})
		b.Set(Coord{1, 7}, Piece{Black, Horse})
		b.Set(Coord{1, 9}, Piece{Black, Chariot})

		// 不吃子直线无阻隔
		if err := ValidateMove(&b, Red, Move{From: Coord{1, 2}, To: Coord{1, 4}}); err != nil {
			t.Errorf("cannon slide got %v, want nil", err)
		}
		// 不吃子越过炮架拒绝
		if err := ValidateMove(&b, Red, Move{From: Coord{1, 2}, To: Coord{1, 6}}); !errors.Is(err, ErrIllegalMove) {
			t.Errorf("cannon slide over screen got %v, want ErrIllegalMove", err)
		}
		// 隔 1 子吃敌子
		if err := ValidateMove(&b, Red, Move{From: Coord{1, 2}, To: Coord{1, 7}}); err != nil {
			t.Errorf("cannon capture with 1 screen got %v, want nil", err)
		}
		// 隔 2 子吃敌子拒绝
		if err := ValidateMove(&b, Red, Move{From: Coord{1, 2}, To: Coord{1, 9}}); !errors.Is(err, ErrIllegalMove) {
			t.Errorf("cannon capture with 2 screens got %v, want ErrIllegalMove", err)
		}
		// 隔 0 子吃敌子拒绝
		b.Set(Coord{5, 2}, Piece{Black, Soldier})
		if err := ValidateMove(&b, Red, Move{From: Coord{1, 2}, To: Coord{5, 2}}); !errors.Is(err, ErrIllegalMove) {
			t.Errorf("cannon capture with 0 screens got %v, want ErrIllegalMove", err)
		}
	})
}

func TestSelfCheckAndPinValidation(t *testing.T) {
	// 红帅在 e0(4,0)，红车在 e2(4,2) 挡住黑车 e8(4,8)
	b, _, _, _, err := ParseFEN("4k4/4r4/9/9/9/9/9/4R4/9/4K4 w - - 0 1")
	if err != nil {
		t.Fatalf("ParseFEN failed: %v", err)
	}
	// 红车横向离开 e 列会导致红帅被黑车将军（且照面），必须禁止
	if err := ValidateMove(&b, Red, Move{From: Coord{4, 2}, To: Coord{0, 2}}); !errors.Is(err, ErrSelfCheck) {
		t.Errorf("moving pinned chariot got %v, want ErrSelfCheck", err)
	}
	// 沿 e 列上下移动保持挡住黑车，合法
	if err := ValidateMove(&b, Red, Move{From: Coord{4, 2}, To: Coord{4, 5}}); err != nil {
		t.Errorf("moving along pin line got %v, want nil", err)
	}
	// 吃掉黑车解除威胁，但此时将帅照面，仍应拒绝！
	if err := ValidateMove(&b, Red, Move{From: Coord{4, 2}, To: Coord{4, 8}}); err != nil {
		// 吃掉黑车后红车留在 e8，依然隔在帅(4,0)和将(4,9)之间，所以合法！
		t.Errorf("capturing pinning chariot while staying between generals got %v, want nil", err)
	}
}

func TestIsAttackedMatchesCanPseudoMove(t *testing.T) {
	fens := []string{
		InitialFEN,
		"r1bakab1r/9/1cn4c1/p1p1p1p1p/9/2P6/P3P1P1P/1C2C1N2/9/RNBAKAB1R w - - 0 5",
		"3ak4/4a4/4b4/9/3n1R3/2P3p2/9/3C1B3/4A4/4K4 b - - 0 12",
	}

	for _, fen := range fens {
		b, _, _, _, err := ParseFEN(fen)
		if err != nil {
			t.Fatalf("ParseFEN(%s): %v", fen, err)
		}
		for _, by := range []Side{Red, Black} {
			for y := 0; y < BoardRows; y++ {
				for x := 0; x < BoardCols; x++ {
					target := Coord{x, y}
					// 若在 target 放一颗敌子，检查 IsAttacked 与遍历 canPseudoMove 是否完全等价
					testBoard := b
					testBoard.Set(target, Piece{Side: by.Opponent(), Type: Soldier})

					got := testBoard.IsAttacked(target, by)
					want := false
					for sy := 0; sy < BoardRows && !want; sy++ {
						for sx := 0; sx < BoardCols; sx++ {
							src := Coord{sx, sy}
							if testBoard.At(src).Side == by && canPseudoMove(&testBoard, src, target) == nil {
								want = true
								break
							}
						}
					}
					if got != want {
						t.Errorf("FEN=%s by=%s target=%s: IsAttacked=%v, bruteForce=%v", fen, by, target, got, want)
					}
				}
			}
		}
	}
}

func TestPerftInitialPosition(t *testing.T) {
	var perft func(b *Board, side Side, depth int) int
	perft = func(b *Board, side Side, depth int) int {
		moves := AllLegalMoves(b, side)
		if depth == 1 {
			return len(moves)
		}
		total := 0
		for _, m := range moves {
			next := *b
			next[m.To.Y][m.To.X] = next[m.From.Y][m.From.X]
			next[m.From.Y][m.From.X] = Piece{}
			total += perft(&next, side.Opponent(), depth-1)
		}
		return total
	}

	b := NewInitialBoard()
	if got := perft(&b, Red, 1); got != 44 {
		t.Fatalf("Perft(1) = %d, want 44", got)
	}
	if got := perft(&b, Red, 2); got != 1920 {
		t.Fatalf("Perft(2) = %d, want 1920", got)
	}
}
