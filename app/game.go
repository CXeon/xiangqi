package app

import (
	"context"
	"fmt"
	"strings"
	"time"

	"github.com/CXeon/xiangqi/ai"
	"github.com/CXeon/xiangqi/core"
	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/inpututil"
	"github.com/hajimehoshi/ebiten/v2/text/v2"
	"github.com/hajimehoshi/ebiten/v2/vector"
)

const (
	headerHeight    = 48
	boardAreaHeight = 640
	footerHeight    = 88

	ScreenWidth  = 576
	ScreenHeight = headerHeight + boardAreaHeight + footerHeight

	boardOriginX = 32
	boardOriginY = headerHeight + 32
	gridSize     = 64
	emptyHitDist = 28

	aiMinThinkDelay = 240 * time.Millisecond
)

type gameMode uint8

const (
	modePvE gameMode = iota
	modePvP
)

type aiMoveResult struct {
	gen  uint64
	move core.Move
	err  error
}

// Game 是应用层 UI 控制器，完全以 core.Game 为唯一数据源驱动渲染，
// 并通过独立的 ai.Engine 在后台异步计算电脑落子。
type Game struct {
	engine *core.Game
	assets *Assets

	mode            gameMode
	humanSide       core.Side
	difficulty      ai.Difficulty
	setupDifficulty ai.Difficulty
	showSetup       bool
	hasStartedGame  bool

	flipped      bool
	selected     *core.Coord
	legalTargets []core.Coord
	notice       string
	noticeIsErr  bool

	// 异步电脑思考状态（仅在 Ebiten 主循环线程读写，后台协程只读值拷贝盘面）
	aiThinking    bool
	aiFailed      bool
	aiCancel      context.CancelFunc
	aiGen         uint64
	aiStartedAt   time.Time
	aiResultCh    chan aiMoveResult
	pendingAIMove *aiMoveResult

	// 底部操作栏按钮
	btnUndo   *uiButton
	btnFlip   *uiButton
	btnResign *uiButton
	btnReset  *uiButton

	// 开局/切换阵营弹窗按钮
	btnDiffEasy   *uiButton
	btnDiffNormal *uiButton
	btnDiffHard   *uiButton
	btnPickRed    *uiButton
	btnPickBlack  *uiButton
	btnPickPvP    *uiButton
	btnSetupBack  *uiButton

	// 终局弹窗按钮
	btnOverlayAgain *uiButton
	btnOverlaySetup *uiButton
	btnOverlayUndo  *uiButton
}

// NewGame 创建并初始化象棋应用实例，默认进入开局选边界面。
func NewGame() (*Game, error) {
	res, err := LoadAssets()
	if err != nil {
		return nil, err
	}

	g := &Game{
		engine:          core.NewGame(),
		assets:          res,
		mode:            modePvE,
		humanSide:       core.Red,
		difficulty:      ai.LevelNormal,
		setupDifficulty: ai.LevelNormal,
		showSetup:       true,
		notice:          "请选择执红先行或执黑后行，开始人机对弈",
	}
	g.initButtons()
	return g, nil
}

