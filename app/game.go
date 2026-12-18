package app

import (
	"fmt"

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
)

// Game 是应用层 UI 控制器，完全以 core.Game 为唯一数据源驱动渲染。
type Game struct {
	engine *core.Game
	assets *Assets

	flipped      bool
	selected     *core.Coord
	legalTargets []core.Coord
	notice       string
	noticeIsErr  bool

	btnUndo   *uiButton
	btnFlip   *uiButton
	btnResign *uiButton
	btnReset  *uiButton

	btnOverlayAgain *uiButton
	btnOverlayUndo  *uiButton
}

// NewGame 创建并初始化象棋应用实例。
func NewGame() (*Game, error) {
	res, err := LoadAssets()
	if err != nil {
		return nil, err
	}

	g := &Game{
		engine: core.NewGame(),
		assets: res,
		notice: "红方先行，点击己方棋子开始对弈",
	}
	g.initButtons()
	return g, nil
}

func (g *Game) initButtons() {
	btnW := 112
	btnH := 34
	gap := 20
	totalW := 4*btnW + 3*gap
	startX := (ScreenWidth - totalW) / 2
	btnY := headerHeight + boardAreaHeight + 42

	g.btnUndo = &uiButton{x: startX, y: btnY, w: btnW, h: btnH, label: "悔棋 (Z)", enabled: false}
	g.btnFlip = &uiButton{x: startX + (btnW + gap), y: btnY, w: btnW, h: btnH, label: "翻转 (F)", enabled: true}
	g.btnResign = &uiButton{x: startX + 2*(btnW+gap), y: btnY, w: btnW, h: btnH, label: "认输", enabled: true}
	g.btnReset = &uiButton{x: startX + 3*(btnW+gap), y: btnY, w: btnW, h: btnH, label: "新局 (R)", enabled: true}

	// 终局弹窗按钮
	cardCenterX := ScreenWidth / 2
	overlayBtnY := headerHeight + boardAreaHeight/2 + 34
	g.btnOverlayAgain = &uiButton{x: cardCenterX - 118, y: overlayBtnY, w: 108, h: 38, label: "再来一局", enabled: true}
	g.btnOverlayUndo = &uiButton{x: cardCenterX + 10, y: overlayBtnY, w: 108, h: 38, label: "悔棋继续", enabled: true}
}

// Close 释放应用层资源（核心层无后台 goroutine，关闭安全且幂等）。
func (g *Game) Close() {}

func (g *Game) Layout(outsideWidth, outsideHeight int) (int, int) {
	return ScreenWidth, ScreenHeight
}

