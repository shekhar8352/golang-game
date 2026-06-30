# Magical Arena Game

## Overview
**Magical Arena** is an advanced turn-based combat simulation game featuring two players battling in an arena with rich combat mechanics. Each player has multiple attributes (`health`, `strength`, `attack`, `stamina`), special abilities, status effects, and strategic combat options. The game uses dice roll mechanics combined with probability-based systems for critical hits, dodges, and ability activation.

## Table of Contents
- [Overview](#overview)
- [Key Features](#key-features)
- [Gameplay](#gameplay)
- [Game Rules](#game-rules)
- [Combat Mechanics](#combat-mechanics)
- [Special Abilities](#special-abilities)
- [Status Effects](#status-effects)
- [Setup](#setup)
- [Running the Game](#running-the-game)
- [Running Tests](#running-tests)
- [Project Structure](#project-structure)
- [Technologies Used](#technologies-used)

## Key Features

### 🎮 Advanced Combat System
- **Critical Hits**: 15% chance to deal 1.5× damage
- **Dodge Mechanic**: 10% chance to completely avoid incoming attacks
- **Special Abilities**: Three unique abilities per player with cooldown mechanics
- **Status Effects**: Burning, Stunning, and other effects that persist across turns
- **Stamina System**: Resource management for special abilities
- **Combat Modifiers**: Dynamic attack and defense modifications based on status effects

### 📊 Rich Combat Feedback
- Real-time health bars with visual indicators
- Detailed combat logs showing attack rolls, damage calculations, and modifiers
- Turn-by-turn status updates every 5 turns
- Comprehensive final statistics at game end

### ⚔️ Strategic Depth
- Turn priority based on current health (lower health attacks first)
- Ability cooldown management
- Stamina regeneration over time
- Status effect duration tracking

## Gameplay

The game simulates combat between two players with the following attributes:

### Player Attributes
- **Health**: Player's life points. Game ends when health reaches 0.
- **Max Health**: Maximum health capacity for visual health bar calculation.
- **Strength**: Defense multiplier that reduces incoming damage.
- **Attack**: Offensive power multiplier for dealing damage.
- **Stamina**: Resource for using special abilities (max 100).
- **Critical Chance**: Probability of landing a critical hit (default 15%).
- **Dodge Chance**: Probability of avoiding an attack completely (default 10%).

### Example Combat Flow

**Turn 1:**
1. Player A (50 HP) has lower health than Player B (100 HP), so Player A attacks first
2. Player A rolls a 5 on attack die with 10 attack power → 5 × 10 = 50 base damage
3. Critical hit triggers! Damage increased to 75 (50 × 1.5)
4. Player B rolls a 3 on defense die with 10 strength → 3 × 10 = 30 defense
5. Final damage: 75 - 30 = 45 damage dealt to Player B
6. Player B's health: 100 → 55 HP

**Turn 2:**
1. Player B attempts to use "Fireball" ability (30 stamina cost, 1.5× damage multiplier)
2. Player B rolls 4 on attack, dealing enhanced damage
3. Fireball applies "Burning" status to Player A (5 damage per turn for 3 turns)
4. Player A takes damage from burning at start of next turn

## Game Rules

### Core Rules
1. **Turn Order**: The player with lower current health always attacks first
2. **Dice Rolls**: Each attack uses a 6-sided die (1-6) for both attack and defense
3. **Damage Formula**: `(Attack × Attack Roll × Ability Multiplier) - (Strength × Defense Roll)`
4. **Minimum Damage**: Damage cannot be negative (minimum 0)
5. **Victory Condition**: Game ends when one player's health reaches 0 or below
6. **Maximum Turns**: Games have a maximum turn limit (default 100) to prevent infinite loops

### Combat Rules
7. **Critical Hits**: 15% chance to multiply final damage by 1.5×
8. **Dodge**: 10% chance to completely avoid all damage from an attack
9. **Status Effects**: Applied effects persist for their duration and trigger at turn start
10. **Stunned Players**: Cannot attack while stunned (skip their attack turn)

### Resource Management
11. **Stamina Cost**: Special abilities cost 30 stamina to use
12. **Stamina Regeneration**: Players recover 10 stamina per turn (up to max 100)
13. **Ability Cooldowns**: Each ability has a cooldown period after use
14. **Ability Activation**: 30% chance per turn to use an available ability (when stamina permits)

## Combat Mechanics

### Damage Calculation

```
Base Attack Damage = Attack Power × Attack Die Roll × Ability Multiplier
Defense Value = Strength × Defense Die Roll
Critical Damage = Base Attack Damage × 1.5 (if critical hit triggers)
Final Damage = max(0, Attack Damage - Defense Value)
```

### Status Effect Modifiers

Status effects can modify:
- **Attack Power**: Increase or decrease base attack
- **Defense Power**: Increase or decrease base defense
- **Damage Over Time**: Apply damage at the start of each turn

### Turn Sequence

1. Determine attacker (lower health player)
2. Apply status effects to attacker
3. Check if attacker is alive and not stunned
4. Attacker performs attack:
   - Roll attack die
   - Roll defense die
   - Check for dodge
   - Check for ability use (30% chance)
   - Check for critical hit (15% chance)
   - Calculate and apply damage
   - Apply status effects if ability triggered
5. Check if defender is alive
6. Apply status effects to defender
7. Defender attacks (repeat steps 4-6 with roles reversed)
8. Update cooldowns and regenerate stamina
9. Display status update every 5 turns

## Special Abilities

Each player has three special abilities:

### 1. Power Strike
- **Damage Multiplier**: 2.0×
- **Cooldown**: 3 turns
- **Stamina Cost**: 30
- **Special Effect**: None
- **Description**: A powerful melee attack dealing double damage

### 2. Fireball
- **Damage Multiplier**: 1.5×
- **Cooldown**: 4 turns
- **Stamina Cost**: 30
- **Special Effect**: Applies "Burning" status
- **Description**: A magical fire attack that burns the target

### 3. Shield Bash
- **Damage Multiplier**: 1.3×
- **Cooldown**: 5 turns
- **Stamina Cost**: 30
- **Special Effect**: Applies "Stunned" status
- **Description**: A shield strike that may stun the opponent

## Status Effects

### Burning 🔥
- **Duration**: 3 turns
- **Effect**: Deals 5 damage per turn at the start of the turn
- **Source**: Fireball ability

### Stunned ⚡
- **Duration**: 1 turn
- **Effect**: Player cannot attack during their turn
- **Source**: Shield Bash ability

## Setup

### Prerequisites
- Go (Golang) version 1.22 or higher. [Download Go](https://golang.org/dl/)

### Installation

1. Clone the project:
   ```bash
   git clone <repository-url>
   cd magical_arena
   ```

2. Verify Go modules:
   ```bash
   go mod tidy
   ```

3. Build the project:
   ```bash
   go build -o magical_arena
   ```

## Running the Game

### On Linux/macOS:
```bash
./magical_arena
```

### On Windows:
```bash
magical_arena.exe
```

### Using Go Run:
```bash
go run .
```

## Running Tests

The project includes comprehensive unit tests covering:
- Player attacks and damage calculation
- Player death conditions
- Complete game flow
- Player validation
- Status effects and duration
- Ability cooldown mechanics
- Critical hits and dodge mechanics
- Stamina system
- Game validation
- Turn management

Run all tests with verbose output:
```bash
go test -v
```

Run tests with coverage:
```bash
go test -cover
```

## Project Structure

```
magical_arena/
├── main.go           # Entry point and game initialization
├── player.go         # Player struct, abilities, status effects, and combat logic
├── game.go           # Game struct, rules, turn management, and game flow
├── project_test.go   # Comprehensive test suite
├── go.mod            # Go module definition
└── README.md         # This file
```

### File Descriptions

- **main.go**: Initializes the random seed, creates players with default stats, and starts the game
- **player.go**: Contains:
  - Player, StatusEffect, Ability, and CombatResult structs
  - Combat mechanics (attack, defense, dodge, critical hits)
  - Status effect application and management
  - Ability cooldown system
  - Stamina management
  - Player validation
  - Combat logging and visualization
  
- **game.go**: Contains:
  - Game struct and rule configuration
  - Turn management and game loop
  - Player validation
  - Game state display
  - Victory condition checking
  - Final statistics reporting

- **project_test.go**: Contains unit tests for:
  - Basic attack mechanics
  - Death conditions
  - Full game simulation
  - Player validation rules
  - Status effect duration and damage
  - Ability cooldown management
  - Critical hit and dodge mechanics
  - Stamina recovery and limits
  - Game validation rules
  - Turn counter management

## Technologies Used

- **Go (Golang)**: Version 1.22.5
- **Go Modules**: Dependency management
- **Go Testing Framework**: Built-in testing with `testing` package
- **Math/Rand**: Pseudo-random number generation for dice rolls and probability

## Game Design Philosophy

The enhanced Magical Arena focuses on:

1. **Rule-Centric Design**: Every mechanic follows clear, documented rules
2. **Strategic Depth**: Multiple systems (abilities, stamina, status effects) create meaningful choices
3. **Intuitive Feedback**: Rich visual feedback and clear combat logs help players understand what's happening
4. **Balanced Randomness**: Dice rolls provide variability while player stats and abilities allow for strategic planning
5. **Extensibility**: Modular design makes it easy to add new abilities, status effects, or game rules

## Future Enhancement Ideas

- Player classes with different stat distributions and abilities
- Equipment system for stat modifications
- More status effects (poison, shield, regeneration, etc.)
- Multiplayer support
- Save/load game state
- Difficulty levels with AI opponents
- Tournament mode with multiple rounds
- Replay system to review past battles
- Custom player creation with stat allocation
- Achievement system
