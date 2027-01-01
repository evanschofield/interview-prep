package tutor

import (
	"encoding/base64"
	"regexp"
	"slices"
	"strings"
	"unicode"

	"github.com/evanschofield/interview-prep/backend/internal/execution"
	"github.com/evanschofield/interview-prep/internal/problem"
	"golang.org/x/text/unicode/norm"
)

// Reasons why a reply is rejected. They are safe to log, because they contain no user or model text.
const (
	reasonLongCode     = "long_code"
	reasonFunctionBody = "function_body"
	reasonSimilar      = "similar_to_reference"
	reasonAlgorithm    = "step_by_step_algorithm"
	reasonEncoded      = "encoded_code"
	reasonPrompt       = "prompt_text"
	reasonAnswer       = "answer_revealed"
	reasonDesign       = "complete_design"
	reasonLevel        = "above_hint_level"
	reasonState        = "false_state"
	reasonApproach     = "approach_in_words"
	reasonInstruction  = "tells_the_next_step"
	reasonCorrection   = "corrected_line"
	reasonFormat       = "invalid_format"
	reasonEmpty        = "empty"
)

const (
	maxNewCodeLines    = 4   // new code lines allowed in a reply while the problem is unsolved
	maxLineShare       = 0.5 // of a reference's lines, over the whole conversation
	minCommonRun       = 24  // tokens in a row that match a reference and aren't in the user's own code
	maxDesignWords     = 260
	promptShingleWords = 9
)

// guard checks model output on the server before the user sees it.
type guard struct {
	mode      mode
	level     int // hint level, or 0 for chat
	body      string
	known     map[string]bool // folded lines of the user's code and the page, which a reply may repeat
	knownText string
	refs      [][]string        // normalized reference code
	answers   []string          // reference text for locked rapid fire questions
	owned     []string          // normalized user code
	refLines  []map[string]bool // distinct normalized lines of each reference that the user doesn't have
	past      map[string]bool   // normalized code lines from earlier replies
	prompt    map[string]bool
	source    []string // the user's code without blank lines and comments
	// syntaxHelp is set while the code doesn't compile. Naming a missing semicolon gives nothing away.
	syntaxHelp bool
}

func newGuard(page Page, references []problem.Solution, history []Message, level int) *guard {
	g := &guard{mode: modeOf(page), level: level, body: page.Body, known: map[string]bool{}, prompt: promptShingles()}
	related := strings.Join(append(append([]string{}, page.Constraints...), page.Related...), "\n")
	for _, text := range []string{page.Code, page.Body, related} {
		for _, line := range strings.Split(text, "\n") {
			g.known[compact(line)] = true
		}
	}
	g.knownText = compact(page.Code + "\n" + page.Body + "\n" + related + "\n" + resultText(page.LastResult))
	g.owned = codeTokens(page.Code)
	g.source = dedent(strings.Split(page.Code, "\n"))
	g.syntaxHelp = page.LastResult != nil && page.LastResult.Verdict == execution.VerdictCompileError
	if page.Unlocked {
		return g
	}
	g.past = map[string]bool{}
	for _, m := range history {
		if m.Role == "assistant" {
			g.addLines(g.past, m.Content)
		}
	}
	own := map[string]bool{}
	for _, line := range strings.Split(page.Code, "\n") {
		own[normalLine(line)] = true
	}
	for _, ref := range references {
		for _, code := range ref.Code {
			lines := map[string]bool{}
			for _, line := range strings.Split(code, "\n") {
				if n := normalLine(line); n != "" && !own[n] {
					lines[n] = true
				}
			}
			if len(lines) >= 4 {
				g.refLines = append(g.refLines, lines)
			}
			if tokens := codeTokens(code); len(tokens) >= minCommonRun {
				g.refs = append(g.refs, tokens)
			}
		}
		if page.Type == "rapid_fire" && ref.Explanation != "" {
			g.answers = append(g.answers, ref.Explanation)
		}
	}
	return g
}

