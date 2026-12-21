// Package beginnings implements the domain model and balance checker for the
// Beginnings character-creation module of Modular TTRPG.
package beginnings

// Act represents a life stage in Beginnings (3 Hooks per Act, 9 total).
type Act int

const (
	ActI   Act = 1 // Child
	ActII  Act = 2 // Adolescent
	ActIII Act = 3 // Young Adult
)

// String returns the human-readable name of an Act.
func (a Act) String() string {
	switch a {
	case ActI:
		return "Act I (Child)"
	case ActII:
		return "Act II (Adolescent)"
	case ActIII:
		return "Act III (Young Adult)"
	default:
		return "Unknown Act"
	}
}

// Alignment represents one direction on the 2-axis Gygaxian alignment track.
type Alignment string

const (
	AlignLaw   Alignment = "Law"
	AlignChaos Alignment = "Chaos"
	AlignGood  Alignment = "Good"
	AlignEvil  Alignment = "Evil"
)

// Layer identifies which Character Sheet layer a Boon or Bane modifies.
type Layer string

const (
	LayerStatusPool Layer = "status_pool"
	LayerAttribute  Layer = "attribute"
	LayerSkill      Layer = "skill"
)

// Canonical Status Pools (base 10).
var ValidStatusPools = []string{
	"Body",
	"Mind",
	"Emotion",
}

// Canonical Attributes (9 stats across 3 categories, base 10).
var ValidAttributes = []string{
	// Physical
	"Strength", "Dexterity", "Endurance",
	// Mental
	"Intellect", "Wits", "Resolve",
	// Emotional
	"Charisma", "Empathy", "Presence",
}

// Canonical Skills (18 skills, 2 per Attribute, base rank 0).
var ValidSkills = []string{
	// Physical
	"Melee", "Athletics",
	"Aim", "Acrobatics",
	"Fortitude", "Exertion",
	// Mental
	"Arcana", "Tinkering",
	"Perception", "Deduction",
	"Focus", "Composure",
	// Emotional
	"Persuasion", "Leadership",
	"Insight", "Streetwise",
	"Intimidation", "Deception",
}

// Modifier represents a single Boon (+) or Bane (-) applied to a Status Pool,
// Attribute, or Skill on a Hook path.
type Modifier struct {
	Layer  Layer  `json:"layer"`
	Target string `json:"target"`
	Delta  int    `json:"delta"`
	Reason string `json:"reason,omitempty"`
}

// HookPath represents one of the two alignment-tied choices on a Story Hook card.
type HookPath struct {
	Name          string     `json:"name"`
	Alignment     Alignment  `json:"alignment"`
	Check         string     `json:"check,omitempty"`
	DC            int        `json:"dc,omitempty"`
	Modifiers     []Modifier `json:"modifiers"`
	CharacterHook string     `json:"character_hook,omitempty"`
}

// HookCard represents a single Story Hook card in Beginnings.
type HookCard struct {
	ID          string     `json:"id,omitempty"`
	Title       string     `json:"title"`
	Act         Act        `json:"act"`
	Subtype     string     `json:"subtype,omitempty"`     // e.g. "ORIGIN", "EVENT", "THREAT"
	Requirement string     `json:"requirement,omitempty"` // Hard gate for Acts II–III
	Paths       []HookPath `json:"paths"`
	DraftNote   string     `json:"draft_note,omitempty"`
}

// Character represents a character sheet snapshot during or after Beginnings.
type Character struct {
	StatusMax  map[string]int
	Attributes map[string]int
	SkillRanks map[string]int
	Alignments map[Alignment]int
	Hooks      []string
}

// NewBlankCharacter initializes a baseline character (10 in all Status Pools
// and Attributes, 0 in all Skill Ranks).
func NewBlankCharacter() *Character {
	c := &Character{
		StatusMax:  make(map[string]int, len(ValidStatusPools)),
		Attributes: make(map[string]int, len(ValidAttributes)),
		SkillRanks: make(map[string]int, len(ValidSkills)),
		Alignments: map[Alignment]int{
			AlignLaw:   0,
			AlignChaos: 0,
			AlignGood:  0,
			AlignEvil:  0,
		},
	}
	for _, p := range ValidStatusPools {
		c.StatusMax[p] = BaseStatusPool
	}
	for _, a := range ValidAttributes {
		c.Attributes[a] = BaseAttribute
	}
	for _, s := range ValidSkills {
		c.SkillRanks[s] = BaseSkillRank
	}
	return c
}
