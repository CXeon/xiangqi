package core

import (
	"errors"
	"testing"
)

func TestFENRoundTripAndVariants(t *testing.T) {
	g := NewGame()
	if got := g.FEN(); got != InitialFEN {
		t.Fatalf("initial FEN = %q, want %q", got, InitialFEN)
	}

	// 支持标准变体字符：r(红方)、h/H(马)、e/E(象)
	variant := "rheakaehr/9/1c5c1/p1p1p1p1p/9/9/P1P1P1P1P/1C5C1/9/RHEAKAEHR r - - 0 1"
	g2, err := NewGameFromFEN(variant)
	if err != nil {
		t.Fatalf("NewGameFromFEN variant failed: %v", err)
	}
	if g2.FEN() != InitialFEN {
		t.Errorf("normalized FEN = %q, want %q", g2.FEN(), InitialFEN)
	}
}

func TestParseFENErrors(t *testing.T) {
	badFENs := []string{
		"",
		"rnbakabnr/9/9 w", // 行数不足
		"rnbakabnrr/9/1c5c1/p1p1p1p1p/9/9/P1P1P1P1P/1C5C1/9/RNBAKABNR w", // 列数超 9
		"rnbakabnr/9/1c5c1/p1p1p1p1p/9/9/P1P1P1P1P/1C5C1/9/RNBAKABNR x",  // 无效行棋方
		"rnbakabnr/9/1c5c1/p1p1p1p1p/9/9/P1P1P1P1P/1C5C1/9/RNBAZABNR w",  // 未知棋子字符
		"9/9/9/9/9/9/9/9/9/4K4 w - - 0 1",                                // 缺少黑将
		"4k4/9/9/9/9/9/9/9/9/9 w - - 0 1",                                // 缺少红帅
		"3kk4/9/9/9/9/9/9/9/9/4K4 w - - 0 1",                             // 重复黑将
		"4k4/9/9/9/9/9/9/9/9/3KK4 w - - 0 1",                             // 重复红帅
		"4k4/9/9/9/9/9/9/9/9/4K4 w foo bar",                              // 非法占位字段
		"4k4/9/9/9/9/9/9/9/9/4K4 w - - -1 1",                             // 负数半步计数
	}
	for _, fen := range badFENs {
		if _, _, _, _, err := ParseFEN(fen); !errors.Is(err, ErrInvalidFEN) {
			t.Errorf("ParseFEN(%q) got err=%v, want ErrInvalidFEN", fen, err)
		}
	}
}

func TestParseUCCI(t *testing.T) {
	m, err := ParseUCCI("h2e2")
	if err != nil {
		t.Fatalf("ParseUCCI(h2e2) err=%v", err)
	}
	if m.From != (Coord{7, 2}) || m.To != (Coord{4, 2}) || m.UCCI() != "h2e2" {
		t.Errorf("unexpected move: %+v", m)
	}

	for _, bad := range []string{"", "h2", "j2e2", "h2e:", "a0a00"} {
		if _, err := ParseUCCI(bad); !errors.Is(err, ErrInvalidMoveFormat) {
			t.Errorf("ParseUCCI(%q) got %v, want ErrInvalidMoveFormat", bad, err)
		}
	}
}
