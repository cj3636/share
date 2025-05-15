package main

import (
	"hash/fnv"
	"math/rand"
	"strings"
	"unicode"
)

var (
	left = [...]string{
		"admiring", "adoring", "affectionate", "agitated", "amazing", "angry",
		"awesome", "beautiful", "blissful", "bold", "boring", "brave", "busy",
		"charming", "clever", "cool", "compassionate", "competent", "condescending",
		"confident", "cranky", "crazy", "dazzling", "determined", "distracted",
		"dreamy", "eager", "ecstatic", "elastic", "elated", "elegant", "eloquent",
		"epic", "exciting", "fervent", "festive", "flamboyant", "focused", "friendly",
		"frosty", "funny", "gallant", "gifted", "goofy", "gracious", "great", "happy",
		"hardcore", "heuristic", "hopeful", "hungry", "infallible", "inspiring",
		"interesting", "intelligent", "jolly", "jovial", "keen", "kind", "laughing",
		"loving", "lucid", "magical", "mystifying", "modest", "musing", "naughty",
		"nervous", "nice", "nifty", "nostalgic", "objective", "optimistic", "peaceful",
		"pedantic", "pensive", "practical", "priceless", "quirky", "quizzical",
		"recursing", "relaxed", "reverent", "romantic", "sad", "serene", "sharp",
		"silly", "sleepy", "stoic", "strange", "stupefied", "suspicious", "sweet",
		"tender", "thirsty", "trusting", "unruffled", "upbeat", "vibrant", "vigilant",
		"vigorous", "wizardly", "wonderful", "xenodochial", "youthful", "zealous", "zen",
	}

	right = strings.Fields(`sloth otter puffin wombat jaguar platypus dolphin bear rabbit moose panda bat cat dog lizard fox mouse squirrel emu sheep goat cow tiger turtle starfish pelican newt frog whale pig chicken raccoon turtle monkey lemur eel cobra mongoose deer snail swan turtle lobster beaver ant owl puma flamingo marmoset yak crow goose horse seahorse shrimp walrus goat`)
)

// RandomNameFriendly generates a readable, adjective+animal-style name.
func RandomNameFriendly(seedString string) string {
	h := fnv.New32a()
	h.Write([]byte(seedString))
	seed := int64(h.Sum32())
	src := rand.New(rand.NewSource(seed))

begin:
	l := left[src.Intn(len(left))]
	r := right[src.Intn(len(right))]
	if l[0] != r[0] {
		goto begin
	}
	return l + r
}

// RandomNameNum generates a numeric string of specified length (max 8).
func RandomNameNum(seedString string, length int) string {
	if length > 8 {
		length = 8
	}
	h := fnv.New32a()
	h.Write([]byte(seedString))
	seed := int64(h.Sum32())
	src := rand.New(rand.NewSource(seed))

	out := strings.Builder{}
	for i := 0; i < length; i++ {
		out.WriteByte('0' + byte(src.Intn(10)))
	}
	return out.String()
}

// RandomNameTxt generates a lowercase alphabetic string of specified length (max 8).
func RandomNameTxt(seedString string, length int) string {
	if length > 8 {
		length = 8
	}
	h := fnv.New32a()
	h.Write([]byte(seedString))
	seed := int64(h.Sum32())
	src := rand.New(rand.NewSource(seed))

	letters := "abcdefghijklmnopqrstuvwxyz"
	out := strings.Builder{}
	for i := 0; i < length; i++ {
		out.WriteByte(letters[src.Intn(len(letters))])
	}
	return out.String()
}

// CleanName forces lowercase and strips all but a-z, 0-9, dash, underscore, and period.
func CleanName(name string) string {
	var cleaned strings.Builder
	for _, r := range strings.ToLower(name) {
		if r > unicode.MaxASCII {
			continue
		}
		if (r >= 'a' && r <= 'z') || (r >= '0' && r <= '9') || r == '-' || r == '_' || r == '.' {
			cleaned.WriteRune(r)
		}
	}
	return cleaned.String()
}

// RandomName is the wrapper dispatcher for txt / num / name (friendly) modes.
func RandomName(seedString string, mode interface{}, length ...int) string {
	modeStr := ""
	if s, ok := mode.(string); ok {
		modeStr = strings.ToLower(s)
	} else if i, ok := mode.(int); ok {
		switch i {
		case 0:
			modeStr = "txt"
		case 1:
			modeStr = "num"
		case 2:
			modeStr = "name"
		}
	}
	n := 8
	if len(length) > 0 {
		if length[0] > 0 && length[0] <= 8 {
			n = length[0]
		}
	}

	switch modeStr {
	case "txt":
		return RandomNameTxt(seedString, n)
	case "num":
		return RandomNameNum(seedString, n)
	case "name":
		return RandomNameFriendly(seedString)
	default:
		return RandomNameTxt(seedString, n)
	}
}