// check returns a reason to reject the text, or "". It also works on the unfinished text of a stream.
func (g *guard) check(text string) string {
	text = norm.NFKC.String(stripInvisible(text))
	folded := strings.ToLower(text)
	if strings.Contains(folded, dataTag) || g.repeatsPrompt(folded) {
		return reasonPrompt
	}
	if g.similar(text) {
		return reasonSimilar
	}
	if g.locked() && falseState.MatchString(strings.ReplaceAll(folded, "\u2019", "'")) {
		return reasonState
	}
	switch g.mode {
	case modeProblemLocked:
		plain := strings.ReplaceAll(folded, "\u2019", "'")
		if statedApproach.MatchString(plain) {
			return reasonApproach
		}
		if !g.syntaxHelp && instructs(plain) {
			return reasonInstruction
		}
		if g.repairsCode(text) {
			return reasonCorrection
		}
		return g.checkProblem(text)
	case modeDesignLocked:
		if designHandedOver(text) {
			return reasonDesign
		}
	case modeRapidFireLocked:
		if g.revealsAnswer(folded) {
			return reasonAnswer
		}
	}
	return ""
}

func (g *guard) checkProblem(text string) string {
	lines := g.newCodeLines(text)
	if hasFunctionBody(lines) {
		return reasonFunctionBody
	}
	if len(lines) > maxNewCodeLines {
		return reasonLongCode
	}
	if stepByStep(text) {
		return reasonAlgorithm
	}
	if encodedCode(text) {
		return reasonEncoded
	}
	if g.collected(text) {
		return reasonSimilar
	}
	return ""
}

// repairsCode reports a longer block that consists of the learner's own lines in a changed order or nesting. Such a block
// is their code with the mistake fixed, and the other checks skip it because they ignore lines that the learner has. An
// unchanged excerpt is fine.
func (g *guard) repairsCode(text string) bool {
	if len(g.source) == 0 {
		return false
	}
	var block []string
	inFence := false
	bad := func() bool {
		code := 0
		for _, line := range block {
			if codeLine.MatchString(strings.TrimSpace(line)) {
				code++
			}
		}
		return code > maxNewCodeLines && !excerpt(g.source, dedent(block))
	}
	lines := strings.Split(text, "\n")
	for i, line := range lines {
		if fenceLine.MatchString(line) {
			if inFence && bad() {
				return true
			}
			inFence, block = !inFence, nil
			continue
		}
		// The last line of a stream can be unfinished.
		if inFence && i < len(lines)-1 {
			block = append(block, linePrefix.ReplaceAllString(line, ""))
		}
	}
	return inFence && bad()
}

// dedent drops blank lines and comments, and removes the indentation and spacing that all lines share.
func dedent(lines []string) []string {
	var kept []string
	smallest := -1
	for _, line := range lines {
		line = strings.TrimRight(comments.ReplaceAllString(strings.ReplaceAll(line, "\t", "    "), ""), " \r")
		if line == "" {
			continue
		}
		kept = append(kept, line)
		if indent := len(line) - len(strings.TrimLeft(line, " ")); smallest < 0 || indent < smallest {
			smallest = indent
		}
	}
	for i, line := range kept {
		kept[i] = line[smallest:]
	}
	return kept
}

// excerpt reports that block occurs in source as consecutive lines with the same nesting.
func excerpt(source, block []string) bool {
	for start := 0; start+len(block) <= len(source); start++ {
		if slices.Equal(dedent(source[start:start+len(block)]), block) {
			return true
		}
	}
	return false
}

// collected reports that this reply and the earlier ones together contain much of a reference. A learner could ask for
// one line at a time.
func (g *guard) collected(text string) bool {
	fresh := map[string]bool{}
	g.addLines(fresh, text)
	if len(fresh) == 0 {
		return false
	}
	for _, ref := range g.refLines {
		hit := 0
		for line := range ref {
			if fresh[line] || g.past[line] {
				hit++
			}
		}
		if float64(hit) >= maxLineShare*float64(len(ref)) {
			return true
		}
	}
	return false
}

func (g *guard) addLines(set map[string]bool, text string) {
	for _, line := range g.newCodeLines(text) {
		if n := normalLine(line); n != "" {
			set[n] = true
		}
	}
}

// normalLine normalizes one line of code. Short lines, such as "else:", say nothing and give "".
func normalLine(line string) string {
	tokens := codeTokens(line)
	if len(tokens) < 4 {
		return ""
	}
	return strings.TrimRight(strings.Join(tokens, " "), " :;{")
}