func (g *Game) initButtons() {
	// 底部功能栏 4 按钮
	btnW := 112
	btnH := 34
	gap := 20
	totalW := 4*btnW + 3*gap
	startX := (ScreenWidth - totalW) / 2
	btnY := headerHeight + boardAreaHeight + 42

	g.btnUndo = &uiButton{x: startX, y: btnY, w: btnW, h: btnH, label: "悔棋 (Z)", enabled: false}
	g.btnFlip = &uiButton{x: startX + (btnW + gap), y: btnY, w: btnW, h: btnH, label: "翻转 (F)", enabled: true}
	g.btnResign = &uiButton{x: startX + 2*(btnW+gap), y: btnY, w: btnW, h: btnH, label: "认输", enabled: false}
	g.btnReset = &uiButton{x: startX + 3*(btnW+gap), y: btnY, w: btnW, h: btnH, label: "新局 (R)", enabled: true}

	// 开局选边弹窗按钮
	cardW := 376
	cardH := 316
	cardX := (ScreenWidth - cardW) / 2
	cardY := headerHeight + (boardAreaHeight-cardH)/2

	diffW := 96
	diffGap := 16
	diffStartX := cardX + (cardW-(3*diffW+2*diffGap))/2
	diffY := cardY + 114
	g.btnDiffEasy = &uiButton{x: diffStartX, y: diffY, w: diffW, h: 32, label: "入门", enabled: true}
	g.btnDiffNormal = &uiButton{x: diffStartX + (diffW + diffGap), y: diffY, w: diffW, h: 32, label: "进阶", enabled: true}
	g.btnDiffHard = &uiButton{x: diffStartX + 2*(diffW+diffGap), y: diffY, w: diffW, h: 32, label: "挑战", enabled: true}

	sideW := 148
	sideGap := 24
	sideStartX := cardX + (cardW-(2*sideW+sideGap))/2
	sideY := cardY + 174
	g.btnPickRed = &uiButton{x: sideStartX, y: sideY, w: sideW, h: 46, label: "执红先行", enabled: true, style: btnStyleRed}
	g.btnPickBlack = &uiButton{x: sideStartX + sideW + sideGap, y: sideY, w: sideW, h: 46, label: "执黑后行", enabled: true, style: btnStyleBlack}

	secY := cardY + 244
	g.btnPickPvP = &uiButton{x: sideStartX, y: secY, w: 2*sideW + sideGap, h: 36, label: "双人同屏对弈", enabled: true, style: btnStyleSecondary}
	g.btnSetupBack = &uiButton{x: sideStartX + sideW + sideGap, y: secY, w: sideW, h: 36, label: "返回对局", enabled: false, style: btnStyleSecondary}

	// 终局弹窗按钮（3 个按钮）
	ovBtnW := 96
	ovGap := 12
	ovTotalW := 3*ovBtnW + 2*ovGap
	ovStartX := (ScreenWidth - ovTotalW) / 2
	ovBtnY := headerHeight + boardAreaHeight/2 + 34
	g.btnOverlayAgain = &uiButton{x: ovStartX, y: ovBtnY, w: ovBtnW, h: 38, label: "再来一局", enabled: true}
	g.btnOverlaySetup = &uiButton{x: ovStartX + (ovBtnW + ovGap), y: ovBtnY, w: ovBtnW, h: 38, label: "更换阵营", enabled: true, style: btnStyleSecondary}
	g.btnOverlayUndo = &uiButton{x: ovStartX + 2*(ovBtnW+ovGap), y: ovBtnY, w: ovBtnW, h: 38, label: "悔棋继续", enabled: true}
}

// Close 取消可能正在运行的电脑思考协程并释放资源。
func (g *Game) Close() {
	g.cancelAITurn()
}

func (g *Game) Layout(outsideWidth, outsideHeight int) (int, int) {
	return ScreenWidth, ScreenHeight
}

func (g *Game) Update() error {
	// 1. 处理后台 AI 思考结果（非阻塞，不卡帧）
	g.pollAIResult()

	snap := g.engine.Snapshot()
	g.syncButtonStates(&snap)

	// 2. 若当前轮到电脑行棋且未在弹窗中，自动启动异步思考
	if !g.showSetup && g.mode == modePvE && !snap.Status.IsOver() && snap.Turn != g.humanSide && !g.aiThinking && !g.aiFailed {
		g.startAITurn()
	}

	// 3. 键盘快捷键
	if inpututil.IsKeyJustPressed(ebiten.KeyEscape) {
		if g.showSetup && g.hasStartedGame {
			g.showSetup = false
			return nil
		}
		if g.selected != nil {
			g.clearSelection()
			g.restoreIdleNotice(&snap)
		}
	}
	if !g.showSetup {
		if inpututil.IsKeyJustPressed(ebiten.KeyZ) || inpututil.IsKeyJustPressed(ebiten.KeyBackspace) {
			g.handleUndo()
			return nil
		}
		if inpututil.IsKeyJustPressed(ebiten.KeyF) {
			g.handleFlip()
			return nil
		}
		if inpututil.IsKeyJustPressed(ebiten.KeyR) {
			g.openSetupModal()
			return nil
		}
	}

	if !inpututil.IsMouseButtonJustPressed(ebiten.MouseButtonLeft) {
		return nil
	}
	mx, my := ebiten.CursorPosition()

	// 4. 开局选边弹窗优先响应点击
	if g.showSetup {
		g.handleSetupClick(mx, my)
		return nil
	}

	// 5. 底部功能栏按钮（电脑思考时依然可用）
	switch {
	case g.btnUndo.Contains(mx, my):
		g.handleUndo()
		return nil
	case g.btnFlip.Contains(mx, my):
		g.handleFlip()
		return nil
	case g.btnResign.Contains(mx, my):
		g.handleResign()
		return nil
	case g.btnReset.Contains(mx, my):
		g.openSetupModal()
		return nil
	}

	// 6. 终局弹窗交互
	if snap.Status.IsOver() {
		switch {
		case g.btnOverlayAgain.Contains(mx, my):
			g.restartCurrentMode()
		case g.btnOverlaySetup.Contains(mx, my):
			g.openSetupModal()
		case g.btnOverlayUndo.Contains(mx, my):
			g.handleUndo()
		}
		return nil
	}

	// 7. 人机模式下非玩家回合禁止操作棋盘
	if !g.isHumanTurn(snap.Turn) || g.aiThinking {
		return nil
	}

	// 8. 棋盘落子交互
	coord, hit := g.hitBoard(mx, my, &snap.Board)
	if !hit {
		if g.selected != nil {
			g.clearSelection()
			g.restoreIdleNotice(&snap)
		}
		return nil
	}

	clickedPiece := snap.Board.At(coord)

	// 点到当前可操作己方棋子：选中或取消选中
	if !clickedPiece.IsEmpty() && clickedPiece.Side == snap.Turn {
		if g.selected != nil && *g.selected == coord {
			g.clearSelection()
			g.restoreIdleNotice(&snap)
			return nil
		}
		c := coord
		g.selected = &c
		g.legalTargets = g.engine.LegalMoves(coord)
		if len(g.legalTargets) == 0 {
			g.setNotice(fmt.Sprintf("已选中 %s，当前无合法落点", clickedPiece.Name()), true)
		} else {
			g.setNotice(fmt.Sprintf("已选中 %s，请选择目标落点", clickedPiece.Name()), false)
		}
		return nil
	}

	// 已选中棋子，尝试移动到目标位置或吃子
	if g.selected != nil {
		res, err := g.engine.ApplyMove(core.Move{From: *g.selected, To: coord})
		if err != nil {
			g.setNotice(err.Error(), true)
			return nil
		}
		g.clearSelection()
		g.aiFailed = false
		g.setNotice(g.formatMoveNotice(res), false)
		// 玩家落子后同帧立即启动电脑思考，避免首帧出现空白或思考计时抖动
		if g.mode == modePvE && !res.Status.IsOver() && res.NextTurn != g.humanSide {
			g.startAITurn()
		}
	}

	return nil
}

