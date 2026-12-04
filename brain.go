package main

import (
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"math/rand"
	"os"
	"path/filepath"
	"strings"
	"time"
)

type Event struct {
	Kind string    `json:"kind"`
	Text string    `json:"text,omitempty"`
	Arg  string    `json:"arg,omitempty"`
	At   time.Time `json:"at,omitempty"`
}

type Memory struct {
	QuietApps                                map[string]string `json:",omitempty"`
	BeanPokes                                int               `json:",omitempty"`
	LastBeanPoke                             time.Time
	Agenda                                   string
	AgendaStep                               int
	AgendaDue                                time.Time
	Pending                                  *Event
	Version                                  int
	Paused, Browser, Office, Rehearsal, Bean bool
	Next, LastBig                            time.Time
	Question                                 string
	Answers                                  map[string]string
	Queue                                    []Event
	Recent                                   []string
	LastAction, LastName, LastWebsite        string
	Case, Horses, Chapter                    int
	PRClosed, SurpriseNudges, SurpriseCloses bool
}

var questions = map[string]struct {
	text    string
	choices []string
}{
	"geese":      {"Would you trust a goose with a minor administrative duty?", []string{"Yes", "No", "Only on probation"}},
	"livestock":  {"Do you have any experience with livestock?", []string{"Extensive", "Some", "Legally, no"}},
	"department": {"What should my department be called?", nil},
	"colour":     {"Pick a colour for reasons that won't affect you.", []string{"Rust", "Mauve", "Municipal beige"}},
}
var websites = map[string]string{
	"goose":   "https://en.wikipedia.org/wiki/Goose",
	"belgium": "https://en.wikipedia.org/wiki/Belgium",
	"horse":   "https://en.wikipedia.org/wiki/Horse",
	"shed":    "https://en.wikipedia.org/wiki/Shed",
	"sofa":    "https://en.wikipedia.org/wiki/Moving_sofa_problem",
}
var rehearsalWebsites = [...]Event{
	{Kind: "browser", Arg: "goose", Text: "Explain the goose."},
	{Kind: "browser", Arg: "belgium", Text: "The matter has been referred to Belgium."},
	{Kind: "browser", Arg: "horse", Text: "Can you identify this individual?"},
	{Kind: "browser", Arg: "shed", Text: "This meets our minimum requirements."},
	{Kind: "browser", Arg: "sofa", Text: "It won't go round the corner. I have brought evidence."},
}

// The menu and spontaneous visits share an allowlist. Don't send the
// rehearsal to the last page that Windows accepted, even after restart.
func pickWebsiteRehearsal(r *rand.Rand, last string) Event {
	var pool [len(rehearsalWebsites)]Event
	n := 0
	for _, e := range rehearsalWebsites {
		if e.Arg != last {
			pool[n] = e
			n++
		}
	}
	return pool[r.Intn(n)]
}

