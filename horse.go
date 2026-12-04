package main

const (
	horsePreview = "preview"
	horseWitness = "livestock-witness"
	horsePrinter = "ian-printed"
	horseEntry   = 3.2
	horseExit    = 6.0
	horseHold    = 9.5
)

func horsePremise(answer string) string {
	switch answer {
	case "Extensive":
		return "You said you knew horses. Then you'll know there isn't one here."
	case "Some":
		return "You said you knew some horses. You don't know this one."
	case "Legally, no":
		return "You said 'Legally, no.' Keep saying that."
	default:
		return "Before we start: there are no horses on this desktop."
	}
}

func horseBeat(elapsed float64) (progress float64, onScreen, reveal bool) {
	switch {
	case elapsed < horseEntry:
		return 0, false, false
	case elapsed < horseExit:
		return (elapsed - horseEntry) / (horseExit - horseEntry), true, false
	default:
		return 1, false, true
	}
}

func (m *Memory) bookHorse(e Event) bool {
	if e.Arg == horsePreview || m.Horses <= 0 {
		return false
	}
	m.Horses--
	return true
}
