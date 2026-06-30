package main

import (
	"fmt"
	"math/rand"
	"strings"
)

type StatusEffect struct {
	name           string
	duration       int
	damagePerTurn  int
	defenseModifier int
	attackModifier int
}

type Ability struct {
	name           string
	cooldown       int
	currentCooldown int
	damageMultiplier float64
	specialEffect  string
}

type Player struct {
	name         string
	health       int
	maxHealth    int
	strength     int
	attack       int
	stamina      int
	maxStamina   int
	critChance   float64
	dodgeChance  float64
	abilities    []Ability
	statusEffects []StatusEffect
	turnCount    int
}

type CombatResult struct {
	attacker      string
	defender      string
	attackRoll    int
	defenseRoll   int
	baseDamage    int
	actualDamage  int
	isCritical    bool
	isDodged      bool
	abilityUsed   string
	statusApplied string
}

func rollDie() int {
	return rand.Intn(6) + 1
}

func NewPlayer(name string, health, strength, attack int) *Player {
	return &Player{
		name:        name,
		health:      health,
		maxHealth:   health,
		strength:    strength,
		attack:      attack,
		stamina:     100,
		maxStamina:  100,
		critChance:  0.15,
		dodgeChance: 0.10,
		abilities: []Ability{
			{name: "Power Strike", cooldown: 3, damageMultiplier: 2.0, specialEffect: "none"},
			{name: "Fireball", cooldown: 4, damageMultiplier: 1.5, specialEffect: "burn"},
			{name: "Shield Bash", cooldown: 5, damageMultiplier: 1.3, specialEffect: "stun"},
		},
		statusEffects: []StatusEffect{},
		turnCount:     0,
	}
}

func (p *Player) Validate() error {
	if p.health <= 0 {
		return fmt.Errorf("health must be positive, got %d", p.health)
	}
	if p.strength <= 0 {
		return fmt.Errorf("strength must be positive, got %d", p.strength)
	}
	if p.attack <= 0 {
		return fmt.Errorf("attack must be positive, got %d", p.attack)
	}
	return nil
}

func (p *Player) applyStatusEffects() {
	if len(p.statusEffects) == 0 {
		return
	}

	fmt.Printf("\n[%s Status Effects]\n", p.name)
	var remainingEffects []StatusEffect
	
	for _, effect := range p.statusEffects {
		if effect.duration > 0 {
			if effect.damagePerTurn > 0 {
				p.health -= effect.damagePerTurn
				fmt.Printf("  💥 %s takes %d damage from %s (Duration: %d turns left)\n", 
					p.name, effect.damagePerTurn, effect.name, effect.duration-1)
			}
			effect.duration--
			if effect.duration > 0 {
				remainingEffects = append(remainingEffects, effect)
			} else {
				fmt.Printf("  ✓ %s effect has worn off!\n", effect.name)
			}
		}
	}
	
	p.statusEffects = remainingEffects
}

func (p *Player) hasStatusEffect(effectName string) bool {
	for _, effect := range p.statusEffects {
		if effect.name == effectName {
			return true
		}
	}
	return false
}

func (p *Player) getTotalAttackModifier() int {
	modifier := 0
	for _, effect := range p.statusEffects {
		modifier += effect.attackModifier
	}
	return modifier
}

func (p *Player) getTotalDefenseModifier() int {
	modifier := 0
	for _, effect := range p.statusEffects {
		modifier += effect.defenseModifier
	}
	return modifier
}

func (p *Player) updateAbilityCooldowns() {
	for i := range p.abilities {
		if p.abilities[i].currentCooldown > 0 {
			p.abilities[i].currentCooldown--
		}
	}
}

func (p *Player) tryUseAbility() *Ability {
	if p.stamina < 30 {
		return nil
	}
	
	for i := range p.abilities {
		if p.abilities[i].currentCooldown == 0 && rand.Float64() < 0.3 {
			p.abilities[i].currentCooldown = p.abilities[i].cooldown
			p.stamina -= 30
			return &p.abilities[i]
		}
	}
	return nil
}

func (p *Player) attackPlayer(opponent *Player) *CombatResult {
	if p == nil || opponent == nil {
		return nil
	}

	if p.hasStatusEffect("Stunned") {
		fmt.Printf("\n⚡ %s is stunned and cannot attack!\n\n", p.name)
		return &CombatResult{
			attacker: p.name,
			defender: opponent.name,
		}
	}

	p.turnCount++
	p.updateAbilityCooldowns()
	
	if p.stamina < p.maxStamina {
		p.stamina += 10
		if p.stamina > p.maxStamina {
			p.stamina = p.maxStamina
		}
	}

	result := &CombatResult{
		attacker: p.name,
		defender: opponent.name,
	}

	attackRoll := rollDie()
	defenseRoll := rollDie()
	result.attackRoll = attackRoll
	result.defenseRoll = defenseRoll

	if rand.Float64() < opponent.dodgeChance {
		result.isDodged = true
		fmt.Printf("\n⚔️  %s attacks %s!\n", p.name, opponent.name)
		fmt.Printf("🎲 Attack Roll: %d | Defense Roll: %d\n", attackRoll, defenseRoll)
		fmt.Printf("💨 %s dodged the attack!\n\n", opponent.name)
		return result
	}

	damageMultiplier := 1.0
	var usedAbility *Ability
	
	if rand.Float64() < 0.25 {
		usedAbility = p.tryUseAbility()
		if usedAbility != nil {
			damageMultiplier = usedAbility.damageMultiplier
			result.abilityUsed = usedAbility.name
		}
	}

	attackModifier := p.getTotalAttackModifier()
	effectiveAttack := p.attack + attackModifier
	if effectiveAttack < 1 {
		effectiveAttack = 1
	}

	attackDamage := int(float64(effectiveAttack*attackRoll) * damageMultiplier)
	result.baseDamage = attackDamage

	defenseModifier := opponent.getTotalDefenseModifier()
	effectiveStrength := opponent.strength + defenseModifier
	if effectiveStrength < 0 {
		effectiveStrength = 0
	}
	
	defense := effectiveStrength * defenseRoll

	if rand.Float64() < p.critChance {
		result.isCritical = true
		attackDamage = int(float64(attackDamage) * 1.5)
	}

	totalDamage := attackDamage - defense
	if totalDamage < 0 {
		totalDamage = 0
	}
	result.actualDamage = totalDamage

	opponent.health -= totalDamage

	p.printCombatDetails(result, usedAbility, opponent)

	if usedAbility != nil && usedAbility.specialEffect != "none" {
		p.applySpecialEffect(opponent, usedAbility.specialEffect)
		result.statusApplied = usedAbility.specialEffect
	}

	return result
}

