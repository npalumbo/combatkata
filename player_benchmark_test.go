package combatkata_test

import (
	"combatkata"
	"testing"
)

func BenchmarkPlayerRPG_Attack(b *testing.B) {
	for b.Loop() {
		attackerPlayer := combatkata.NewPlayer()
		targetPlayer := combatkata.NewPlayer()
		attackerPlayer.DealDamage(targetPlayer, 10)
	}
}
