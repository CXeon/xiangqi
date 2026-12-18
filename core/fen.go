package core

import (
	"fmt"
	"strconv"
	"strings"
)

// InitialFEN 是标准中国象棋开局 FEN。
const InitialFEN = "rnbakabnr/9/1c5c1/p1p1p1p1p/9/9/P1P1P1P1P/1C5C1/9/RNBAKABNR w - - 0 1"

// ToFEN 将盘面与回合信息序列化为标准中国象棋 FEN 字符串。
func ToFEN(b *Board, turn Side, halfMoveClock, fullMoveCount int) string {
	var sb strings.Builder
	for y := BoardRows - 1; y >= 0; y-- {
		empty := 0
		for x := 0; x < BoardCols; x++ {
			p := b[y][x]
			if p.IsEmpty() {
				empty++
				continue
			}
			if empty > 0 {
				sb.WriteByte(byte('0' + empty))
				empty = 0
			}
			sb.WriteByte(p.FENChar())
		}
		if empty > 0 {
			sb.WriteByte(byte('0' + empty))
		}
		if y > 0 {
			sb.WriteByte('/')
		}
	}
	sb.WriteByte(' ')
	sb.WriteString(turn.FENChar())
	sb.WriteString(" - - ")
	sb.WriteString(strconv.Itoa(halfMoveClock))
	sb.WriteByte(' ')
	sb.WriteString(strconv.Itoa(fullMoveCount))
	return sb.String()
}

// ParseFEN 解析中国象棋 FEN 字符串，兼容标准 UCCI/WXF 变体（w/r、n/h、b/e）。
func ParseFEN(fen string) (b Board, turn Side, halfMoveClock, fullMoveCount int, err error) {
	fields := strings.Fields(strings.TrimSpace(fen))
	if len(fields) < 2 || len(fields) > 6 {
		return Board{}, SideNone, 0, 0, fmt.Errorf("%w: 字段数量错误", ErrInvalidFEN)
	}

	ranks := strings.Split(fields[0], "/")
	if len(ranks) != BoardRows {
		return Board{}, SideNone, 0, 0, fmt.Errorf("%w: 行数应为 %d，实际 %d", ErrInvalidFEN, BoardRows, len(ranks))
	}

	redGenerals := 0
	blackGenerals := 0
	for rowIdx, rank := range ranks {
		y := BoardRows - 1 - rowIdx
		x := 0
		for i := 0; i < len(rank); i++ {
			ch := rank[i]
			if ch >= '1' && ch <= '9' {
				x += int(ch - '0')
				if x > BoardCols {
					return Board{}, SideNone, 0, 0, fmt.Errorf("%w: 第 %d 行列数超界", ErrInvalidFEN, y)
				}
				continue
			}
			piece, ok := pieceFromFENChar(ch)
			if !ok {
				return Board{}, SideNone, 0, 0, fmt.Errorf("%w: 未知棋子字符 %q", ErrInvalidFEN, ch)
			}
			if x >= BoardCols {
				return Board{}, SideNone, 0, 0, fmt.Errorf("%w: 第 %d 行列数超界", ErrInvalidFEN, y)
			}
			if piece.Type == General {
				if piece.Side == Red {
					redGenerals++
				} else {
					blackGenerals++
				}
			}
			b[y][x] = piece
			x++
		}
		if x != BoardCols {
			return Board{}, SideNone, 0, 0, fmt.Errorf("%w: 第 %d 行列数应为 %d，实际 %d", ErrInvalidFEN, y, BoardCols, x)
		}
	}

	switch strings.ToLower(fields[1]) {
	case "w", "r":
		turn = Red
	case "b":
		turn = Black
	default:
		return Board{}, SideNone, 0, 0, fmt.Errorf("%w: 无效行棋方 %q", ErrInvalidFEN, fields[1])
	}

	if len(fields) >= 3 && fields[2] != "-" {
		return Board{}, SideNone, 0, 0, fmt.Errorf("%w: 无效字段 %q", ErrInvalidFEN, fields[2])
	}
	if len(fields) >= 4 && fields[3] != "-" {
		return Board{}, SideNone, 0, 0, fmt.Errorf("%w: 无效字段 %q", ErrInvalidFEN, fields[3])
	}

	halfMoveClock = 0
	fullMoveCount = 1
	if len(fields) >= 5 {
		halfMoveClock, err = strconv.Atoi(fields[4])
		if err != nil || halfMoveClock < 0 {
			return Board{}, SideNone, 0, 0, fmt.Errorf("%w: 无效半步计数 %q", ErrInvalidFEN, fields[4])
		}
	}
	if len(fields) >= 6 {
		fullMoveCount, err = strconv.Atoi(fields[5])
		if err != nil || fullMoveCount < 1 {
			return Board{}, SideNone, 0, 0, fmt.Errorf("%w: 无效回合计数 %q", ErrInvalidFEN, fields[5])
		}
	}

	if redGenerals != 1 {
		return Board{}, SideNone, 0, 0, fmt.Errorf("%w: 红帅数量应为 1，实际 %d", ErrInvalidFEN, redGenerals)
	}
	if blackGenerals != 1 {
		return Board{}, SideNone, 0, 0, fmt.Errorf("%w: 黑将数量应为 1，实际 %d", ErrInvalidFEN, blackGenerals)
	}

	return b, turn, halfMoveClock, fullMoveCount, nil
}

func pieceFromFENChar(ch byte) (Piece, bool) {
	side := Black
	lower := ch
	if ch >= 'A' && ch <= 'Z' {
		side = Red
		lower = ch + ('a' - 'A')
	}
	switch lower {
	case 'k':
		return Piece{Side: side, Type: General}, true
	case 'a':
		return Piece{Side: side, Type: Advisor}, true
	case 'b', 'e':
		return Piece{Side: side, Type: Elephant}, true
	case 'n', 'h':
		return Piece{Side: side, Type: Horse}, true
	case 'r':
		return Piece{Side: side, Type: Chariot}, true
	case 'c':
		return Piece{Side: side, Type: Cannon}, true
	case 'p':
		return Piece{Side: side, Type: Soldier}, true
	default:
		return Piece{}, false
	}
}
