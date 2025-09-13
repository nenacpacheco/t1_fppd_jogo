package main

import (
	"math/rand"
	"time"
)

// Funções auxiliares
func abs(x int) int {
	if x < 0 {
		return -x
	}
	return x
}
func sign(x int) int {
	if x < 0 {
		return -1
	} else if x > 0 {
		return 1
	}
	return 0
}

// ---------- Patrolling Enemy ----------
func StartPatrollingEnemy(id string, waypoints [][2]int, cmdChan chan<- MapCmd, stop <-chan struct{}) {
	notify := make(chan ElementNotification, 4)
	cmdChan <- MapCmd{Kind: CmdRegisterElement, ElemID: id, NotifyChan: notify}
	cmdChan <- MapCmd{Kind: CmdSetCell, PosX: waypoints[0][0], PosY: waypoints[0][1], Elem: Inimigo}

	go func() {
		cur := 0
		mode := "patrol"
		ticker := time.NewTicker(700 * time.Millisecond)
		defer ticker.Stop()

		x, y := waypoints[0][0], waypoints[0][1]

		for {
			select {
			case <-stop:
				return
			case notif := <-notify:
				if notif.Type == "player_moved" {
					p := notif.Data.(struct{ X, Y int })
					if abs(x-p.X)+abs(y-p.Y) < 6 {
						mode = "pursue"
					}
				}
			case <-ticker.C:
				if mode == "patrol" {
					next := (cur + 1) % len(waypoints)
					dx := sign(waypoints[next][0] - x)
					dy := sign(waypoints[next][1] - y)
					cmdChan <- MapCmd{Kind: CmdRequestMove, FromX: x, FromY: y, DX: dx, DY: dy}
					x, y = x+dx, y+dy
					if x == waypoints[next][0] && y == waypoints[next][1] {
						cur = next
					}
				} else {
					resp := make(chan interface{})
					cmdChan <- MapCmd{Kind: CmdQueryPlayerPos, Resp: resp}
					val := (<-resp).(struct{ X, Y int })
					dx, dy := sign(val.X-x), sign(val.Y-y)
					if dx == 0 && dy == 0 {
						mode = "patrol"
					} else {
						cmdChan <- MapCmd{Kind: CmdRequestMove, FromX: x, FromY: y, DX: dx, DY: dy}
						x, y = x+dx, y+dy
					}
				}
			}
		}
	}()
}

// ---------- Wanderer ----------
func StartWanderer(id string, startX, startY int, cmdChan chan<- MapCmd, stop <-chan struct{}) {
	notify := make(chan ElementNotification, 2)
	cmdChan <- MapCmd{Kind: CmdRegisterElement, ElemID: id, NotifyChan: notify}
	cmdChan <- MapCmd{Kind: CmdSetCell, PosX: startX, PosY: startY, Elem: Elemento{'W', CorVerde, CorPadrao, true}}

	go func() {
		x, y := startX, startY
		visible := true
		tmove := time.NewTicker(900 * time.Millisecond)
		toggle := time.NewTicker(3 * time.Second)
		defer tmove.Stop()
		defer toggle.Stop()

		for {
			select {
			case <-stop:
				return
			case <-notify:
				visible = true
				cmdChan <- MapCmd{Kind: CmdSetCell, PosX: x, PosY: y, Elem: Elemento{'W', CorVerde, CorPadrao, true}}
			case <-toggle.C:
				visible = !visible
				if visible {
					cmdChan <- MapCmd{Kind: CmdSetCell, PosX: x, PosY: y, Elem: Elemento{'W', CorVerde, CorPadrao, true}}
				} else {
					cmdChan <- MapCmd{Kind: CmdSetCell, PosX: x, PosY: y, Elem: Vazio}
				}
			case <-tmove.C:
				if !visible {
					continue
				}
				dx := rand.Intn(3) - 1
				dy := rand.Intn(3) - 1
				if dx == 0 && dy == 0 {
					continue
				}
				cmdChan <- MapCmd{Kind: CmdRequestMove, FromX: x, FromY: y, DX: dx, DY: dy}
				x, y = x+dx, y+dy
			}
		}
	}()
}

// ---------- Timed Item Spawner ----------
func StartTimedItemSpawner(id string, posX, posY int, cmdChan chan<- MapCmd, spawnSignal <-chan struct{}, stop <-chan struct{}) {
	notify := make(chan ElementNotification, 2)
	cmdChan <- MapCmd{Kind: CmdRegisterElement, ElemID: id, NotifyChan: notify}

	go func() {
		for {
			select {
			case <-stop:
				return
			case <-spawnSignal:
				item := Elemento{'+', CorVerde, CorPadrao, false}
				cmdChan <- MapCmd{Kind: CmdSetCell, PosX: posX, PosY: posY, Elem: item}
				select {
				case <-time.After(7 * time.Second):
					cmdChan <- MapCmd{Kind: CmdSetCell, PosX: posX, PosY: posY, Elem: Vazio}
				case notif := <-notify:
					if notif.Type == "picked" {
						cmdChan <- MapCmd{Kind: CmdSetCell, PosX: posX, PosY: posY, Elem: Vazio}
					}
				}
			}
		}
	}()
}