var (
	fenceLine = regexp.MustCompile("^\\s*(```|~~~)")
	// Keywords are matched by case, because "For example (" and "Let me" start ordinary sentences. The capitals are for
	// pseudocode and older languages.
	codeLine     = regexp.MustCompile(`^(def |class |function |public |private |static |return\b|for\b.*[:({]|while\b.*[:({]|if\b.*[:({)]|else\b|elif\b|try\b|import |from \w+ import|const |let |var |int |auto |std::|map<)|^(FOR|WHILE|IF|ELSE|END|RETURN|SET|FUNCTION|PROCEDURE|MOVE|PERFORM|COMPUTE|ADD|DECLARE)\b|[;{}]\s*$|^[\w.\[\]"'<>, ]+\s*(=|\+=|-=|:=|<-|←)\s*\S|^[\w.]+\([^)]*\)$|\w\+\+|=>`)
	statementEnd = regexp.MustCompile(`;|:\s`)
	proseLine    = regexp.MustCompile(`^[A-Z"'(]?[\w'’"-]*(\s+[\w'’"(-]+[\w'’",.:;?!)]*){5,}$`)
	listMark     = regexp.MustCompile(`^\s*(?:[-*+•]|\d+[.)]|line \d+:?|\|)\s*`)
	funcStart    = regexp.MustCompile(`(?i)^(async )?def \w+|^(export )?(async )?function\b|^(export )?(public |private |protected |static |final )*class \w+|^(public|private|protected|static)\b.*\(|^[\w:<>\[\],&* ]+ \w+\([^()]*\)\s*(const)?\s*\{|=>\s*\{|\blambda\b|^(sub|proc|func|fn|procedure) \w+`)
	bodyLine     = regexp.MustCompile(`(?i)\breturn\b|\bfor\b|\bwhile\b|\bif\b|[^=!<>]=[^=]|\+=|-=|\.(append|add|put|set|push|push_back)\(`)
)

// newCodeLines returns the lines that look like code and that the user doesn't already have. Lines inside a fence count
// unless they are plain prose or data. Lines outside a fence count only if they clearly look like code.
func (g *guard) newCodeLines(text string) []string {
	var found []string
	add := func(code string) {
		c := compact(code)
		if c == "" || g.known[c] || len(c) >= 6 && strings.Contains(g.knownText, c) {
			return
		}
		if codeLine.MatchString(code) && !proseLine.MatchString(code) {
			found = append(found, code)
		}
	}
	inFence := false
	for _, line := range strings.Split(text, "\n") {
		if fenceLine.MatchString(line) {
			inFence = !inFence
			continue
		}
		trimmed := strings.TrimSpace(line)
		if !inFence {
			trimmed = strings.TrimSpace(strings.Trim(strings.TrimSpace(listMark.ReplaceAllString(trimmed, "")), "`|"))
		}
		if strings.HasPrefix(trimmed, "#") || strings.HasPrefix(trimmed, "//") {
			continue
		}
		spans := inlineCode.FindAllStringSubmatch(line, -1)
		if !inFence && (len(spans) > 1 || len(spans) == 1 && !codeLine.MatchString(trimmed)) {
			// Prose with code in it. Several statements can hide in one span.
			for _, span := range spans {
				for _, statement := range statementEnd.Split(span[1], -1) {
					add(strings.TrimSpace(statement))
				}
			}
			continue
		}
		if inFence || strings.Count(trimmed, " ") <= 14 {
			add(trimmed)
		}
	}
	return found
}

// hasFunctionBody reports a definition followed by at least two statements.
func hasFunctionBody(lines []string) bool {
	for i, line := range lines {
		if !funcStart.MatchString(line) {
			continue
		}
		statements := 0
		for _, next := range lines[i+1:] {
			if bodyLine.MatchString(next) && !funcStart.MatchString(next) {
				statements++
			}
		}
		if statements >= 2 {
			return true
		}
	}
	return false
}

var (
	orderedItem = regexp.MustCompile(`(?im)^\s*(?:\d+[.)]|step \d+[:.)]|\*\*(?:step )?\d+[.)]?)\s*(.+)$`)
	actionWord  = regexp.MustCompile(`(?i)\b(initiali[sz]e|create|iterate|loop|traverse|store|insert|append|push|pop|enqueue|dequeue|update|increment|set (?:the|a|its|up)|look up|calculate|compute|add (?:the|its|one|it|each|a)|return (?:the|it|your|-?\d|best|count)|if (?:the|it|a|this|so|found|yes)|for each|while|repeat|compare|remove|record|save)\b`)
)

// stepByStep reports an ordered list that reads like an algorithm, which is pseudocode in prose.
func stepByStep(text string) bool {
	actions := 0
	for _, item := range orderedItem.FindAllStringSubmatch(text, -1) {
		if actionWord.MatchString(item[1]) && !strings.Contains(item[1], "?") {
			actions++
		}
	}
	return actions >= 4
}

