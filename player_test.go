package combatkata_test

import (
	"combatkata"
	"fmt"
	"testing"
	"time"
)

func TestPlayerStartsWithInitialValues(t *testing.T) {
	player := combatkata.NewPlayer()

	assertHealth(t, player, 1000)
	assertLevel(t, player, 1)
	assertIsAlive(t, player, true)
}

func assertLevel(t *testing.T, player combatkata.Player, expectedLevel int) {
	t.Helper()
	if player.GetLevel() != expectedLevel {
		t.Errorf("player.level != %d", expectedLevel)
	}
}

func assertHealth(t *testing.T, player combatkata.Player, expectedHealth int) {
	t.Helper()
	if player.GetHealth() != expectedHealth {
		t.Errorf("player.health != %d", expectedHealth)
	}
}

func assertIsAlive(t *testing.T, player combatkata.Player, expectedValue bool) {
	t.Helper()
	if player.IsAlive() != expectedValue {
		t.Errorf("player.IsAlive() != %v", expectedValue)
	}
}

func TestDamage(t *testing.T) {
	attackerPlayer := combatkata.NewPlayer()
	targetPlayer := combatkata.NewPlayer()

	cases := []struct {
		description           string
		damageToDo            int
		targetHealthRemaining int
		alive                 bool
	}{
		{"takes less than 1000", 999, 1, true},
		{"takes exactly 1000", 1000, 0, false},
		{"takes more than a 1000", 1001, 0, false},
	}

	for i, expected := range cases {

		t.Run(fmt.Sprintf("Case %d: %s", i, expected.description), func(t *testing.T) {
			//t.Parallel()

			time.Sleep(1 * time.Second)
			attackerPlayer.DealDamage(targetPlayer, expected.damageToDo)

			assertHealth(t, targetPlayer, expected.targetHealthRemaining)
			assertIsAlive(t, targetPlayer, expected.alive)
		})
	}

}