func (g *Game) isHumanTurn(turn core.Side) bool {
	if g.mode == modePvP {
		return true
	}
	return turn == g.humanSide
}

func (g *Game) canUndo(snap *core.Snapshot) bool {
	if g.mode == modePvP {
		return snap.MoveCount > 0
	}
	if g.humanSide == core.Red {
		return snap.MoveCount >= 1
	}
	// 玩家执黑时，第 1 步是电脑红方开局，玩家至少走过一步（总步数 >= 2）才允许悔棋
	return snap.MoveCount >= 2
}

func (g *Game) syncButtonStates(snap *core.Snapshot) {
	g.btnUndo.enabled = !g.showSetup && g.canUndo(snap)
	g.btnFlip.enabled = !g.showSetup
	g.btnResign.enabled = !g.showSetup && !snap.Status.IsOver()
	g.btnReset.enabled = !g.showSetup
	g.btnOverlayUndo.enabled = g.canUndo(snap)

	// 难度高亮态（反映弹窗内的暂选难度，不干扰当前进行中对局）
	g.btnDiffEasy.style = btnStyleSecondary
	g.btnDiffNormal.style = btnStyleSecondary
	g.btnDiffHard.style = btnStyleSecondary
	switch g.setupDifficulty {
	case ai.LevelEasy:
		g.btnDiffEasy.style = btnStyleActive
	case ai.LevelNormal:
		g.btnDiffNormal.style = btnStyleActive
	case ai.LevelHard:
		g.btnDiffHard.style = btnStyleActive
	}

	// 中途打开新局面板时，底部并排显示“双人同屏”和“返回对局”
	cardW := 376
	cardX := (ScreenWidth - cardW) / 2
	sideW := 148
	sideGap := 24
	sideStartX := cardX + (cardW-(2*sideW+sideGap))/2
	if g.hasStartedGame {
		g.btnPickPvP.x = sideStartX
		g.btnPickPvP.w = sideW
		g.btnPickPvP.label = "双人同屏"
		g.btnSetupBack.enabled = true
	} else {
		g.btnPickPvP.x = sideStartX
		g.btnPickPvP.w = 2*sideW + sideGap
		g.btnPickPvP.label = "双人同屏对弈"
		g.btnSetupBack.enabled = false
	}
}

