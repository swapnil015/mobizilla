// Package tradein serves the sell/exchange flow: catalogue, estimates, quotes and pickup requests.
package tradein

import "time"

// Option is an id/label pair.
type Option struct {
	ID    string `json:"id"`
	Label string `json:"label"`
}

// Conditions are the quick condition buckets used by the home page widget and the assistant.
// The sell page asks the full questionnaire instead.
var Conditions = []Option{
	{ID: "like_new", Label: "Like new"},
	{ID: "good", Label: "Good"},
	{ID: "fair", Label: "Fair"},
	{ID: "cracked", Label: "Cracked"},
}

// ValidCondition reports whether c is a known quick condition id.
func ValidCondition(c string) bool {
	for _, o := range Conditions {
		if o.ID == c {
			return true
		}
	}
	return false
}

// Question is one sell-flow question.
type Question struct {
	ID    string `json:"id"`
	Group string `json:"group"`
	Label string `json:"label"`
	Hint  string `json:"hint,omitempty"`
	// Platform limits the question to "ios" or "android" phones; empty means every phone.
	Platform Platform `json:"platform,omitempty"`
	// Multi questions take any number of options (including none).
	Multi bool `json:"multi,omitempty"`
	// NoneLabel is the multi question's "none of these" choice, e.g. "Everything works".
	NoneLabel string   `json:"noneLabel,omitempty"`
	Options   []Option `json:"options"`
}

var yesNo = []Option{{"yes", "Yes"}, {"no", "No"}}

// Questions in display order. A field with two platform versions appears twice.
var Questions = []Question{
	{ID: "powersOn", Group: "Basics", Label: "Does it switch on and hold a charge?", Options: yesNo},
	{ID: "account", Group: "Basics", Label: "Can you sign out of iCloud or Google and reset it before pickup?",
		Hint: "We can't buy a phone that is still locked to someone's account.", Options: []Option{{"yes", "Yes"}, {"no", "No, it's locked"}}},
	{ID: "registered", Group: "Basics", Label: "Is it registered with NTA?", Hint: "Phones bought in Nepal are. We check the IMEI at pickup.",
		Options: []Option{{"yes", "Yes"}, {"unsure", "Not sure"}, {"no", "No"}}},
	{ID: "liquid", Group: "Basics", Label: "Has it ever had water or liquid damage?", Options: []Option{{"no", "No"}, {"yes", "Yes"}}},

	{ID: "screen", Group: "Screen and body", Label: "How does the screen look?", Options: []Option{
		{"flawless", "Flawless"}, {"light", "Light scratches"}, {"visible", "Deep scratches or chips"},
		{"cracked", "Cracked glass"}, {"faulty", "Lines, spots or touch problems"}}},
	{ID: "back", Group: "Screen and body", Label: "Is the back glass cracked?", Options: []Option{{"intact", "No"}, {"cracked", "Yes, cracked"}}},
	{ID: "body", Group: "Screen and body", Label: "And the frame and edges?", Options: []Option{
		{"flawless", "Flawless"}, {"light", "Light scuffs"}, {"visible", "Visible scratches or small dents"},
		{"heavy", "Deep dents or chips"}, {"bent", "Bent"}}},

	{ID: "battery", Group: "Battery and features", Platform: IOS, Label: "Battery health", Hint: "Settings › Battery › Battery Health.",
		Options: []Option{{"90", "90% or more"}, {"85", "85–89%"}, {"80", "80–84%"}, {"below", "Below 80% or \"Service\""}, {"unknown", "I don't know"}}},
	{ID: "battery", Group: "Battery and features", Platform: Android, Label: "How is the battery?",
		Options: []Option{{"normal", "Lasts a full day"}, {"weak", "Drains fast"}, {"swollen", "Swollen or bulging"}, {"unknown", "Not sure"}}},
	{ID: "biometrics", Group: "Battery and features", Platform: IOS, Label: "Does Face ID or Touch ID work?", Options: yesNo},
	{ID: "biometrics", Group: "Battery and features", Platform: Android, Label: "Does the fingerprint sensor work?", Options: yesNo},
	{ID: "faults", Group: "Battery and features", Multi: true, NoneLabel: "Everything works", Label: "Anything else not working?", Hint: "Pick all that apply.",
		Options: []Option{{"rear_camera", "Rear camera"}, {"front_camera", "Front camera"}, {"speaker", "Loudspeaker"},
			{"earpiece", "Earpiece"}, {"microphone", "Microphone"}, {"charging", "Charging port"}, {"buttons", "Buttons"}}},

	{ID: "repairs", Group: "History and extras", Multi: true, NoneLabel: "Never repaired", Label: "Has it been repaired before?", Hint: "Pick all that apply.",
		Options: []Option{{"screen_non_genuine", "Non-original screen"}, {"battery_non_genuine", "Non-original battery"},
			{"genuine_parts", "Repaired with genuine parts"}, {"board", "Motherboard repair"}}},
	{ID: "extras", Group: "History and extras", Multi: true, NoneLabel: "Just the phone", Label: "What comes with it?", Hint: "Pick all that apply.",
		Options: []Option{{"box", "Box"}, {"bill", "Bill or receipt"}, {"charger", "Original charger"}}},
}

