package core

// Game 是纯同步、确定性的中国象棋对局状态机。
// 不内含 goroutine/channel，便于单元测试、UI 同步渲染以及未来对接网络传输层或 AI 引擎。
type Game struct {
	board           Board
	turn            Side
	status          GameStatus
	endReason       EndReason
	halfMoveClock   int
	fullMoveCount   int
	history         []MoveRecord
	capturedByRed   []Piece
	capturedByBlack []Piece
}

// NewGame 创建一局标准初始中国象棋（红方先行）。
func NewGame() *Game {
	g := &Game{}
	g.Reset()
	return g
}

// NewGameFromFEN 根据 FEN 字符串初始化一局象棋（可用于残局、复盘、网络同步）。
func NewGameFromFEN(fen string) (*Game, error) {
	b, turn, halfClock, fullMove, err := ParseFEN(fen)
	if err != nil {
		return nil, err
	}
	g := &Game{
		board:           b,
		turn:            turn,
		status:          StatusPlaying,
		endReason:       EndReasonNone,
		halfMoveClock:   halfClock,
		fullMoveCount:   fullMove,
		history:         make([]MoveRecord, 0, 64),
		capturedByRed:   make([]Piece, 0, 16),
		capturedByBlack: make([]Piece, 0, 16),
	}
	g.evaluateTerminalState()
	return g, nil
}

// Reset 将棋局重置为标准开局。
func (g *Game) Reset() {
	g.board = NewInitialBoard()
	g.turn = Red
	g.status = StatusPlaying
	g.endReason = EndReasonNone
	g.halfMoveClock = 0
	g.fullMoveCount = 1
	g.history = make([]MoveRecord, 0, 64)
	g.capturedByRed = make([]Piece, 0, 16)
	g.capturedByBlack = make([]Piece, 0, 16)
}

// Board 返回当前棋盘的值拷贝（调用方无法篡改内核状态）。
func (g *Game) Board() Board {
	return g.board
}

// PieceAt 返回指定坐标的棋子。
func (g *Game) PieceAt(c Coord) Piece {
	return g.board.At(c)
}

func (g *Game) Turn() Side           { return g.turn }
func (g *Game) Status() GameStatus   { return g.status }
func (g *Game) EndReason() EndReason { return g.endReason }
func (g *Game) IsInCheck(side Side) bool {
	return g.board.IsInCheck(side)
}

func (g *Game) FEN() string {
	return ToFEN(&g.board, g.turn, g.halfMoveClock, g.fullMoveCount)
}

// History 返回走子历史的拷贝。
func (g *Game) History() []MoveRecord {
	out := make([]MoveRecord, len(g.history))
	copy(out, g.history)
	return out
}

// LegalMoves 返回当前回合方在 from 位置棋子的全部合法落点。
func (g *Game) LegalMoves(from Coord) []Coord {
	if g.status.IsOver() {
		return nil
	}
	return LegalMovesFrom(&g.board, g.turn, from)
}

// AllLegalMoves 返回当前回合方的全部合法走法。
func (g *Game) AllLegalMoves() []Move {
	if g.status.IsOver() {
		return nil
	}
	return AllLegalMoves(&g.board, g.turn)
}

// ApplyUCCI 解析并执行一步 UCCI 走法（如 "h2e2"）。
func (g *Game) ApplyUCCI(ucci string) (MoveResult, error) {
	m, err := ParseUCCI(ucci)
	if err != nil {
		return MoveResult{}, err
	}
	return g.ApplyMove(m)
}

// ApplyMove 校验并执行一步走子，同时自动判定将军、将死、困毙及自然和棋。
func (g *Game) ApplyMove(m Move) (MoveResult, error) {
	if g.status.IsOver() {
		return MoveResult{}, ErrGameOver
	}
	if err := ValidateMove(&g.board, g.turn, m); err != nil {
		return MoveResult{}, err
	}

	mover := g.turn
	piece := g.board.At(m.From)
	captured := g.board.At(m.To)
	notation := FormatChineseNotation(&g.board, m)
	prevHalfClock := g.halfMoveClock

	// 执行落子
	g.board.Set(m.To, piece)
	g.board.Set(m.From, Piece{})

	// 更新吃子与自然限着计数
	if !captured.IsEmpty() {
		g.halfMoveClock = 0
		if mover == Red {
			g.capturedByRed = append(g.capturedByRed, captured)
		} else {
			g.capturedByBlack = append(g.capturedByBlack, captured)
		}
	} else {
		g.halfMoveClock++
	}

	if mover == Black {
		g.fullMoveCount++
	}

	g.turn = mover.Opponent()
	inCheck := g.board.IsInCheck(g.turn)

	record := MoveRecord{
		Move:              m,
		Piece:             piece,
		Captured:          captured,
		Notation:          notation,
		InCheck:           inCheck,
		PrevHalfMoveClock: prevHalfClock,
	}
	g.history = append(g.history, record)

	g.evaluateTerminalState()

	return MoveResult{
		Record:    record,
		Status:    g.status,
		EndReason: g.endReason,
		NextTurn:  g.turn,
		InCheck:   inCheck,
	}, nil
}