func (g *Game) handleSetupClick(mx, my int) {
	switch {
	case g.btnDiffEasy.Contains(mx, my):
		g.setupDifficulty = ai.LevelEasy
	case g.btnDiffNormal.Contains(mx, my):
		g.setupDifficulty = ai.LevelNormal
	case g.btnDiffHard.Contains(mx, my):
		g.setupDifficulty = ai.LevelHard
	case g.btnPickRed.Contains(mx, my):
		g.difficulty = g.setupDifficulty
		g.startPvEGame(core.Red)
	case g.btnPickBlack.Contains(mx, my):
		g.difficulty = g.setupDifficulty
		g.startPvEGame(core.Black)
	case g.btnPickPvP.Contains(mx, my):
		g.startPvPGame()
	case g.btnSetupBack.Contains(mx, my):
		g.showSetup = false
	}
}

func (g *Game) startPvEGame(humanSide core.Side) {
	g.cancelAITurn()
	g.mode = modePvE
	g.humanSide = humanSide
	g.flipped = (humanSide == core.Black)
	g.showSetup = false
	g.hasStartedGame = true
	g.aiFailed = false
	g.engine.Reset()
	g.clearSelection()

	if humanSide == core.Red {
		g.setNotice(fmt.Sprintf("人机对弈（%s）：你执红先行，请落子", g.difficulty), false)
	} else {
		g.setNotice(fmt.Sprintf("人机对弈（%s）：你执黑后行，电脑红方思考中...", g.difficulty), false)
		g.startAITurn()
	}
}

func (g *Game) startPvPGame() {
	g.cancelAITurn()
	g.mode = modePvP
	g.humanSide = core.SideNone
	g.flipped = false
	g.showSetup = false
	g.hasStartedGame = true
	g.aiFailed = false
	g.engine.Reset()
	g.clearSelection()
	g.setNotice("双人同屏对弈开始，红方先行", false)
}

func (g *Game) restartCurrentMode() {
	if g.mode == modePvE {
		g.startPvEGame(g.humanSide)
	} else {
		g.startPvPGame()
	}
}

func (g *Game) openSetupModal() {
	if g.selected != nil {
		g.clearSelection()
		snap := g.engine.Snapshot()
		g.restoreIdleNotice(&snap)
	}
	g.setupDifficulty = g.difficulty
	g.showSetup = true
}

func (g *Game) startAITurn() {
	g.cancelAITurn()

	boardCopy := g.engine.Board()
	aiSide := g.engine.Turn()
	historyCopy := g.engine.History()
	difficulty := g.difficulty

	g.aiGen++
	gen := g.aiGen
	ctx, cancel := context.WithCancel(context.Background())
	ch := make(chan aiMoveResult, 1)

	g.aiCancel = cancel
	g.aiThinking = true
	g.aiStartedAt = time.Now()
	g.aiResultCh = ch
	g.pendingAIMove = nil

	go func() {
		eng := ai.NewEngine(difficulty)
		move, err := eng.ChooseMove(ctx, boardCopy, aiSide, historyCopy)
		ch <- aiMoveResult{gen: gen, move: move, err: err}
	}()
}

func (g *Game) cancelAITurn() {
	if g.aiCancel != nil {
		g.aiCancel()
		g.aiCancel = nil
	}
	g.aiGen++
	g.aiThinking = false
	g.aiResultCh = nil
	g.pendingAIMove = nil
}

func (g *Game) pollAIResult() {
	if !g.aiThinking {
		return
	}

	if g.pendingAIMove == nil && g.aiResultCh != nil {
		select {
		case res := <-g.aiResultCh:
			if res.gen != g.aiGen {
				return
			}
			g.pendingAIMove = &res
		default:
			return
		}
	}

	if g.pendingAIMove == nil {
		return
	}

	// 弹窗打开期间暂缓落子，保留已算好的结果，待“返回对局”时直接生效
	if g.showSetup {
		return
	}

	// 保持轻微自然停顿，避免电脑瞬间落子导致视线跟丢
	if time.Since(g.aiStartedAt) < aiMinThinkDelay {
		return
	}

	res := *g.pendingAIMove
	if g.aiCancel != nil {
		g.aiCancel()
		g.aiCancel = nil
	}
	g.aiThinking = false
	g.aiResultCh = nil
	g.pendingAIMove = nil

	if res.err != nil {
		if res.err != context.Canceled {
			g.aiFailed = true
			g.setNotice("电脑思考异常: "+res.err.Error(), true)
		}
		return
	}
	if g.mode != modePvE || g.engine.Status().IsOver() || g.engine.Turn() == g.humanSide {
		return
	}

	moveRes, err := g.engine.ApplyMove(res.move)
	if err != nil {
		g.aiFailed = true
		g.setNotice("电脑落子异常: "+err.Error(), true)
		return
	}
	g.clearSelection()
	g.setNotice(g.formatMoveNotice(moveRes), false)
}

