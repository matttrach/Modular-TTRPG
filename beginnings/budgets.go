package beginnings

// Global baseline and cap constants from "Beginnings Ruleset & Fixed Act Budgets".
const (
	BaseStatusPool = 10
	MinStatusPool  = 0
	MaxStatusPool  = 15

	BaseAttribute = 10
	MinAttribute  = 4
	MaxAttribute  = 18

	BaseSkillRank = 0
	MinSkillRank  = 0
	MaxSkillRank  = 8

	MaxSingleStatDelta = 2 // Max ±2 per stat/pool/skill on any single card path.

	HooksPerAct = 3
	TotalActs   = 3
	TotalHooks  = HooksPerAct * TotalActs // 9 total Hooks per character.

	FateTokensPerAct = 3
)

// ActBudget defines the locked-in net deltas and exact legal tuple menus for
// every card path in an Act.
type ActBudget struct {
	Act                Act
	StatusMaxNet       int
	AttributeNet       int
	SkillRankNet       int
	LegalStatusTuples  [][]int
	LegalAbilityTuples [][]int
	LegalSkillTuples   [][]int
}

// LockedActBudgets holds the exact budgets and tuple menus documented in the
// "Beginnings Ruleset & Fixed Act Budgets" source.
var LockedActBudgets = map[Act]ActBudget{
	ActI: {
		Act:          ActI,
		StatusMaxNet: 0,
		AttributeNet: 2,
		SkillRankNet: 1,
		LegalStatusTuples: [][]int{
			{},
			{1, -1},
			{2, -2},
		},
		LegalAbilityTuples: [][]int{
			{2},
			{1, 1},
			{2, 1, -1},
			{2, 2, -2},
			{2, 2, -1, -1},
			{1, 1, 1, -1},
			{2, 1, 1, -2},
		},
		LegalSkillTuples: [][]int{
			{1},
			{2, -1},
		},
	},
	ActII: {
		Act:          ActII,
		StatusMaxNet: 0,
		AttributeNet: 2,
		SkillRankNet: 2,
		LegalStatusTuples: [][]int{
			{},
			{1, -1},
			{2, -2},
		},
		LegalAbilityTuples: [][]int{
			{2},
			{1, 1},
			{2, 1, -1},
			{2, 2, -2},
			{2, 2, -1, -1},
			{1, 1, 1, -1},
			{2, 1, 1, -2},
		},
		LegalSkillTuples: [][]int{
			{2},
			{1, 1},
			{2, 1, -1},
		},
	},
	ActIII: {
		Act:          ActIII,
		StatusMaxNet: 1,
		AttributeNet: 1,
		SkillRankNet: 3,
		LegalStatusTuples: [][]int{
			{1},
			{2, -1},
			{1, 1, -1},
		},
		LegalAbilityTuples: [][]int{
			{1},
			{2, -1},
			{1, 1, -1},
			{2, 1, -2},
		},
		LegalSkillTuples: [][]int{
			{2, 1},
			{1, 1, 1},
			{2, 2, -1},
		},
	},
}

// ExpectedNineCardTotals returns the exact net totals implied by taking
// 3 cards from each Act under LockedActBudgets.
// Note: StatusMax total is +3 (0 + 0 + 3×1); see docs/gaps-and-ambiguities.md
// regarding the source summary line that wrote "+1".
func ExpectedNineCardTotals() (statusMaxNet, attributeNet, skillRankNet int) {
	for _, act := range []Act{ActI, ActII, ActIII} {
		b := LockedActBudgets[act]
		statusMaxNet += b.StatusMaxNet * HooksPerAct
		attributeNet += b.AttributeNet * HooksPerAct
		skillRankNet += b.SkillRankNet * HooksPerAct
	}
	return statusMaxNet, attributeNet, skillRankNet
}