// evaluateTerminalState 检查当前回合方是否已无合法着法（将死/困毙）或达到和棋条件。
func (g *Game) evaluateTerminalState() {
	if !HasAnyLegalMove(&g.board, g.turn) {
		winner := g.turn.Opponent()
		if winner == Red {
			g.status = StatusRedWin
		} else {
			g.status = StatusBlackWin
		}
		if g.board.IsInCheck(g.turn) {
			g.endReason = EndReasonCheckmate
		} else {
			g.endReason = EndReasonStalemate
		}
		return
	}

	if !HasSufficientMaterial(&g.board) {
		g.status = StatusDraw
		g.endReason = EndReasonDrawByInsufficientMaterial
		return
	}

	if g.halfMoveClock >= MaxHalfMoveClock {
		g.status = StatusDraw
		g.endReason = EndReasonDrawBySixtyMove
		return
	}

	g.status = StatusPlaying
	g.endReason = EndReasonNone
}

// Undo 撤销上一步走子，恢复盘面、回合与终局状态。
func (g *Game) Undo() (MoveRecord, error) {
	if len(g.history) == 0 {
		return MoveRecord{}, ErrNothingToUndo
	}

	last := g.history[len(g.history)-1]
	g.history = g.history[:len(g.history)-1]

	g.board.Set(last.Move.From, last.Piece)
	g.board.Set(last.Move.To, last.Captured)

	if !last.Captured.IsEmpty() {
		if last.Piece.Side == Red && len(g.capturedByRed) > 0 {
			g.capturedByRed = g.capturedByRed[:len(g.capturedByRed)-1]
		} else if last.Piece.Side == Black && len(g.capturedByBlack) > 0 {
			g.capturedByBlack = g.capturedByBlack[:len(g.capturedByBlack)-1]
		}
	}

	if last.Piece.Side == Black && g.fullMoveCount > 1 {
		g.fullMoveCount--
	}

	g.turn = last.Piece.Side
	g.halfMoveClock = last.PrevHalfMoveClock
	g.status = StatusPlaying
	g.endReason = EndReasonNone

	return last, nil
}

// Resign 指定阵营认输。
func (g *Game) Resign(side Side) error {
	if g.status.IsOver() {
		return ErrGameOver
	}
	if side == Red {
		g.status = StatusBlackWin
	} else if side == Black {
		g.status = StatusRedWin
	} else {
		return ErrWrongTurn
	}
	g.endReason = EndReasonResign
	return nil
}

// AgreeDraw 双方协议和棋。
func (g *Game) AgreeDraw() error {
	if g.status.IsOver() {
		return ErrGameOver
	}
	g.status = StatusDraw
	g.endReason = EndReasonDrawAgreement
	return nil
}

// Snapshot 返回当前对局的一份只读快照。
func (g *Game) Snapshot() Snapshot {
	snap := Snapshot{
		Board:           g.board,
		Turn:            g.turn,
		Status:          g.status,
		EndReason:       g.endReason,
		InCheck:         g.board.IsInCheck(g.turn),
		MoveCount:       len(g.history),
		FullMoveCount:   g.fullMoveCount,
		HalfMoveClock:   g.halfMoveClock,
		CapturedByRed:   append([]Piece(nil), g.capturedByRed...),
		CapturedByBlack: append([]Piece(nil), g.capturedByBlack...),
		FEN:             g.FEN(),
	}
	if len(g.history) > 0 {
		last := g.history[len(g.history)-1]
		snap.LastMove = &last
	}
	return snap
}