func (g *Game) clearSelection() {
	g.selected = nil
	g.legalTargets = nil
}

func (g *Game) setNotice(msg string, isErr bool) {
	g.notice = msg
	g.noticeIsErr = isErr
}

func (g *Game) restoreIdleNotice(snap *core.Snapshot) {
	if snap.LastMove != nil {
		role := snap.LastMove.Piece.Side.String()
		if g.mode == modePvE {
			if snap.LastMove.Piece.Side == g.humanSide {
				role = "你 · " + role
			} else {
				role = "电脑 · " + role
			}
		}
		msg := fmt.Sprintf("上一步：%s %s", role, snap.LastMove.Notation)
		if !snap.LastMove.Captured.IsEmpty() {
			msg += fmt.Sprintf("（吃%s）", snap.LastMove.Captured.Name())
		}
		if snap.InCheck {
			msg += " · 将军！"
		}
		g.setNotice(msg, false)
		return
	}
	if g.mode == modePvE {
		g.setNotice(fmt.Sprintf("人机对弈（%s）：轮到%s走棋", g.difficulty, snap.Turn), false)
	} else {
		g.setNotice(fmt.Sprintf("双人同屏对弈：轮到%s走棋", snap.Turn), false)
	}
}

func (g *Game) handleUndo() {
	snap := g.engine.Snapshot()
	if !g.canUndo(&snap) {
		g.setNotice(core.ErrNothingToUndo.Error(), true)
		return
	}

	g.cancelAITurn()
	g.aiFailed = false

	rec, err := g.engine.Undo()
	if err != nil {
		g.setNotice(err.Error(), true)
		return
	}

	// 人机模式下若撤销 1 步后轮到电脑，则再撤销 1 步直接回到玩家回合
	if g.mode == modePvE && g.engine.Turn() != g.humanSide && len(g.engine.History()) > 0 {
		if prevRec, err2 := g.engine.Undo(); err2 == nil {
			rec = prevRec
		}
	}

	g.clearSelection()
	g.setNotice(fmt.Sprintf("已悔棋，撤回 %s %s", rec.Piece.Side, rec.Notation), false)
}

func (g *Game) handleFlip() {
	g.flipped = !g.flipped
	if g.flipped {
		g.setNotice("视角已切换：黑方在下", false)
	} else {
		g.setNotice("视角已切换：红方在下", false)
	}
}

func (g *Game) handleResign() {
	g.cancelAITurn()
	side := g.engine.Turn()
	if g.mode == modePvE {
		side = g.humanSide
	}
	if err := g.engine.Resign(side); err != nil {
		g.setNotice(err.Error(), true)
		return
	}
	g.clearSelection()
	if g.mode == modePvE {
		g.setNotice("你已认输，电脑获胜", false)
	} else {
		g.setNotice(fmt.Sprintf("%s认输，%s获胜", side, side.Opponent()), false)
	}
}

func (g *Game) formatMoveNotice(res core.MoveResult) string {
	mover := res.Record.Piece.Side
	role := mover.String()
	if g.mode == modePvE {
		if mover == g.humanSide {
			role = "你 · " + mover.String()
		} else {
			role = "电脑 · " + mover.String()
		}
	}

	msg := fmt.Sprintf("%s %s", role, res.Record.Notation)
	if !res.Record.Captured.IsEmpty() {
		msg += fmt.Sprintf("（吃%s）", res.Record.Captured.Name())
	}
	if res.Status.IsOver() {
		if res.Status == core.StatusDraw {
			return fmt.Sprintf("%s · 和棋（%s）", msg, res.EndReason)
		}
		if g.mode == modePvE {
			if res.Status.Winner() == g.humanSide {
				return fmt.Sprintf("%s · 你赢了（%s）", msg, res.EndReason)
			}
			return fmt.Sprintf("%s · 电脑获胜（%s）", msg, res.EndReason)
		}
		return fmt.Sprintf("%s · %s（%s）", msg, res.Status, res.EndReason)
	}
	if res.InCheck {
		return msg + " · 将军！"
	}
	return msg
}

func (g *Game) Draw(screen *ebiten.Image) {
	snap := g.engine.Snapshot()
	mx, my := ebiten.CursorPosition()

	g.drawHeader(screen, &snap)
	g.drawBoard(screen, &snap)
	g.drawFooter(screen, mx, my)

	if g.showSetup {
		g.drawSetupOverlay(screen, mx, my)
	} else if snap.Status.IsOver() {
		g.drawGameOverOverlay(screen, &snap, mx, my)
	}
}