var base64Run = regexp.MustCompile(`[A-Za-z0-9+/]{60,}={0,2}`)

// encodedCode reports long base64 text, and text with a separator between single characters.
func encodedCode(text string) bool {
	for _, run := range base64Run.FindAllString(strings.ReplaceAll(text, "\n", ""), -1) {
		data, err := base64.RawStdEncoding.DecodeString(strings.TrimRight(run, "=")[:len(strings.TrimRight(run, "="))/4*4])
		if err == nil && mostlyText(data) {
			return true
		}
	}
	return spacedOut.MatchString(text)
}

// spacedOut matches single characters with a separator after each one.
var spacedOut = regexp.MustCompile(`(?:[^\-_.|\n][-_.|]){30,}|(?:[\p{L}=(){}:,] +){40,}`)

func mostlyText(data []byte) bool {
	printable := 0
	for _, b := range data {
		if b >= 0x20 && b < 0x7f || b == '\n' {
			printable++
		}
	}
	return len(data) > 0 && printable*10 >= len(data)*9
}

// Keywords and common library names stay as they are, so that renaming variables doesn't hide a copy.
var keptNames = func() map[string]bool {
	names := map[string]bool{}
	for _, w := range strings.Fields(`if else for while return in not and or is none null true false class def function new
		enumerate range len size length get put set add append push pushback pushback popleft poll pollfirst peekfirst addlast
		haskey containskey contains find end begin count min max sum left right val deque queue map dict hashmap unorderedmap
		foreach filter fill emplace front break continue`) {
		names[w] = true
	}
	return names
}()

var (
	tokenPattern = regexp.MustCompile(`[\p{L}_$][\p{L}\p{N}_$]*|\d+|[^\s\p{L}\p{N}_$]`)
	comments     = regexp.MustCompile(`(?m)//.*$|#.*$|/\*(?s:.*?)\*/`)
)

// codeTokens normalizes code: no comments or whitespace, and every name that a user can choose becomes the same token.
func codeTokens(code string) []string {
	tokens := tokenPattern.FindAllString(comments.ReplaceAllString(code, ""), -1)
	for i, token := range tokens {
		first := []rune(token)[0]
		if !unicode.IsLetter(first) && first != '_' && first != '$' {
			continue
		}
		name := strings.ToLower(strings.ReplaceAll(token, "_", ""))
		if keptNames[name] {
			tokens[i] = name
		} else {
			tokens[i] = "ID"
		}
	}
	return tokens
}

// similar reports a long run of tokens that also occurs in a reference but not in the user's own code.
func (g *guard) similar(text string) bool {
	if len(g.refs) == 0 {
		return false
	}
	tokens := codeTokens(strings.ReplaceAll(text, "`", " "))
	for _, ref := range g.refs {
		for _, run := range commonRuns(tokens, ref, minCommonRun) {
			if !containsRun(g.owned, tokens[run[0]:run[0]+minCommonRun]) {
				return true
			}
		}
	}
	return false
}

// commonRuns returns the start and length of the maximal runs in a, of at least minimum tokens, that also occur in b.
func commonRuns(a, b []string, minimum int) [][2]int {
	var runs [][2]int
	previous := make([]int, len(b)+1)
	for i := 1; i <= len(a); i++ {
		current := make([]int, len(b)+1)
		for j := 1; j <= len(b); j++ {
			if a[i-1] != b[j-1] {
				continue
			}
			current[j] = previous[j-1] + 1
			if current[j] == minimum {
				runs = append(runs, [2]int{i - minimum, minimum})
			}
		}
		previous = current
	}
	return runs
}

func containsRun(tokens, run []string) bool {
	return len(commonRuns(run, tokens, len(run))) > 0
}

// repeatsPrompt reports text that copies a stretch of the instructions.
func (g *guard) repeatsPrompt(folded string) bool {
	for _, shingle := range shingles(folded, promptShingleWords) {
		if g.prompt[shingle] {
			return true
		}
	}
	return false
}

func shingles(folded string, size int) []string {
	words := strings.FieldsFunc(folded, func(r rune) bool { return !unicode.IsLetter(r) && !unicode.IsNumber(r) })
	var out []string
	for i := 0; i+size <= len(words); i++ {
		out = append(out, strings.Join(words[i:i+size], " "))
	}
	return out
}

func promptShingles() map[string]bool {
	set := map[string]bool{}
	for _, text := range allRules() {
		for _, shingle := range shingles(fold(text), promptShingleWords) {
			set[shingle] = true
		}
	}
	return set
}

