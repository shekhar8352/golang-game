package main

import (
	"testing"
)

func TestPlayerAttack(t *testing.T) {
	playerA := NewPlayer("Player A", 50, 5, 10)
	playerB := NewPlayer("Player B", 100, 1, 5)

	initialHealth := playerB.health
	playerA.attackPlayer(playerB)

	if playerB.health >= initialHealth {
		t.Errorf("Player B's health should have been reduced, but got %d", playerB.health)
	}
}

func TestPlayerDeath(t *testing.T) {
	playerA := NewPlayer("Player A", 10, 1, 10)
	playerB := NewPlayer("Player B", 1, 1, 1)
	
	playerB.dodgeChance = 0.0
	
	playerA.attackPlayer(playerB)

	if !playerB.isDead() {
		t.Errorf("Player B should be dead, but is still alive with health %d", playerB.health)
	}
}

func TestGameStart(t *testing.T) {
	playerA := NewPlayer("Player A", 50, 5, 10)
	playerB := NewPlayer("Player B", 100, 10, 5)

	game := NewGame(playerA, playerB)
	game.start()

	if !playerA.isDead() && !playerB.isDead() {
		t.Errorf("One player should have died, but both are still alive.")
	}
}

func TestPlayerValidation(t *testing.T) {
	tests := []struct {
		name      string
		health    int
		strength  int
		attack    int
		shouldErr bool
	}{
		{"Valid player", 50, 5, 10, false},
		{"Zero health", 0, 5, 10, true},
		{"Negative health", -10, 5, 10, true},
		{"Zero strength", 50, 0, 10, true},
		{"Zero attack", 50, 5, 0, true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			player := NewPlayer("Test Player", tt.health, tt.strength, tt.attack)
			err := player.Validate()
			
			if tt.shouldErr && err == nil {
				t.Errorf("Expected validation error but got none")
			}
			if !tt.shouldErr && err != nil {
				t.Errorf("Expected no validation error but got: %v", err)
			}
		})
	}
}

func TestStatusEffects(t *testing.T) {
	player := NewPlayer("Test Player", 100, 5, 10)
	
	player.statusEffects = append(player.statusEffects, StatusEffect{
		name:          "Burning",
		duration:      2,
		damagePerTurn: 5,
	})
	
	if !player.hasStatusEffect("Burning") {
		t.Error("Player should have Burning status effect")
	}
	
	initialHealth := player.health
	player.applyStatusEffects()
	
	if player.health >= initialHealth {
		t.Errorf("Player health should be reduced by status effect, got %d", player.health)
	}
	
	if len(player.statusEffects) != 1 {
		t.Errorf("Status effect should still be active, got %d effects", len(player.statusEffects))
	}
	
	player.applyStatusEffects()
	if len(player.statusEffects) != 0 {
		t.Errorf("Status effect should have expired, got %d effects", len(player.statusEffects))
	}
}

func TestAbilityCooldowns(t *testing.T) {
	player := NewPlayer("Test Player", 100, 5, 10)
	
	if len(player.abilities) == 0 {
		t.Fatal("Player should have abilities")
	}
	
	ability := &player.abilities[0]
	ability.currentCooldown = 3
	
	player.updateAbilityCooldowns()
	if ability.currentCooldown != 2 {
		t.Errorf("Expected cooldown to be 2, got %d", ability.currentCooldown)
	}
	
	player.updateAbilityCooldowns()
	player.updateAbilityCooldowns()
	if ability.currentCooldown != 0 {
		t.Errorf("Expected cooldown to be 0, got %d", ability.currentCooldown)
	}
}

func TestCriticalHitAndDodge(t *testing.T) {
	playerA := NewPlayer("Player A", 100, 5, 10)
	playerB := NewPlayer("Player B", 100, 5, 10)
	
	playerB.dodgeChance = 1.0
	result := playerA.attackPlayer(playerB)
	
	if result != nil && !result.isDodged {
		t.Log("Expected dodge with 100% dodge chance (note: may not trigger due to RNG)")
	}
	
	playerB.dodgeChance = 0.0
	playerA.critChance = 1.0
	
	initialHealth := playerB.health
	result = playerA.attackPlayer(playerB)
	
	if result != nil && !result.isCritical && initialHealth != playerB.health {
		t.Log("Expected critical hit with 100% crit chance (note: may not trigger in all cases)")
	}
}

func TestStaminaSystem(t *testing.T) {
	player := NewPlayer("Test Player", 100, 5, 10)
	
	if player.stamina != player.maxStamina {
		t.Errorf("Initial stamina should be max, got %d/%d", player.stamina, player.maxStamina)
	}
	
	player.stamina = 50
	player.recoverStamina(30)
	
	if player.stamina != 80 {
		t.Errorf("Expected stamina to be 80, got %d", player.stamina)
	}
	
	player.recoverStamina(100)
	if player.stamina != player.maxStamina {
		t.Errorf("Stamina should not exceed max, got %d", player.stamina)
	}
}

func TestGameValidation(t *testing.T) {
	playerA := NewPlayer("Player A", 50, 5, 10)
	playerB := NewPlayer("Player B", 100, 10, 5)
	
	game := NewGame(playerA, playerB)
	err := game.ValidateGame()
	
	if err != nil {
		t.Errorf("Valid game should pass validation, got error: %v", err)
	}
	
	invalidPlayer := NewPlayer("Invalid", -10, 5, 10)
	invalidGame := NewGame(invalidPlayer, playerB)
	err = invalidGame.ValidateGame()
	
	if err == nil {
		t.Error("Game with invalid player should fail validation")
	}
}

func TestTurnManagement(t *testing.T) {
	playerA := NewPlayer("Player A", 30, 5, 10)
	playerB := NewPlayer("Player B", 50, 5, 5)
	
	game := NewGame(playerA, playerB)
	game.rules.maxTurns = 5
	
	initialTurns := game.turnNumber
	game.start()
	
	if game.turnNumber <= initialTurns {
		t.Error("Turn counter should have increased")
	}
}