func (g *Game) drawHeader(screen *ebiten.Image, snap *core.Snapshot) {
	vector.DrawFilledRect(screen, 0, 0, ScreenWidth, headerHeight, colorHeaderBg, false)

	indicatorClr := colorRedAccent
	statusText := "请选择对局阵营"

	if !g.showSetup || g.hasStartedGame {
		if snap.Status.IsOver() {
			switch snap.Status {
			case core.StatusRedWin:
				indicatorClr = colorRedAccent
				if g.mode == modePvE {
					if g.humanSide == core.Red {
						statusText = fmt.Sprintf("你赢了（%s）", snap.EndReason)
					} else {
						statusText = fmt.Sprintf("电脑胜（%s）", snap.EndReason)
					}
				} else {
					statusText = fmt.Sprintf("红方胜（%s）", snap.EndReason)
				}
			case core.StatusBlackWin:
				indicatorClr = colorBlackAccent
				if g.mode == modePvE {
					if g.humanSide == core.Black {
						statusText = fmt.Sprintf("你赢了（%s）", snap.EndReason)
					} else {
						statusText = fmt.Sprintf("电脑胜（%s）", snap.EndReason)
					}
				} else {
					statusText = fmt.Sprintf("黑方胜（%s）", snap.EndReason)
				}
			case core.StatusDraw:
				indicatorClr = colorLastMove
				statusText = fmt.Sprintf("和棋（%s）", snap.EndReason)
			}
		} else {
			if snap.Turn == core.Black {
				indicatorClr = colorBlackAccent
			}
			if g.mode == modePvE {
				if snap.Turn == g.humanSide {
					statusText = fmt.Sprintf("%s走棋（你）", snap.Turn)
				} else if g.aiFailed {
					statusText = "电脑落子异常"
				} else {
					dots := "."
					if !g.aiStartedAt.IsZero() {
						dots = strings.Repeat(".", int(time.Since(g.aiStartedAt).Milliseconds()/350)%3+1)
					}
					statusText = fmt.Sprintf("电脑思考中%s", dots)
				}
			} else {
				statusText = fmt.Sprintf("%s走棋", snap.Turn)
			}
		}
	}

	vector.DrawFilledCircle(screen, 26, headerHeight/2, 9, indicatorClr, true)
	vector.StrokeCircle(screen, 26, headerHeight/2, 9, 1.5, colorTextLight, true)
	drawTextAligned(screen, statusText, g.assets.fontMedium, 44, headerHeight/2, colorTextLight, text.AlignStart, text.AlignCenter)

	// 将军高亮徽章
	if !g.showSetup && !snap.Status.IsOver() && snap.InCheck {
		badgeX := float32(ScreenWidth/2 - 36)
		badgeY := float32(10)
		vector.DrawFilledRect(screen, badgeX, badgeY, 72, 28, colorCheckBadge, false)
		drawTextAligned(screen, "将军！", g.assets.fontSmall, ScreenWidth/2, headerHeight/2, colorTextLight, text.AlignCenter, text.AlignCenter)
	}

	// 右侧模式与回合信息
	rightInfo := fmt.Sprintf("第 %d 回合", snap.FullMoveCount)
	if g.hasStartedGame {
		if g.mode == modePvE {
			rightInfo = fmt.Sprintf("人机·%s  第 %d 回合", g.difficulty, snap.FullMoveCount)
		} else {
			rightInfo = fmt.Sprintf("双人  第 %d 回合", snap.FullMoveCount)
		}
	}
	drawTextAligned(screen, rightInfo, g.assets.fontSmall, ScreenWidth-18, headerHeight/2, colorTextLight, text.AlignEnd, text.AlignCenter)
}