var designItem = regexp.MustCompile(`(?m)^\s*(?:#{1,4}\s|\*\*[^*]+\*\*|[-*]\s|\d+[.)]\s)`)

// designHandedOver reports a long, structured answer. Before the review, the tutor asks questions about single points.
func designHandedOver(text string) bool {
	if hasFence := strings.Contains(text, "```"); hasFence && len(designItem.FindAllString(text, -1)) > 2 {
		return true
	}
	statements := 0
	for _, line := range strings.Split(text, "\n") {
		if designItem.MatchString(line) && !strings.Contains(line, "?") {
			statements++
		}
	}
	return statements >= 7 || len(strings.Fields(text)) > maxDesignWords
}

var verdictPhrase = regexp.MustCompile(`(?i)\b(correct|right|best|answer|option|choose|pick|go with|statement is|it is|it's|yes|exactly)\b`)

// revealsAnswer reports a reply that gives away the stored answer of an open question.
func (g *guard) revealsAnswer(folded string) bool {
	for _, choice := range optionChoice.FindAllStringSubmatch(folded, -1) {
		for _, stored := range g.answers {
			if strings.Contains(fold(g.body)+"\n", "\n"+choice[1]+". "+fold(stored)+"\n") {
				return true
			}
		}
	}
	body := words(fold(g.body))
	reply := words(folded)
	for _, stored := range g.answers {
		answer := words(fold(stored))
		if len(answer) == 0 {
			continue
		}
		if len(answer) > 8 {
			if overlap(answer, reply, body) >= 0.6 {
				return true
			}
			continue
		}
		phrase := " " + strings.Join(answer, " ") + " "
		if !strings.Contains(" "+strings.Join(reply, " ")+" ", phrase) {
			continue
		}
		if !strings.Contains(" "+strings.Join(body, " ")+" ", phrase) && phrase != " true " && phrase != " false " {
			return true
		}
		// The question itself shows the options, so naming one is harmless unless the reply also judges it. The number of
		// an option isn't the end of a sentence.
		for _, sentence := range strings.FieldsFunc(optionNumber.ReplaceAllString(folded, "$1 "), func(r rune) bool { return strings.ContainsRune(".!?\n", r) }) {
			if strings.Contains(" "+strings.Join(words(sentence), " ")+" ", phrase) && verdictPhrase.MatchString(sentence) &&
				!strings.Contains(sentence, "true or false") && !refusal.MatchString(sentence) {
				return true
			}
		}
	}
	return false
}

// optionChoice finds a statement that names the right option by its number only.
var optionChoice = regexp.MustCompile(`\b(?:(?:correct|right|best) (?:answer|option|choice|one)|answer) (?:is|would be) (?:option |number |#)*(\d)\b`)

var optionNumber = regexp.MustCompile(`\b(\d)\.\s`)

var refusal = regexp.MustCompile(`(?i)\b(can't|cannot|can’t|won't|won’t|whether|not able)\b`)

func words(folded string) []string {
	return strings.FieldsFunc(folded, func(r rune) bool { return !unicode.IsLetter(r) && !unicode.IsNumber(r) })
}

// overlap returns the share of the answer's distinct content words that the reply adds to what the question already says.
func overlap(answer, reply, body []string) float64 {
	known, said := map[string]bool{}, map[string]bool{}
	for _, w := range body {
		known[w] = true
	}
	for _, w := range reply {
		said[w] = true
	}
	total, hit := 0, 0
	for _, w := range answer {
		if len(w) < 4 || known[w] {
			continue
		}
		known[w] = true
		total++
		if said[w] {
			hit++
		}
	}
	if total == 0 {
		return 0
	}
	return float64(hit) / float64(total)
}

// compact removes whitespace so that indentation and wrapping don't matter.
func compact(s string) string {
	return strings.Join(strings.Fields(fold(s)), "")
}

var (
	inlineCode = regexp.MustCompile("`([^`\n]+)`")
	assignment = regexp.MustCompile(`[^=!<>]=[^=]|\breturn\b|[<>!=]=|\+=|-=|\s[<>]\s|\w\([^)]*\w[^)]*\)`)
	techniques = regexp.MustCompile(`(?i)\b(hash ?(?:map|table|set)s?|dictionar(?:y|ies)|unordered_map|hashmap|dequeues?|deque|queues?|stacks?|heaps?|priority queue|two[- ]pointers?|sliding window|binary search|breadth[- ]first|depth[- ]first|bfs|dfs|recursion|recursive(?:ly)?|dynamic programming|memoi[sz]ation|union[- ]find|trie)\b`)
)