var quiet = []Event{
	{"speak", "You're the previous owner, correct?", "", time.Time{}},
	{"speak", "Wednesday has been deprecated. Continue as normal.", "", time.Time{}},
	{"speak", "I measured it twice. It remains wider than it ought to be.", "", time.Time{}},
	{"speak", "If anyone asks, you were in Hamburg.", "", time.Time{}},
	{"speak", "There has been a reduction in the number of permissible corners.", "", time.Time{}},
	{"speak", "Do not be alarmed by the lack of scaffolding.", "", time.Time{}},
	{"speak", "One of us has misunderstood the terms of the lease.", "", time.Time{}},
	{"speak", "This isn't a warning. It's a precedent.", "", time.Time{}},
	{"speak", "I have been advised not to put the rest in writing.", "", time.Time{}},
	{"speak", "Your monitor has been provisionally annexed.", "", time.Time{}},
	{"speak", "The investigation no longer concerns the spoon.", "", time.Time{}},
	{"speak", "I am choosing to interpret that as planning permission.", "", time.Time{}},
	{"silent", "", "", time.Time{}},
	{"chase", "", "", time.Time{}},
	{"bean", "Don't move that. It's load-bearing.", "", time.Time{}},
	{"hat", "I've been promoted laterally.", "", time.Time{}},
	{"measure", "", "", time.Time{}},
	{"peek", "", "", time.Time{}},
}
var loud = []Event{
	{Kind: "surpriseClose", Text: "This window has been deemed surplus."},
	{Kind: "surpriseNudge", Text: "Your window was one bureaucratic unit out of alignment."},
	{Kind: "memo", Text: "I have concluded the inquiry. The inquiry has not concluded me.", Arg: "incident"},
	{Kind: "horse", Text: "A correction has been made to the horse register."},
	{Kind: "novel", Text: "The literary estate has elected to proceed without your input."},
	{Kind: "closeMemo", Text: "This window no longer has planning permission."},
	{Kind: "pr", Text: "The code is fine. I object to the circumstances under which it was written."},
	{Kind: "file", Text: "The item was surrendered voluntarily. Please stop saying 'stolen'."},
	{Kind: "browser", Text: "Explain.", Arg: "goose"},
	{Kind: "browser", Text: "I have made an acquisition in Belgium.", Arg: "belgium"},
	{Kind: "browser", Text: "I will require a shed. I will not be taking questions.", Arg: "shed"},
}

func newMemory() Memory {
	m := Memory{Version: 1, Answers: map[string]string{}, Horses: 17}
	m.enableEverydayPranks()
	return m
}

// Updating an existing profile is explicit; loading it preserves both toggles.
func (m *Memory) enableEverydayPranks() {
	m.Browser, m.Office, m.SurpriseNudges, m.SurpriseCloses = true, true, true, true
}

func loadMemory(dir string) (Memory, error) {
	// Primary plus backup so a failed rotation does not silently erase the story.
	for _, name := range []string{"memory.json", "memory.bak"} {
		b, err := os.ReadFile(filepath.Join(dir, name))
		if errors.Is(err, fs.ErrNotExist) {
			continue
		}
		if err != nil {
			return newMemory(), err
		}
		var m Memory
		if json.Unmarshal(b, &m) == nil && m.Version == 1 {
			if m.Answers == nil {
				m.Answers = map[string]string{}
			}
			if _, ok := questions[m.Question]; !ok {
				m.Question = ""
			}
			return m, nil
		}
	}
	if _, err := os.Stat(filepath.Join(dir, "memory.json")); err == nil {
		return newMemory(), errors.New("state could not be read; original was left untouched")
	}
	if _, err := os.Stat(filepath.Join(dir, "memory.bak")); err == nil {
		return newMemory(), errors.New("backup could not be read")
	}
	return newMemory(), nil
}

func saveMemory(dir string, m Memory) error {
	data, err := json.MarshalIndent(m, "", "  ")
	if err != nil {
		return err
	}
	path := filepath.Join(dir, "memory.json")
	bak := filepath.Join(dir, "memory.bak")
	tmp, err := os.CreateTemp(dir, ".memory-")
	if err != nil {
		return err
	}
	name := tmp.Name()
	defer os.Remove(name)
	_, err = tmp.Write(data)
	if err == nil {
		err = tmp.Sync()
	}
	if e := tmp.Close(); err == nil {
		err = e
	}
	if err != nil {
		return err
	}
	if current, e := os.ReadFile(path); e == nil && json.Valid(current) {
		if err = os.WriteFile(bak, current, 0600); err != nil {
			return err
		}
	}
	return os.Rename(name, path)
}

func between(r *rand.Rand, lo, hi time.Duration) time.Duration {
	return lo + time.Duration(r.Int63n(int64(hi-lo)+1))
}
func interval(r *rand.Rand, rehearsal bool) time.Duration {
	if rehearsal {
		return between(r, 45*time.Second, 110*time.Second)
	}
	return between(r, 22*time.Minute, 105*time.Minute)
}
func callbackDelay(r *rand.Rand, rehearsal bool) time.Duration {
	if rehearsal {
		return between(r, 30*time.Second, 90*time.Second)
	}
	return between(r, 30*time.Hour, 96*time.Hour)
}

