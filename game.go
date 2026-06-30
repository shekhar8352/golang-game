package main

import (
	"fmt"
	"strings"
)

type GameRules struct {
	maxTurns          int
	allowCriticalHits bool
	allowDodges       bool
	allowAbilities    bool
	allowStatusEffects bool
}

type Game struct {
	player1    *Player
	player2    *Player
	rules      GameRules
	turnNumber int
	combatLog  []string
}

func NewGame(player1, player2 *Player) *Game {
	return &Game{
		player1: player1,
		player2: player2,
		rules: GameRules{
			maxTurns:          100,
			allowCriticalHits: true,
			allowDodges:       true,
			allowAbilities:    true,
			allowStatusEffects: true,
		},
		turnNumber: 0,
		combatLog:  []string{},
	}
}

func (g *Game) ValidateGame() error {
	if g.player1 == nil {
		return fmt.Errorf("player1 cannot be nil")
	}
	if g.player2 == nil {
		return fmt.Errorf("player2 cannot be nil")
	}
	if err := g.player1.Validate(); err != nil {
		return fmt.Errorf("player1 validation failed: %w", err)
	}
	if err := g.player2.Validate(); err != nil {
		return fmt.Errorf("player2 validation failed: %w", err)
	}
	return nil
}

func (g *Game) displayGameHeader() {
	fmt.Println("\n" + strings.Repeat("═", 70))
	fmt.Println("╔════════════════════════════════════════════════════════════════════╗")
	fmt.Println("║              ⚔️  MAGICAL ARENA COMBAT SYSTEM ⚔️                    ║")
	fmt.Println("╚════════════════════════════════════════════════════════════════════╝")
	fmt.Println(strings.Repeat("═", 70))
}

func (g *Game) displayRules() {
	fmt.Println("\n📜 GAME RULES:")
	fmt.Println("━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━")
	fmt.Println("1. The player with lower health attacks first each turn")
	fmt.Println("2. Each attack involves rolling a 6-sided die")
	fmt.Println("3. Attack Damage = (Attack × Attack Roll) × Ability Multiplier")
	fmt.Println("4. Defense Value = Strength × Defense Roll")
	fmt.Println("5. Final Damage = Attack Damage - Defense Value (minimum 0)")
	fmt.Printf("6. Critical Hit Chance: %.0f%% (deals 1.5× damage)\n", g.player1.critChance*100)
	fmt.Printf("7. Dodge Chance: %.0f%% (completely avoid damage)\n", g.player1.dodgeChance*100)
	fmt.Println("8. Special abilities cost stamina and have cooldowns")
	fmt.Println("9. Status effects can apply damage over time or modify stats")
	fmt.Println("10. Game ends when one player's health reaches 0")
	fmt.Println("━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━")
}

func (g *Game) start() {
	g.displayGameHeader()
	
	if err := g.ValidateGame(); err != nil {
		fmt.Printf("❌ Game validation failed: %v\n", err)
		return
	}

	g.displayRules()
	
	fmt.Println("\n🎮 INITIAL PLAYER STATS:")
	fmt.Println(strings.Repeat("─", 70))
	g.player1.DisplayStats()
	g.player2.DisplayStats()
	
	fmt.Println("\n🎲 STARTING COMBAT...")
	fmt.Println(strings.Repeat("═", 70))
	
	g.combatLoop()
	
	g.displayGameResult()
}

func (g *Game) combatLoop() {
	for !g.player1.isDead() && !g.player2.isDead() {
		g.turnNumber++
		
		if g.turnNumber > g.rules.maxTurns {
			fmt.Printf("\n⏱️  Maximum turns (%d) reached! Game ends in a draw.\n", g.rules.maxTurns)
			return
		}
		
		fmt.Printf("\n\n╔════════════════ TURN %d ════════════════╗\n", g.turnNumber)
		
		var attacker, defender *Player
		if g.player1.health <= g.player2.health {
			attacker = g.player1
			defender = g.player2
		} else {
			attacker = g.player2
			defender = g.player1
		}
		
		attacker.applyStatusEffects()
		if attacker.isDead() {
			fmt.Printf("\n💀 %s died from status effects!\n", attacker.name)
			break
		}
		
		attacker.attackPlayer(defender)
		if defender.isDead() {
			break
		}
		
		defender.applyStatusEffects()
		if defender.isDead() {
			fmt.Printf("\n💀 %s died from status effects!\n", defender.name)
			break
		}
		
		defender.attackPlayer(attacker)
		
		if g.turnNumber%5 == 0 {
			g.displayMidGameStatus()
		}
	}
}

func (g *Game) displayMidGameStatus() {
	fmt.Println("\n" + strings.Repeat("─", 70))
	fmt.Println("📊 CURRENT STATUS:")
	fmt.Printf("  %s: ❤️  %d/%d HP | ⚡ %d/%d Stamina\n", 
		g.player1.name, g.player1.health, g.player1.maxHealth, g.player1.stamina, g.player1.maxStamina)
	fmt.Printf("  %s: ❤️  %d/%d HP | ⚡ %d/%d Stamina\n", 
		g.player2.name, g.player2.health, g.player2.maxHealth, g.player2.stamina, g.player2.maxStamina)
	fmt.Println(strings.Repeat("─", 70))
}

func (g *Game) displayGameResult() {
	fmt.Println("\n\n" + strings.Repeat("═", 70))
	fmt.Println("╔════════════════════════════════════════════════════════════════════╗")
	fmt.Println("║                         🏆 GAME OVER 🏆                            ║")
	fmt.Println("╚════════════════════════════════════════════════════════════════════╝")
	fmt.Println(strings.Repeat("═", 70))
	
	var winner, loser *Player
	if g.player1.isDead() {
		winner = g.player2
		loser = g.player1
	} else {
		winner = g.player1
		loser = g.player2
	}
	
	fmt.Printf("\n🎉 WINNER: %s 🎉\n", winner.name)
	fmt.Printf("💀 DEFEATED: %s\n\n", loser.name)
	
	fmt.Println("📊 FINAL STATISTICS:")
	fmt.Println(strings.Repeat("─", 70))
	fmt.Printf("Total Turns: %d\n", g.turnNumber)
	fmt.Printf("\n%s (Winner):\n", winner.name)
	fmt.Printf("  ❤️  Remaining Health: %d/%d\n", winner.health, winner.maxHealth)
	fmt.Printf("  ⚡ Remaining Stamina: %d/%d\n", winner.stamina, winner.maxStamina)
	fmt.Printf("  🎯 Turns Survived: %d\n", winner.turnCount)
	
	fmt.Printf("\n%s (Defeated):\n", loser.name)
	fmt.Printf("  💀 Final Health: %d\n", loser.health)
	fmt.Printf("  🎯 Turns Survived: %d\n", loser.turnCount)
	
	fmt.Println(strings.Repeat("═", 70))
}