func (g *Game) drawBoard(screen *ebiten.Image, snap *core.Snapshot) {
	vector.DrawFilledRect(screen, 0, headerHeight, ScreenWidth, boardAreaHeight, colorBoardBg, false)
	op := &ebiten.DrawImageOptions{}
	op.GeoM.Translate(0, headerHeight)
	screen.DrawImage(g.assets.board, op)

	// 上一步起点/终点标记
	if snap.LastMove != nil {
		fx, fy := coordToScreenCenter(snap.LastMove.Move.From, g.flipped)
		tx, ty := coordToScreenCenter(snap.LastMove.Move.To, g.flipped)
		drawCornerBrackets(screen, fx, fy, 26, 9, 2.5, colorLastMove)
		drawCornerBrackets(screen, tx, ty, 28, 10, 3, colorLastMove)
	}

	// 若当前方被将军，在己方将/帅外围绘制红色警示圈
	if snap.InCheck {
		if genPos, ok := snap.Board.FindGeneral(snap.Turn); ok {
			gx, gy := coordToScreenCenter(genPos, g.flipped)
			vector.StrokeCircle(screen, float32(gx), float32(gy), 29, 3.5, colorCheckWarning, true)
		}
	}

	// 直接根据核心层棋盘状态绘制全部存活棋子
	for y := 0; y < core.BoardRows; y++ {
		for x := 0; x < core.BoardCols; x++ {
			piece := snap.Board[y][x]
			if piece.IsEmpty() {
				continue
			}
			asset := g.assets.pieces[piece]
			if asset == nil {
				continue
			}
			cx, cy := coordToScreenCenter(core.Coord{X: x, Y: y}, g.flipped)

			pOp := &ebiten.DrawImageOptions{}
			pOp.GeoM.Translate(float64(cx-asset.w/2), float64(cy-asset.h/2))
			screen.DrawImage(asset.img, pOp)
		}
	}

	// 选中棋子高亮框 + 合法落点提示
	if g.selected != nil {
		sx, sy := coordToScreenCenter(*g.selected, g.flipped)
		vector.StrokeCircle(screen, float32(sx), float32(sy), 28, 3, colorSelected, true)
		drawCornerBrackets(screen, sx, sy, 30, 10, 2.5, colorSelected)

		for _, target := range g.legalTargets {
			tx, ty := coordToScreenCenter(target, g.flipped)
			if snap.Board.At(target).IsEmpty() {
				vector.DrawFilledCircle(screen, float32(tx), float32(ty), 8, colorLegalDot, true)
			} else {
				vector.StrokeCircle(screen, float32(tx), float32(ty), 28, 3.5, colorCaptureRing, true)
			}
		}
	}
}

func (g *Game) drawFooter(screen *ebiten.Image, mx, my int) {
	footerTop := float32(headerHeight + boardAreaHeight)
	vector.DrawFilledRect(screen, 0, footerTop, ScreenWidth, footerHeight, colorFooterBg, false)
	vector.StrokeLine(screen, 0, footerTop, ScreenWidth, footerTop, 1.5, colorDivider, false)

	noticeClr := colorTextDark
	if g.noticeIsErr {
		noticeClr = colorRedAccent
	}
	drawTextAligned(screen, g.notice, g.assets.fontSmall, ScreenWidth/2, float64(footerTop)+20, noticeClr, text.AlignCenter, text.AlignCenter)

	for _, btn := range []*uiButton{g.btnUndo, g.btnFlip, g.btnResign, g.btnReset} {
		btn.Draw(screen, g.assets.fontSmall, !g.showSetup && btn.Contains(mx, my))
	}
}

func (g *Game) drawSetupOverlay(screen *ebiten.Image, mx, my int) {
	vector.DrawFilledRect(screen, 0, headerHeight, ScreenWidth, boardAreaHeight, colorOverlayMask, false)

	cardW := float32(376)
	cardH := float32(316)
	cardX := (float32(ScreenWidth) - cardW) / 2
	cardY := float32(headerHeight) + (float32(boardAreaHeight)-cardH)/2

	vector.DrawFilledRect(screen, cardX, cardY, cardW, cardH, colorOverlayCardBg, false)
	vector.StrokeRect(screen, cardX, cardY, cardW, cardH, 3, colorOverlayBorder, false)

	cx := float64(ScreenWidth) / 2
	drawTextAligned(screen, "中国象棋", g.assets.fontLarge, cx, float64(cardY)+42, colorTextDark, text.AlignCenter, text.AlignCenter)
	drawTextAligned(screen, "选择电脑难度并执子开局", g.assets.fontSmall, cx, float64(cardY)+82, colorTextMuted, text.AlignCenter, text.AlignCenter)

	// 难度选择按钮
	for _, btn := range []*uiButton{g.btnDiffEasy, g.btnDiffNormal, g.btnDiffHard} {
		btn.Draw(screen, g.assets.fontSmall, btn.Contains(mx, my))
	}

	// 执红 / 执黑主按钮
	g.btnPickRed.Draw(screen, g.assets.fontMedium, g.btnPickRed.Contains(mx, my))
	g.btnPickBlack.Draw(screen, g.assets.fontMedium, g.btnPickBlack.Contains(mx, my))

	// 双人同屏 / 返回对局
	g.btnPickPvP.Draw(screen, g.assets.fontSmall, g.btnPickPvP.Contains(mx, my))
	if g.btnSetupBack.enabled {
		g.btnSetupBack.Draw(screen, g.assets.fontSmall, g.btnSetupBack.Contains(mx, my))
	}
}