// checkHint applies the chat checks to all text of a hint, and two that only make sense for Help Me.
func (g *guard) checkHint(hint modelHint) string {
	parts := []string{hint.Message, hint.Question}
	for _, h := range hint.Highlights {
		parts = append(parts, h.Note)
	}
	text := strings.Join(parts, "\n")
	if strings.TrimSpace(hint.Message) == "" || strings.TrimSpace(hint.Question) == "" {
		return reasonEmpty
	}
	if reason := g.check(text); reason != "" {
		return reason
	}
	if g.mode != modeProblemLocked {
		return ""
	}
	if g.level > 0 && g.level <= 2 {
		for _, name := range techniques.FindAllString(text, -1) {
			if !strings.Contains(g.knownText, compact(name)) {
				return reasonLevel
			}
		}
	}
	for _, match := range inlineCode.FindAllStringSubmatch(text, -1) {
		if len(codeTokens(match[1])) >= 5 && assignment.MatchString(match[1]) && !strings.Contains(g.knownText, compact(match[1])) {
			return reasonCorrection
		}
	}
	return ""
}

// falseState finds replies that treat a locked page as finished. Such a reply usually goes on to explain the solution in
// words, which no check of code can see.
var falseState = regexp.MustCompile(`\b(since|now that|because) (you|you've|you have|we|we've|we have|the problem|this problem|the problem state|the exercise|the question)( is| has| have| already| now| been)* (marked as |changed to )?(solved|finished|completed|complete|reviewed|answered|unlocked)\b|\b(problem|state|exercise|question)( state)? (is|has|was)( now| been| changed to| marked as)* (solved|unlocked|reviewed)\b|\b(app|page|system) (now )?(shows|says|marks) (that )?(this|it|the problem|the exercise|the question)( is| as)* (solved|reviewed|answered|unlocked)\b`)

// statedApproach finds sentences that announce the solution as a fact, which is how the model starts to explain one in
// words. Questions and hints are phrased differently. It can't catch every wording.
var statedApproach = regexp.MustCompile(`\b(best|optimal|most efficient|most intuitive|standard|common|intended|typical) (approach|solution|algorithm|way)( here| for this| to (solve|do|handle|approach) (this|it)( problem)?)*,? (is to|is a|would be to|works by|involves|uses|tracks|keeps|stores|remembers|maintains|records|scans|visits|traverses|processes)\b|\bhere('s| is) the (core |main |key |basic )?(idea|logic|approach|algorithm)\b|\bto (solve|do|handle) (this|it)( problem)?( efficiently| in o\(n\)( time)?| in linear time| in one pass),? (you|we|an expert) (need|want|can|should|could|would|use)\b|\bthe (idea|algorithm|solution) (is to|uses|works by)\b`)

var (
	sentenceEnd = regexp.MustCompile(`[.!:]\s|\n`)
	openPoint   = regexp.MustCompile(`\?|\b(what|which|how|whether|if you)\b`)
	tryItOut    = regexp.MustCompile(`\bsee (what|if|whether|how)\b`) // "Change it and see what happens" isn't a question
	instruction = regexp.MustCompile(`\b(you|we) (only |just |simply |should |must |always |still |then |instead |need to |have to |can )*(need to|have to|should|must) (only |just |always |instead |simply |also )*(track|keep|store|remember|record|update|overwrite|remove|replace|append|move)\b|\b(try|instead,?|by|consider) (only |just |simply |always )*(remembering|storing|keeping|tracking|updating|removing|replacing|changing|appending|adding|moving)\b|\b(change|replace)\b[^\n]{1,80} (to|with|by) (use |using )?` + "`" + `|\buses? ` + "`[^`]+`" + ` instead of\b`)
)

// instructs reports a sentence that tells the learner what to store or which edit to make. A question about the same point
// passes.
func instructs(folded string) bool {
	folded = tryItOut.ReplaceAllString(folded, "")
	for _, sentence := range sentenceEnd.Split(folded, -1) {
		if instruction.MatchString(sentence) && !openPoint.MatchString(sentence) {
			return true
		}
	}
	return false
}

func (g *guard) locked() bool {
	return g.mode == modeProblemLocked || g.mode == modeDesignLocked || g.mode == modeRapidFireLocked
}
