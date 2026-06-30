package main

import (
	"fmt"
	"math/rand"
	"time"
)

func main() {
	rand.Seed(time.Now().UnixNano())

	fmt.Println("\n🎮 Welcome to the Magical Arena!")
	fmt.Println("━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━")

	player1 := NewPlayer("Player 1", 50, 5, 10)
	player2 := NewPlayer("Player 2", 100, 10, 5)

	game := NewGame(player1, player2)
	game.start()

	fmt.Println("\nThank you for playing Magical Arena!")
}
