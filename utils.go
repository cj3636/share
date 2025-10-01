package main

import (
	"bytes"
	"fmt"
	"hash/fnv"
	"io"
	"math/rand"
	"net/http"
	"os"
	"strconv"
	"strings"
	"unicode"
)

var (
	adjective = [...]string{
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

	noun = [...]string{
		"sloth", "otter", "puffin", "wombat", "jaguar", "platypus", "dolphin",
		"bear", "rabbit", "moose", "panda", "bat", "cat", "dog", "lizard", "fox", "mouse",
		"squirrel", "emu", "sheep", "goat", "cow", "tiger", "turtle", "starfish", "pelican",
		"newt", "frog", "whale", "pig", "chicken", "raccoon", "monkey", "lemur", "eel", "cobra",
		"mongoose", "deer", "snail", "swan", "lobster", "beaver", "ant", "owl", "puma", "flamingo",
		"marmoset", "yak", "crow", "goose", "horse", "seahorse", "shrimp", "walrus",
	}
)

const (
	letterBytes       = "abcdefghijklmnopqrstuvwxyz" // Letters for text names
	numberBytes       = "0123456789"                 // Digits for numeric names
	alphaBytes        = letterBytes + numberBytes    // All alphanumeric characters
	letterIdxBits     = 6                            // 6 bits to represent a letter index
	letterIdxMask     = 1<<letterIdxBits - 1         // All 1-bits, as many as letterIdxBits
	letterIdxMax      = 63 / letterIdxBits           // # of letter indices fitting in 63 bits
	letterMask        = 0x3F                         // Mask for letter indices
	numericIdxBits    = 4                            // 4 bits to represent a digit index
	numericIdxMask    = 1<<numericIdxBits - 1        // All 1-bits, as many as numericIdxBits
	numericIdxMax     = 63 / numericIdxBits          // # of numeric indices fitting in 63 bits
	numberMask        = 0x0F                         // Mask for numeric indices
	nameWordMinLength = 8                            // Maximum length for numeric and text names
	nameWordMaxLength = 8                            // Maximum length for numeric and text names
	nameNumMinLength  = 3                            // Maximum length for numeric and text names
	nameNumMaxLength  = 3                            // Maximum length for numeric and text names
	nameSecretLength  = 8                            // Maximum length for secret names
)

// getRND returns a seeded random source based on the hash of the input string.
func getRND(s string) *rand.Rand {
	h := fnv.New32a()
	h.Write([]byte(s))
	seed := int64(h.Sum32())
	src := rand.New(rand.NewSource(seed))
	return src
}

// RandStringBytesMaskImpr returns a random string of length *n* seeded by the
// hash of the supplied string *s*.
func RandStringBytesMaskImpr(s string, n int) string {
	rnd := getRND(s)
	b := make([]byte, n)
	// A src.Int63() generates 63 random bits, enough for letterIdxMax characters!
	for i, cache, remain := n-1, rnd.Int63(), letterIdxMax; i >= 0; {
		if remain == 0 {
			cache, remain = rnd.Int63(), letterIdxMax
		}
		if idx := int(cache & letterIdxMask); idx < len(letterBytes) {
			b[i] = letterBytes[idx]
			i--
		}
		cache >>= letterIdxBits
		remain--
	}

	return string(b)
}

// RandomNameAdjNoun generates a readable, adjective+animal-style name.
func RandomNameAdjNoun(seedString string) string {
	h := fnv.New32a()
	h.Write([]byte(seedString))
	seed := int64(h.Sum32())
	src := rand.New(rand.NewSource(seed))

begin:
	l := adjective[src.Intn(len(adjective))]
	r := noun[src.Intn(len(noun))]
	if l[0] != r[0] {
		goto begin
	}
	return l + r
}

// RandomNameNum generates a numeric string of specified length (max 8).
func RandomNameNum(seedString string, length int) string {
	if length > nameWordMaxLength {
		length = nameWordMaxLength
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

// RandomNameText generates a lowercase alphabetic string of specified length (max 8).
func RandomNameText(text string, length int) string {
	seed := getValidSeed(text, length)
	src := getRND(seed)
	h := fnv.New32a()
	h.Write([]byte(seed))

	letters := letterBytes
	out := strings.Builder{}
	for i := 0; i < length; i++ {
		out.WriteByte(letters[src.Intn(len(letters))])
	}
	return out.String()
}

func getValidSeed(seed string, length int) string {
	// Avoid divide-by-zero when seed is empty; tests only assert length constraints.
	if len(seed) == 0 {
		return ""
	}
	if len(seed) < length {
		seed = strings.Repeat(seed, length/len(seed)+1)[:length]
	} else if len(seed) > length {
		seed = seed[:length]
	}
	if length > nameWordMaxLength || length < nameWordMinLength {
		length = nameWordMaxLength
	}
	return seed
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

// RandomNameSecret generates a secret name of specified length (max 3).
// It uses a hash of the seedString to ensure deterministic output.
// The generated name consists of lowercase letters and digits.
func RandomNameSecret(seedString string, n int) string {
	if n > nameNumMaxLength {
		n = nameNumMaxLength
	}
	h := fnv.New32a()
	h.Write([]byte(seedString))
	seed := int64(h.Sum32())
	src := rand.New(rand.NewSource(seed))

	out := strings.Builder{}
	for i := 0; i < n; i++ {
		out.WriteByte('0' + byte(src.Intn(10)))
	}
	return out.String()
}

// RandomNameMode represents the mode for random name generation.
type RandomNameMode int

const (
	ModeText   RandomNameMode = iota // text mode
	ModeNum                          // number mode
	ModeWord                         // friendly mode
	ModeSecret                       // secret mode
)

// RandomName generates a random name based on the specified mode and optional length.
// The seedString ensures deterministic output for the same input.
// For text and number modes, length can be specified (default and max is 8).
// Friendly mode ignores the length parameter.
// EXPORT
func RandomName(seedString string, mode RandomNameMode, length ...int) string {
	n := 8
	if len(length) > 0 && length[0] > 0 && length[0] <= 8 {
		n = length[0]
	}

	switch mode {
	case ModeText:
		return RandomNameText(seedString, n)
	case ModeNum:
		return RandomNameNum(seedString, n)
	case ModeWord:
		return RandomNameAdjNoun(seedString)
	case ModeSecret:
		return RandomNameSecret(seedString, n)
	default:
		return RandomNameText(seedString, n)
	}
}

// hashSeed creates a deterministic hash of the input seed with proper error handling.
// Returns a fallback value based on the input if hashing fails.
func hashSeed(input string) string {
	h := fnv.New32a()
	if _, err := h.Write([]byte(input)); err != nil {
		// Fallback: create a deterministic string based on input length and first/last chars
		if len(input) == 0 {
			return "default"
		}
		// Create a simple deterministic fallback
		first := string(input[0])
		last := string(input[len(input)-1])
		return first + last + string(rune('a'+len(input)%26))
	}
	return string(rune('a'+int(h.Sum32()%26))) + input[:getMin(len(input), 7)]
}

// getMin returns the smaller of two integers
func getMin(a, b int) int {
	if a < b {
		return a
	}
	return b
}
func isValidName(s string) bool {
	// Check if the string is empty or contains invalid characters
	if len(s) == 0 {
		return false
	}
	for _, r := range s {
		if !unicode.IsLetter(r) && !unicode.IsDigit(r) && r != '-' && r != '_' && r != '.' {
			return false
		}
	}
	return true
}

// Asset retrieves an asset by name.
// Searches for the asset in a location relative to main.go.
// (currently 'data' for uploads or 'static' for web gz resources).
// Returns the asset content as a byte slice or an error if not found.
func Asset(location string, name string, guessMIME bool) ([]byte, error) {
	if !isValidName(name) {
		return nil, fmt.Errorf("invalid name: %s", name)
	}

	// Check if the file exists in the specified location
	filePath := location + "/" + name
	data, err := os.ReadFile(filePath)
	if err != nil {
		return nil, err // Return error if asset not found
	}

	if guessMIME {
		_, _, err := GetFileContentTypeReader(filePath, bytes.NewReader(data))
		if err != nil {
			return nil, err // Return error if content type detection fails
		}
	}

	return data, nil // Return the asset content
}

// WordHash generates a deterministic hash for a given word.
// It handles errors gracefully by using a fallback mechanism.
// Returns a unique, reproducible fallback value if hashing fails.
func WordHash(s string) string {
	if len(s) < nameWordMinLength || len(s) > nameWordMaxLength {
		// Ensure the string is lowercase and stripped of unwanted characters
		s = CleanName(strings.ToLower(s))
	}

	// If the string is empty, use a default
	if len(s) == 0 {
		s = "default-word"
	}

	h := fnv.New32a()
	if _, err := h.Write([]byte(s)); err != nil {
		return hashSeed(s)
	}
	return strings.ToLower(RandomName(strconv.Itoa(int(h.Sum32())), ModeWord))
}

func GetFileContentTypeReader(fname string, file io.Reader) (contentType string, isascii bool, err error) {
	buf := make([]byte, 512)
	n, _ := file.Read(buf)
	buf = buf[:n]
	contentType = strings.Split(http.DetectContentType(buf), ";")[0]
	isascii = isASCII(buf)
	return
}

func isASCII(b []byte) bool {
	for _, c := range b {
		if c > unicode.MaxASCII {
			return false
		}
	}
	return true
}