func (g *Game) Update() error {
	snap := g.engine.Snapshot()
	g.syncButtonStates(&snap)

	// 键盘快捷键
	if inpututil.IsKeyJustPressed(ebiten.KeyEscape) {
		g.clearSelection()
	}
	if inpututil.IsKeyJustPressed(ebiten.KeyZ) || inpututil.IsKeyJustPressed(ebiten.KeyBackspace) {
		g.handleUndo()
		return nil
	}
	if inpututil.IsKeyJustPressed(ebiten.KeyF) {
		g.handleFlip()
		return nil
	}
	if inpututil.IsKeyJustPressed(ebiten.KeyR) {
		g.handleReset()
		return nil
	}

	if !inpututil.IsMouseButtonJustPressed(ebiten.MouseButtonLeft) {
		return nil
	}
	mx, my := ebiten.CursorPosition()

	// 1. 底部功能栏按钮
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
		g.handleReset()
		return nil
	}

	// 2. 终局弹窗交互
	if snap.Status.IsOver() {
		switch {
		case g.btnOverlayAgain.Contains(mx, my):
			g.handleReset()
		case g.btnOverlayUndo.Contains(mx, my):
			g.handleUndo()
		}
		return nil
	}

	// 3. 棋盘落子交互
	coord, hit := g.hitBoard(mx, my, &snap.Board)
	if !hit {
		g.clearSelection()
		return nil
	}

	clickedPiece := snap.Board.At(coord)

	// 点到己方棋子：选中或切换选中
	if !clickedPiece.IsEmpty() && clickedPiece.Side == snap.Turn {
		if g.selected != nil && *g.selected == coord {
			g.clearSelection()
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

	// 已选中己方棋子，尝试移动到目标空位或吃子
	if g.selected != nil {
		res, err := g.engine.ApplyMove(core.Move{From: *g.selected, To: coord})
		if err != nil {
			g.setNotice(err.Error(), true)
			return nil
		}
		g.clearSelection()
		g.setNotice(formatMoveNotice(res), false)
	}

	return nil
}

func (g *Game) syncButtonStates(snap *core.Snapshot) {
	g.btnUndo.enabled = snap.MoveCount > 0
	g.btnResign.enabled = !snap.Status.IsOver()
	g.btnOverlayUndo.enabled = snap.MoveCount > 0
}

func (g *Game) clearSelection() {
	g.selected = nil
	g.legalTargets = nil
}

func (g *Game) setNotice(msg string, isErr bool) {
	g.notice = msg
	g.noticeIsErr = isErr
}

func (g *Game) handleUndo() {
	rec, err := g.engine.Undo()
	if err != nil {
		g.setNotice(err.Error(), true)
		return
	}
	g.clearSelection()
	g.setNotice(fmt.Sprintf("已悔棋：%s %s", rec.Piece.Side, rec.Notation), false)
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
	side := g.engine.Turn()
	if err := g.engine.Resign(side); err != nil {
		g.setNotice(err.Error(), true)
		return
	}
	g.clearSelection()
	g.setNotice(fmt.Sprintf("%s认输，%s获胜", side, side.Opponent()), false)
}

func (g *Game) handleReset() {
	g.engine.Reset()
	g.clearSelection()
	g.setNotice("新局开始，红方先行", false)
}

func formatMoveNotice(res core.MoveResult) string {
	mover := res.Record.Piece.Side
	msg := fmt.Sprintf("%s %s", mover, res.Record.Notation)
	if !res.Record.Captured.IsEmpty() {
		msg += fmt.Sprintf("（吃%s）", res.Record.Captured.Name())
	}
	if res.Status.IsOver() {
		if res.Status == core.StatusDraw {
			return fmt.Sprintf("%s · 和棋（%s）", msg, res.EndReason)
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

	if snap.Status.IsOver() {
		g.drawGameOverOverlay(screen, &snap, mx, my)
	}
}

func (g *Game) drawHeader(screen *ebiten.Image, snap *core.Snapshot) {
	vector.DrawFilledRect(screen, 0, 0, ScreenWidth, headerHeight, colorHeaderBg, false)

	// 左侧当前行棋方或胜负徽章
	indicatorClr := colorRedAccent
	statusText := "红方走棋"
	if snap.Status.IsOver() {
		switch snap.Status {
		case core.StatusRedWin:
			indicatorClr = colorRedAccent
			statusText = fmt.Sprintf("红方胜（%s）", snap.EndReason)
		case core.StatusBlackWin:
			indicatorClr = colorBlackAccent
			statusText = fmt.Sprintf("黑方胜（%s）", snap.EndReason)
		case core.StatusDraw:
			indicatorClr = colorLastMove
			statusText = fmt.Sprintf("和棋（%s）", snap.EndReason)
		}
	} else if snap.Turn == core.Black {
		indicatorClr = colorBlackAccent
		statusText = "黑方走棋"
	}

	vector.DrawFilledCircle(screen, 26, headerHeight/2, 9, indicatorClr, true)
	vector.StrokeCircle(screen, 26, headerHeight/2, 9, 1.5, colorTextLight, true)
	drawTextAligned(screen, statusText, g.assets.fontMedium, 44, headerHeight/2, colorTextLight, text.AlignStart, text.AlignCenter)

	// 将军高亮徽章
	if !snap.Status.IsOver() && snap.InCheck {
		badgeX := float32(ScreenWidth/2 - 36)
		badgeY := float32(10)
		vector.DrawFilledRect(screen, badgeX, badgeY, 72, 28, colorCheckBadge, false)
		drawTextAligned(screen, "将军！", g.assets.fontSmall, ScreenWidth/2, headerHeight/2, colorTextLight, text.AlignCenter, text.AlignCenter)
	}

	// 右侧回合数
	turnInfo := fmt.Sprintf("第 %d 回合", snap.FullMoveCount)
	drawTextAligned(screen, turnInfo, g.assets.fontSmall, ScreenWidth-18, headerHeight/2, colorTextLight, text.AlignEnd, text.AlignCenter)
}

func (g *Game) drawBoard(screen *ebiten.Image, snap *core.Snapshot) {
	// 木纹底色 + 棋盘网格图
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
			c := core.Coord{X: x, Y: y}
			cx, cy := coordToScreenCenter(c, g.flipped)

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

	// 状态/错误提示文字
	noticeClr := colorTextDark
	if g.noticeIsErr {
		noticeClr = colorRedAccent
	}
	drawTextAligned(screen, g.notice, g.assets.fontSmall, ScreenWidth/2, float64(footerTop)+20, noticeClr, text.AlignCenter, text.AlignCenter)

	// 底部操作按钮
	for _, btn := range []*uiButton{g.btnUndo, g.btnFlip, g.btnResign, g.btnReset} {
		btn.Draw(screen, g.assets.fontSmall, btn.Contains(mx, my))
	}
}

func (g *Game) drawGameOverOverlay(screen *ebiten.Image, snap *core.Snapshot, mx, my int) {
	// 半透明蒙层覆盖棋盘区域
	vector.DrawFilledRect(screen, 0, headerHeight, ScreenWidth, boardAreaHeight, colorOverlayMask, false)

	cardW := float32(316)
	cardH := float32(188)
	cardX := (float32(ScreenWidth) - cardW) / 2
	cardY := float32(headerHeight) + (float32(boardAreaHeight)-cardH)/2

	vector.DrawFilledRect(screen, cardX, cardY, cardW, cardH, colorOverlayCardBg, false)
	vector.StrokeRect(screen, cardX, cardY, cardW, cardH, 3, colorOverlayBorder, false)

	title := "对局结束"
	titleClr := colorTextDark
	switch snap.Status {
	case core.StatusRedWin:
		title = "红方获胜"
		titleClr = colorRedAccent
	case core.StatusBlackWin:
		title = "黑方获胜"
		titleClr = colorBlackAccent
	case core.StatusDraw:
		title = "双方和棋"
		titleClr = colorLastMove
	}

	cx := float64(ScreenWidth) / 2
	drawTextAligned(screen, title, g.assets.fontLarge, cx, float64(cardY)+46, titleClr, text.AlignCenter, text.AlignCenter)
	drawTextAligned(screen, snap.EndReason.String(), g.assets.fontMedium, cx, float64(cardY)+88, colorTextMuted, text.AlignCenter, text.AlignCenter)

	g.btnOverlayAgain.Draw(screen, g.assets.fontSmall, g.btnOverlayAgain.Contains(mx, my))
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
	if !piece.IsEmpty() {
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