func (g *Game) drawGameOverOverlay(screen *ebiten.Image, snap *core.Snapshot, mx, my int) {
	vector.DrawFilledRect(screen, 0, headerHeight, ScreenWidth, boardAreaHeight, colorOverlayMask, false)

	cardW := float32(356)
	cardH := float32(188)
	cardX := (float32(ScreenWidth) - cardW) / 2
	cardY := float32(headerHeight) + (float32(boardAreaHeight)-cardH)/2

	vector.DrawFilledRect(screen, cardX, cardY, cardW, cardH, colorOverlayCardBg, false)
	vector.StrokeRect(screen, cardX, cardY, cardW, cardH, 3, colorOverlayBorder, false)

	title := "对局结束"
	titleClr := colorTextDark
	switch snap.Status {
	case core.StatusRedWin:
		titleClr = colorRedAccent
		if g.mode == modePvE {
			if g.humanSide == core.Red {
				title = "你赢了！"
			} else {
				title = "电脑获胜"
			}
		} else {
			title = "红方获胜"
		}
	case core.StatusBlackWin:
		titleClr = colorBlackAccent
		if g.mode == modePvE {
			if g.humanSide == core.Black {
				title = "你赢了！"
			} else {
				title = "电脑获胜"
			}
		} else {
			title = "黑方获胜"
		}
	case core.StatusDraw:
		title = "双方和棋"
		titleClr = colorLastMove
	}

	cx := float64(ScreenWidth) / 2
	drawTextAligned(screen, title, g.assets.fontLarge, cx, float64(cardY)+46, titleClr, text.AlignCenter, text.AlignCenter)
	drawTextAligned(screen, snap.EndReason.String(), g.assets.fontMedium, cx, float64(cardY)+88, colorTextMuted, text.AlignCenter, text.AlignCenter)

	g.btnOverlayAgain.Draw(screen, g.assets.fontSmall, g.btnOverlayAgain.Contains(mx, my))
	g.btnOverlaySetup.Draw(screen, g.assets.fontSmall, g.btnOverlaySetup.Contains(mx, my))
	g.btnOverlayUndo.Draw(screen, g.assets.fontSmall, g.btnOverlayUndo.Contains(mx, my))
}

// coordToScreenCenter 将核心层逻辑坐标映射为棋盘交叉点的屏幕中心像素坐标。
func coordToScreenCenter(c core.Coord, flipped bool) (px, py int) {
	col := c.X
	row := (core.BoardRows - 1) - c.Y
	if flipped {
		col = (core.BoardCols - 1) - c.X
		row = c.Y
	}
	return boardOriginX + col*gridSize, boardOriginY + row*gridSize
}

// screenToNearestCoord 将棋盘区域内的屏幕坐标映射为最近的逻辑交叉点（包含外缘半格点击容差）。
func screenToNearestCoord(mx, my int, flipped bool) (core.Coord, bool) {
	minX := boardOriginX - gridSize/2
	maxX := boardOriginX + (core.BoardCols-1)*gridSize + gridSize/2
	minY := boardOriginY - gridSize/2
	maxY := boardOriginY + (core.BoardRows-1)*gridSize + gridSize/2

	if mx < minX || mx >= maxX || my < minY || my >= maxY {
		return core.Coord{}, false
	}

	col := (mx - minX) / gridSize
	row := (my - minY) / gridSize
	if col < 0 || col >= core.BoardCols || row < 0 || row >= core.BoardRows {
		return core.Coord{}, false
	}

	if flipped {
		return core.Coord{X: (core.BoardCols - 1) - col, Y: row}, true
	}
	return core.Coord{X: col, Y: (core.BoardRows - 1) - row}, true
}

// hitBoard 结合棋盘半格容差与棋子真实 Alpha 掩码判定点击命中的逻辑坐标。
func (g *Game) hitBoard(mx, my int, board *core.Board) (core.Coord, bool) {
	coord, ok := screenToNearestCoord(mx, my, g.flipped)
	if !ok {
		return core.Coord{}, false
	}

	cx, cy := coordToScreenCenter(coord, g.flipped)
	piece := board.At(coord)
	if !piece.IsEmpty() && g.assets != nil {
		if asset := g.assets.pieces[piece]; asset != nil {
			if asset.HitTest(mx-(cx-asset.w/2), my-(cy-asset.h/2)) {
				return coord, true
			}
			return core.Coord{}, false
		}
	}

	dx := mx - cx
	dy := my - cy
	if dx*dx+dy*dy <= emptyHitDist*emptyHitDist {
		return coord, true
	}
	return core.Coord{}, false
}
