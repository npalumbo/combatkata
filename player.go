package combatkata

const initialHealth = 1000
const initialLevel = 1

type Player interface {
	GetHealth() int
	GetLevel() int
	IsAlive() bool
	DealDamage(p Player, damageToDo int)
	TakeDamage(health int)
}

type playerRPG struct {
	health int
	level  int
}

func (p *playerRPG) TakeDamage(health int) {
	p.health -= health
}

func (p *playerRPG) DealDamage(target Player, damageToDo int) {
	if damageToDo >= target.GetHealth() {
		target.TakeDamage(target.GetHealth())
	} else {
		target.TakeDamage(damageToDo)
	}
}

func (p *playerRPG) IsAlive() bool {
	return p.health > 0
}

func (p *playerRPG) GetHealth() int {
	return p.health
}

func (p *playerRPG) GetLevel() int {
	return p.level
}

func NewPlayer() Player {
	return &playerRPG{initialHealth, initialLevel}
}