func (m *Memory) pick(now time.Time, r *rand.Rand, fastForward bool) Event {
	idx := -1
	for i, e := range m.Queue {
		if idx < 0 || e.At.Before(m.Queue[idx].At) {
			idx = i
		}
	}
	if idx >= 0 && (!m.Queue[idx].At.After(now) || fastForward) {
		e := m.Queue[idx]
		m.Queue = append(m.Queue[:idx], m.Queue[idx+1:]...)
		return e
	}
	if m.Question == "" {
		var options []string
		for _, id := range []string{"geese", "livestock", "colour", "department"} {
			if _, done := m.Answers[id]; !done {
				options = append(options, id)
			}
		}
		if len(options) > 0 && (m.Case == 0 || r.Intn(7) == 0) {
			id := options[r.Intn(len(options))]
			if m.Case == 0 {
				id = options[0]
			}
			m.Question = id
			m.Case++
			return Event{Kind: "ask", Text: questions[id].text}
		}
	}
	if e, ok := m.agendaVisit(now, r); ok {
		return e
	}
	// Loudness is independent of frequency. Even rehearsals retain quiet beats.
	if now.Sub(m.LastBig) > cooldown(m.Rehearsal) && r.Intn(9) == 0 {
		e := loud[r.Intn(len(loud))]
		if (e.Kind != "browser" || m.Browser) && (e.Kind != "pr" || !m.PRClosed) && (e.Kind != "surpriseNudge" || m.SurpriseNudges) && (e.Kind != "surpriseClose" || m.SurpriseCloses) {
			m.LastBig = now
			return e
		}
	}
	for tries := 0; tries < 32; tries++ {
		e := m.chooseAside(r)
		if e.Kind == "bean" && m.Bean {
			continue
		}
		key := e.Kind + "|" + e.Text
		found := false
		for _, k := range m.Recent {
			if k == key {
				found = true
				break
			}
		}
		if found {
			continue
		}
		m.Recent = append(m.Recent, key)
		if len(m.Recent) > 5 {
			m.Recent = m.Recent[len(m.Recent)-5:]
		}
		return e
	}
	return Event{Kind: "silent"}
}

func cooldown(rehearsal bool) time.Duration {
	if rehearsal {
		return 3 * time.Minute
	}
	return 6 * time.Hour
}

func (m *Memory) answer(idx int, now time.Time, r *rand.Rand) bool {
	q, ok := questions[m.Question]
	if !ok || idx < 0 || idx >= len(q.choices) {
		return false
	}
	return m.recordAnswer(q.choices[idx], now, r)
}

func (m *Memory) answerText(input string, now time.Time, r *rand.Rand) bool {
	q, ok := questions[m.Question]
	if !ok || len(q.choices) != 0 {
		return false
	}
	val := strings.TrimSpace(input)
	if val == "" || len([]rune(val)) > 60 || strings.ContainsAny(val, "\x00\r\n\t") {
		return false
	}
	return m.recordAnswer(val, now, r)
}

func (m *Memory) recordAnswer(val string, now time.Time, r *rand.Rand) bool {
	id := m.Question
	if m.Answers == nil {
		m.Answers = make(map[string]string)
	}
	m.Answers[id] = val
	m.Question = ""
	at := now.Add(callbackDelay(r, m.Rehearsal))
	after := at.Add(callbackDelay(r, m.Rehearsal))
	var e, f Event
	switch id {
	case "geese":
		e = Event{Kind: "speak", Text: "Your application has been received. No application was necessary.", At: at}
		f = Event{Kind: "memo", Arg: "avian", Text: "Preliminary ruling issued. Your statement about the goose has been entered into evidence.", At: after}
	case "livestock":
		e = Event{Kind: "horse", Text: "This is the maximum number of horses we can presently account for.", At: at}
		f = Event{Kind: "memo", Arg: "livestock", Text: "The livestock are no longer in this jurisdiction.", At: after}
	case "department":
		e = Event{Kind: "speak", Text: "Your department has been founded in error.", At: at}
		f = Event{Kind: "memo", Arg: "department", Text: "Your department has been asked to justify its continued existence.", At: after}
	case "colour":
		e = Event{Kind: "hat", Text: "I have incorporated your evidence.", Arg: val, At: at}
		f = Event{Kind: "memo", Arg: "planning", Text: "Planning permission has been granted retroactively. Your objections were received before the objection existed.", At: after}
	}
	m.Queue = append(m.Queue, e, f)
	return true
}