// FaultOrder is the order fault repairs appear in a breakdown.
var FaultOrder = []string{"rear_camera", "front_camera", "speaker", "earpiece", "microphone", "charging", "buttons"}

// Answers are the sell-flow answers.
type Answers struct {
	PowersOn   string   `json:"powersOn"`
	Account    string   `json:"account"`
	Registered string   `json:"registered"`
	Liquid     string   `json:"liquid"`
	Screen     string   `json:"screen"`
	Back       string   `json:"back"`
	Body       string   `json:"body"`
	Battery    string   `json:"battery"`
	Biometrics string   `json:"biometrics"`
	Faults     []string `json:"faults"`
	Repairs    []string `json:"repairs"`
	Extras     []string `json:"extras"`
}

func questionFor(id string, p Platform) *Question {
	for i := range Questions {
		q := &Questions[i]
		if q.ID == id && (q.Platform == "" || q.Platform == p) {
			return q
		}
	}
	return nil
}

func (q *Question) has(v string) bool {
	for _, o := range q.Options {
		if o.ID == v {
			return true
		}
	}
	return false
}

// Invalid returns the first answer field that is missing or not allowed for the platform ("" when valid).
func (a Answers) Invalid(p Platform) string {
	single := []struct {
		id, v string
	}{
		{"powersOn", a.PowersOn}, {"account", a.Account}, {"registered", a.Registered}, {"liquid", a.Liquid},
		{"screen", a.Screen}, {"back", a.Back}, {"body", a.Body}, {"battery", a.Battery}, {"biometrics", a.Biometrics},
	}
	for _, s := range single {
		if q := questionFor(s.id, p); q == nil || !q.has(s.v) {
			return s.id
		}
	}
	multi := []struct {
		id string
		v  []string
	}{{"faults", a.Faults}, {"repairs", a.Repairs}, {"extras", a.Extras}}
	for _, m := range multi {
		q := questionFor(m.id, p)
		if q == nil || len(m.v) > len(q.Options) {
			return m.id
		}
		seen := map[string]bool{}
		for _, v := range m.v {
			if !q.has(v) || seen[v] {
				return m.id
			}
			seen[v] = true
		}
	}
	return ""
}

// quickAnswers turns a quick condition into the best-case (max) and cautious (min) answer sets.
// Max: everything included and a healthy battery. Min: no box or bill, and a battery that needs
// most of a replacement (iPhone 80–84 %) or an Android battery of unknown health.
func quickAnswers(condition string, p Platform) (best, cautious Answers) {
	base := Answers{PowersOn: "yes", Account: "yes", Registered: "yes", Liquid: "no", Back: "intact", Biometrics: "yes",
		Faults: []string{}, Repairs: []string{}}
	switch condition {
	case "like_new":
		base.Screen, base.Body = "flawless", "flawless"
	case "good":
		base.Screen, base.Body = "light", "light"
	case "fair":
		base.Screen, base.Body = "visible", "visible"
	case "cracked":
		base.Screen, base.Body = "cracked", "light"
	}
	best, cautious = base, base
	best.Extras = []string{"box", "bill", "charger"}
	cautious.Extras = []string{"charger"}
	if p == IOS {
		best.Battery, cautious.Battery = "90", "80"
	} else {
		best.Battery, cautious.Battery = "normal", "unknown"
	}
	return best, cautious
}

// QuickPrice prices a quick condition as a range. When either end is not an online offer,
// that result is returned for both.
func (m *Model) QuickPrice(storage, condition string, now time.Time) (lo, hi Result) {
	best, cautious := quickAnswers(condition, m.tier().Platform)
	hi = m.Price(storage, best, now)
	if hi.Status != StatusOK {
		return hi, hi
	}
	lo = m.Price(storage, cautious, now)
	if lo.Status != StatusOK {
		return lo, lo
	}
	return lo, hi
}
