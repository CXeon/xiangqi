package core

import (
	"errors"
	"fmt"
)

const (
	BoardCols        = 9
	BoardRows        = 10
	MaxHalfMoveClock = 120 // 60 回合（120 半步）无吃子自然限着判和
)

var (
	ErrGameOver          = errors.New("对局已结束")
	ErrInvalidCoord      = errors.New("坐标超出棋盘范围")
	ErrNoPiece           = errors.New("起始位置没有棋子")
	ErrWrongTurn         = errors.New("当前不是该方回合")
	ErrSameSideTarget    = errors.New("目标位置已有己方棋子")
	ErrIllegalMove       = errors.New("不符合棋子走法规则")
	ErrSelfCheck         = errors.New("不能送将或造成将帅照面")
	ErrNothingToUndo     = errors.New("当前没有可悔的步数")
	ErrInvalidMoveFormat = errors.New("走法格式无效")
	ErrInvalidFEN        = errors.New("FEN 格式无效")
)

// Side 表示对弈阵营（红先黑后）。
type Side uint8

const (
	SideNone Side = iota
	Red
	Black
)

func (s Side) Opponent() Side {
	switch s {
	case Red:
		return Black
	case Black:
		return Red
	default:
		return SideNone
	}
}

func (s Side) String() string {
	switch s {
	case Red:
		return "红方"
	case Black:
		return "黑方"
	default:
		return "无"
	}
}

func (s Side) FENChar() string {
	switch s {
	case Red:
		return "w"
	case Black:
		return "b"
	default:
		return "-"
	}
}

// PieceType 表示 7 种象棋子力。
type PieceType uint8

const (
	PieceNone PieceType = iota
	General             // 帅 / 将
	Advisor             // 仕 / 士
	Elephant            // 相 / 象
	Horse               // 马
	Chariot             // 车
	Cannon              // 炮
	Soldier             // 兵 / 卒
)

// Piece 是轻量值类型的棋子，零值表示空位。
type Piece struct {
	Side Side
	Type PieceType
}

func (p Piece) IsEmpty() bool {
	return p.Side == SideNone || p.Type == PieceNone
}

func (p Piece) Name() string {
	if p.IsEmpty() {
		return ""
	}
	if p.Side == Red {
		switch p.Type {
		case General:
			return "帅"
		case Advisor:
			return "仕"
		case Elephant:
			return "相"
		case Horse:
			return "马"
		case Chariot:
			return "车"
		case Cannon:
			return "炮"
		case Soldier:
			return "兵"
		}
	}
	switch p.Type {
	case General:
		return "将"
	case Advisor:
		return "士"
	case Elephant:
		return "象"
	case Horse:
		return "马"
	case Chariot:
		return "车"
	case Cannon:
		return "炮"
	case Soldier:
		return "卒"
	}
	return ""
}

func (p Piece) FENChar() byte {
	var ch byte
	switch p.Type {
	case General:
		ch = 'k'
	case Advisor:
		ch = 'a'
	case Elephant:
		ch = 'b'
	case Horse:
		ch = 'n'
	case Chariot:
		ch = 'r'
	case Cannon:
		ch = 'c'
	case Soldier:
		ch = 'p'
	default:
		return 0
	}
	if p.Side == Red {
		return ch - ('a' - 'A')
	}
	return ch
}

// Coord 表示逻辑棋盘坐标（标准 UCCI 坐标系）：
// X ∈ [0, 8] 从红方视角由左到右（对应 a..i），
// Y ∈ [0, 9] 从红方视角由下到上（0 为红方底线，9 为黑方底线）。
type Coord struct {
	X int
	Y int
}

func (c Coord) InBounds() bool {
	return c.X >= 0 && c.X < BoardCols && c.Y >= 0 && c.Y < BoardRows
}

func (c Coord) UCCI() string {
	if !c.InBounds() {
		return "??"
	}
	return fmt.Sprintf("%c%d", 'a'+c.X, c.Y)
}

func (c Coord) String() string {
	return c.UCCI()
}

// Move 表示一步走子。
type Move struct {
	From Coord
	To   Coord
}

func (m Move) UCCI() string {
	return m.From.UCCI() + m.To.UCCI()
}

func (m Move) String() string {
	return m.UCCI()
}

// ParseUCCI 解析 4 字符 UCCI 走法（如 "h2e2"）。
func ParseUCCI(s string) (Move, error) {
	if len(s) != 4 {
		return Move{}, fmt.Errorf("%w: %q", ErrInvalidMoveFormat, s)
	}
	fromX := int(s[0]) - 'a'
	fromY := int(s[1]) - '0'
	toX := int(s[2]) - 'a'
	toY := int(s[3]) - '0'
	m := Move{
		From: Coord{X: fromX, Y: fromY},
		To:   Coord{X: toX, Y: toY},
	}
	if !m.From.InBounds() || !m.To.InBounds() {
		return Move{}, fmt.Errorf("%w: %q", ErrInvalidMoveFormat, s)
	}
	return m, nil
}

// GameStatus 表示对局状态。
type GameStatus uint8

const (
	StatusPlaying GameStatus = iota
	StatusRedWin
	StatusBlackWin
	StatusDraw
)

func (s GameStatus) IsOver() bool {
	return s != StatusPlaying
}

func (s GameStatus) Winner() Side {
	switch s {
	case StatusRedWin:
		return Red
	case StatusBlackWin:
		return Black
	default:
		return SideNone
	}
}

func (s GameStatus) String() string {
	switch s {
	case StatusPlaying:
		return "对弈中"
	case StatusRedWin:
		return "红方胜"
	case StatusBlackWin:
		return "黑方胜"
	case StatusDraw:
		return "和棋"
	default:
		return "未知"
	}
}

// EndReason 表示对局结束原因。
type EndReason uint8

const (
	EndReasonNone EndReason = iota
	EndReasonCheckmate
	EndReasonStalemate
	EndReasonResign
	EndReasonDrawAgreement
	EndReasonDrawBySixtyMove
	EndReasonDrawByInsufficientMaterial
)

func (r EndReason) String() string {
	switch r {
	case EndReasonCheckmate:
		return "将死"
	case EndReasonStalemate:
		return "困毙"
	case EndReasonResign:
		return "认输"
	case EndReasonDrawAgreement:
		return "协议和棋"
	case EndReasonDrawBySixtyMove:
		return "60回合无吃子判和"
	case EndReasonDrawByInsufficientMaterial:
		return "双方无进攻子力判和"
	default:
		return ""
	}
}

// MoveRecord 记录一步已落子的完整上下文，用于历史展示、复盘与悔棋。
type MoveRecord struct {
	Move              Move
	Piece             Piece
	Captured          Piece
	Notation          string
	InCheck           bool
	PrevHalfMoveClock int
}

// MoveResult 表示一次合法落子后的结果摘要。
type MoveResult struct {
	Record    MoveRecord
	Status    GameStatus
	EndReason EndReason
	NextTurn  Side
	InCheck   bool
}

// Snapshot 是供应用层/传输层只读消费的对局快照。
type Snapshot struct {
	Board           Board
	Turn            Side
	Status          GameStatus
	EndReason       EndReason
	InCheck         bool
	LastMove        *MoveRecord
	MoveCount       int
	FullMoveCount   int
	HalfMoveClock   int
	CapturedByRed   []Piece
	CapturedByBlack []Piece
	FEN             string
}
