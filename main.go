package main

import (
	"log"
	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/vector"
	"github.com/hajimehoshi/ebiten/v2/text/v2"
	"golang.org/x/image/font/basicfont"
	"fmt"
	"image/color"

)

const (
	screenWidth = 1080
	screenHeigth = 700
	ballSpeed = 5
	paddleSpeed = 6
)

type Object struct {
	X, Y, W, H int
}

type Paddle struct {
	Object
}

type Ball struct {
	Object
	dxdt int
	dydt int
}

type Game struct {
	paddle Paddle
	ball Ball
	score int
	highScore int
}

func main(){
	ebiten.SetWindowTitle("First Pong Game")
	ebiten.SetWindowSize(screenWidth, screenHeigth)
	paddle := Paddle{
		Object: Object{
			X : screenWidth-15,
			Y : 400,
			W: 15,
			H: 150,
		},
	}
	ball := Ball{
		Object: Object{
			X: 300,
			Y: 200,
			W: 15,
			H: 15,
		},
		dxdt: ballSpeed,
		dydt: ballSpeed,
	}

	g := &Game{
		paddle: paddle,
		ball: ball,
	}

	err := ebiten.RunGame(g)
	if err != nil {
		log.Fatal(err)
	}

}

func (g *Game) Layout(outsideWidth, outsideHeight int)(int, int){
	return screenWidth, screenHeigth
}

func (g *Game) Draw(screen *ebiten.Image){
	vector.FillRect(screen, float32(g.paddle.X), float32(g.paddle.Y), float32(g.paddle.W), float32(g.paddle.H), color.White, false,)
	vector.FillRect(screen, float32(g.ball.X), float32(g.ball.Y), float32(g.ball.W), float32(g.ball.H), color.White, false,)

	optsScore := &text.DrawOptions{}
	optsScore.GeoM.Translate(10, 10)
	optsScore.ColorScale.Scale(1,1,1,1)
	scoreStr := "Score: " + fmt.Sprint(g.score)
	text.Draw(screen, scoreStr, text.NewGoXFace(basicfont.Face7x13),optsScore)

	optsHscore := &text.DrawOptions{}
	optsHscore.GeoM.Translate(10,30)
	optsHscore.ColorScale.Scale(1,1,1,1)
	highscoreStr := "High Score: " + fmt.Sprint(g.score)
	text.Draw(screen, highscoreStr, text.NewGoXFace(basicfont.Face7x13), optsHscore,)
}

func (g *Game) Update() error{
	g.paddle.MoveOnKeyPressed()
	g.ball.Move()
	g.Collision()
	g.CollisionWithPaddle()
	return nil
}

func (p *Paddle) MoveOnKeyPressed(){
	if ebiten.IsKeyPressed(ebiten.KeyArrowDown){
		p.Y += paddleSpeed
	}
	if ebiten.IsKeyPressed(ebiten.KeyArrowUp){
		p.Y -= paddleSpeed
	}
}

func (b *Ball) Move(){
	b.X += b.dxdt
	b.Y += b.dydt
}

func (g *Game) Reset(){
	g.ball.X = 0 
	g.ball.Y = 0 
	g.score = 0
}

func (g *Game) Collision(){
	if g.ball.X > screenWidth{
		g.Reset()
	} else if g.ball.X <= 0 {
		g.ball.dxdt = ballSpeed
	} else if g.ball.Y <= 0 {
		g.ball.dydt = ballSpeed
	} else if g.ball.Y >= screenHeigth {
		g.ball.dydt = -ballSpeed
	}
}

func (g *Game) CollisionWithPaddle(){
	if g.ball.X >= g.paddle.X && g.ball.Y >= g.paddle.Y && g.ball.Y <= g.paddle.Y + g.paddle.H {
		g.ball.dxdt = -g.ball.dxdt
		g.score++
		if g.score >g.highScore{
			g.highScore = g.score
		}
	}
}