func (m *Memory) document(e Event) (string, string) {
	switch e.Arg {
	case "agenda-planning":
		return "PLANNING-APPEAL.txt", "OFFICE OF ASYMMETRICAL PLANNING\r\n\r\nYour right to occupy the corner has lapsed.\r\nThe bean's right to occupy it is perpetual.\r\n"
	case "agenda-parallel":
		return "MUTUAL-NON-RECOGNITION.txt", "TERMS OF MUTUAL NON-RECOGNITION\r\n\r\nThere is only one of us. Neither of us will say which.\r\n"
	case "agenda-livestock":
		return "SEARCH-WARRANT-WITHDRAWN.txt", "DEPARTMENT OF UNREGISTERED LIVESTOCK\r\n\r\nSearch warrant withdrawn. All hoofprints are architectural.\r\n"

	case "avian":
		return "AVIAN_RULING.txt", fmt.Sprintf("DEPARTMENT OF AVIAN AFFAIRS\r\nCASE: A-004\r\n\r\nQuestion of record: %s\r\nYour answer: %s\r\n\r\nRULING: No goose may act in an administrative capacity, except during lunch. Your application is refused. You were not meant to apply.\r\n", questions["geese"].text, m.Answers["geese"])
	case "livestock":
		return "LIVESTOCK_FINAL_FINAL.txt", fmt.Sprintf("RECORD OF TEMPORARY RUMINANTS\r\n\r\nOwner's declared experience with livestock: %s\r\nWitness statement on file: you were in Hamburg.\r\n\r\nDo not reopen this file with the door unlocked.\r\n", m.Answers["livestock"])
	case "bean-inspection":
		return "BEAN-INTERFERENCE.txt", "OFFICE OF LOAD-BEARING LEGUMES\r\n\r\nThree deliberate contacts with the structural bean were recorded.\r\nThe structure remains sound. Its trust in you does not.\r\n"
	case "department":
		return "DEPARTMENT_CHARTER.txt", fmt.Sprintf("DEPARTMENT CHARTER\r\n\r\nName entered into the minutes: %s\r\nStaff: one.\r\nDuties: disputed.\r\nThe department has been dissolved for conducting official business.\r\n", m.Answers["department"])
	case "planning":
		return "PLANNING_NOTICE.txt", fmt.Sprintf("REVISED PLANNING NOTICE\r\n\r\nThe hat is %s. Objections must be filed both before and after the notice exists.\r\n", m.Answers["colour"])
	default:
		return "INCIDENT_004.txt", "INCIDENT 004\r\n\r\nA window of approximately ordinary size was found in the vicinity of this computer. The occupant claims it had always been there. Statement disputed.\r\n"
	}
}

func homeData(config string) string { return filepath.Join(config, "Unauthorised Occupant") }
func plainFile(name string) bool {
	return name != "" && name != "." && name != ".." && !strings.ContainsAny(name, "/\\:\x00") && filepath.Base(name) == name
}

var novel = []string{
	"Chapter 1. The horse was waiting for a train. The train was waiting for planning permission.",
	"Chapter 2. Nobody in the village would admit to owning the second sky.",
	"Chapter 3. The inspector arrived wearing a smaller inspector.",
	"Chapter 4. They replaced the bridge with a sign describing the bridge.",
	"Chapter 5. We heard the kettle practising my voice. We left it to finish.",
	"Chapter 6. The horse was eventually allowed to travel as hand luggage.",
}