func (p *Player) printCombatDetails(result *CombatResult, ability *Ability, opponent *Player) {
	var combatLog strings.Builder
	
	combatLog.WriteString("\n")
	combatLog.WriteString(strings.Repeat("=", 60))
	combatLog.WriteString("\n")
	
	if ability != nil {
		combatLog.WriteString(fmt.Sprintf("⚔️  %s uses [%s] on %s!\n", p.name, ability.name, opponent.name))
	} else {
		combatLog.WriteString(fmt.Sprintf("⚔️  %s attacks %s!\n", p.name, opponent.name))
	}
	
	combatLog.WriteString(fmt.Sprintf("🎲 Attack Roll: %d | Defense Roll: %d\n", result.attackRoll, result.defenseRoll))
	
	if result.isCritical {
		combatLog.WriteString("💥 CRITICAL HIT! (1.5x damage)\n")
	}
	
	combatLog.WriteString(fmt.Sprintf("💪 Base Damage: %d | 🛡️  Defense: %d\n", 
		result.baseDamage, p.strength*result.defenseRoll))
	combatLog.WriteString(fmt.Sprintf("⚡ Total Damage Dealt: %d\n", result.actualDamage))
	
	healthBar := p.getHealthBar(opponent)
	combatLog.WriteString(fmt.Sprintf("❤️  %s's Health: %s %d/%d\n", 
		opponent.name, healthBar, opponent.health, opponent.maxHealth))
	
	combatLog.WriteString(strings.Repeat("=", 60))
	combatLog.WriteString("\n")
	
	fmt.Print(combatLog.String())
}

func (p *Player) getHealthBar(player *Player) string {
	barLength := 20
	healthPercent := float64(player.health) / float64(player.maxHealth)
	if healthPercent < 0 {
		healthPercent = 0
	}
	
	filledBars := int(healthPercent * float64(barLength))
	emptyBars := barLength - filledBars
	
	bar := "["
	for i := 0; i < filledBars; i++ {
		bar += "█"
	}
	for i := 0; i < emptyBars; i++ {
		bar += "░"
	}
	bar += "]"
	
	return bar
}

func (p *Player) applySpecialEffect(opponent *Player, effectType string) {
	switch effectType {
	case "burn":
		opponent.statusEffects = append(opponent.statusEffects, StatusEffect{
			name:          "Burning",
			duration:      3,
			damagePerTurn: 5,
		})
		fmt.Printf("🔥 %s is now burning! (5 damage per turn for 3 turns)\n", opponent.name)
	case "stun":
		if !opponent.hasStatusEffect("Stunned") {
			opponent.statusEffects = append(opponent.statusEffects, StatusEffect{
				name:     "Stunned",
				duration: 1,
			})
			fmt.Printf("⚡ %s is stunned! (Skips next attack)\n", opponent.name)
		}
	}
}

func (p *Player) isDead() bool {
	return p.health <= 0
}

func (p *Player) recoverStamina(amount int) {
	p.stamina += amount
	if p.stamina > p.maxStamina {
		p.stamina = p.maxStamina
	}
}

func (p *Player) DisplayStats() {
	fmt.Printf("\n╔════════════════════════════════════════╗\n")
	fmt.Printf("║  %s Stats\n", p.name)
	fmt.Printf("╠════════════════════════════════════════╣\n")
	fmt.Printf("║  ❤️  Health:     %d/%d\n", p.health, p.maxHealth)
	fmt.Printf("║  ⚡ Stamina:    %d/%d\n", p.stamina, p.maxStamina)
	fmt.Printf("║  ⚔️  Attack:     %d\n", p.attack)
	fmt.Printf("║  🛡️  Strength:   %d\n", p.strength)
	fmt.Printf("║  💥 Crit Chance: %.0f%%\n", p.critChance*100)
	fmt.Printf("║  💨 Dodge Chance: %.0f%%\n", p.dodgeChance*100)
	fmt.Printf("╚════════════════════════════════════════╝\n")
	
	if len(p.abilities) > 0 {
		fmt.Printf("\n🎯 Abilities:\n")
		for _, ability := range p.abilities {
			cooldownStatus := "Ready"
			if ability.currentCooldown > 0 {
				cooldownStatus = fmt.Sprintf("Cooldown: %d turns", ability.currentCooldown)
			}
			fmt.Printf("  • %s (x%.1f dmg, %d turn cooldown) - %s\n", 
				ability.name, ability.damageMultiplier, ability.cooldown, cooldownStatus)
		}
	}
	
	if len(p.statusEffects) > 0 {
		fmt.Printf("\n🔥 Active Status Effects:\n")
		for _, effect := range p.statusEffects {
			fmt.Printf("  • %s (Duration: %d turns)\n", effect.name, effect.duration)
		}
	}
	fmt.Println()
}