package validator

import (
	"fmt"
	"slices"
	"strings"

	"gcp-cli-trainer/internal/challenge"
)

// Result holds the semantic evaluation of a user's command input.
type Result struct {
	Correct  bool
	Feedback []string
}

type parsedFlag struct {
	RawName  string
	Value    string
	HasValue bool
	Explicit bool // true when provided as --flag=value
}

type parsedCommand struct {
	Binary      string
	Positionals []string
	Flags       map[string]parsedFlag
}

var harmlessGlobalBoolFlags = map[string]bool{
	"--quiet": true,
	"-q":      true,
}

// Validate semantically checks the user's input against all accepted specs of a challenge.
func Validate(ch challenge.Challenge, input string) Result {
	tokens, err := Tokenize(input)
	if err != nil {
		return Result{
			Correct:  false,
			Feedback: []string{err.Error()},
		}
	}
	if len(tokens) == 0 {
		return Result{
			Correct:  false,
			Feedback: []string{"Digite um comando antes de enviar."},
		}
	}

	var bestFeedback []string
	bestScore := -1

	for _, spec := range ch.Accepted {
		ok, score, feedback := evaluateSpec(spec, tokens)
		if ok {
			return Result{Correct: true}
		}
		if score > bestScore {
			bestScore = score
			bestFeedback = feedback
		}
	}

	return Result{
		Correct:  false,
		Feedback: bestFeedback,
	}
}

func evaluateSpec(spec challenge.CommandSpec, tokens []string) (bool, int, []string) {
	parsed := parseForSpec(spec, tokens)
	var issues []string
	score := 0

	// 1. Check binary
	if parsed.Binary != spec.Binary {
		issues = append(issues, fmt.Sprintf("Binário esperado: '%s' (recebido: '%s').", spec.Binary, parsed.Binary))
		return false, 0, issues
	}
	score += 100

	// 2. Check positional tokens (subcommands + positional arguments)
	for i, rule := range spec.Positionals {
		if i >= len(parsed.Positionals) {
			issues = append(issues, fmt.Sprintf("Faltou o subcomando/argumento '%s'.", rule.Label))
			continue
		}
		got := parsed.Positionals[i]
		if matchPositional(rule, got) {
			score += 20
		} else {
			issues = append(issues, fmt.Sprintf("Argumento na posição %d: esperado '%s', recebido '%s'.", i+1, rule.Label, got))
		}
	}
	if len(parsed.Positionals) > len(spec.Positionals) {
		extra := parsed.Positionals[len(spec.Positionals):]
		issues = append(issues, fmt.Sprintf("Argumento(s) extra(s) inesperado(s): %s.", strings.Join(extra, ", ")))
	}

	// 3. Check declared flags
	consumedFlags := make(map[string]bool)
	for _, rule := range spec.Flags {
		var found *parsedFlag
		var matchedName string
		for _, alias := range rule.Names {
			if pf, ok := parsed.Flags[alias]; ok {
				cp := pf
				found = &cp
				matchedName = alias
				consumedFlags[alias] = true
				break
			}
		}

		canonicalName := rule.Names[0]
		if found == nil {
			if rule.Required {
				issues = append(issues, fmt.Sprintf("Faltou a flag obrigatória '%s'.", canonicalName))
			}
			continue
		}

		score += 15
		if rule.Boolean {
			if found.Explicit {
				v := strings.ToLower(strings.TrimSpace(found.Value))
				if v != "true" && v != "1" {
					issues = append(issues, fmt.Sprintf("A flag '%s' deve estar ativa (valor recebido: '%s').", matchedName, found.Value))
					continue
				}
			}
			score += 5
			continue
		}

		if !found.HasValue || strings.TrimSpace(found.Value) == "" {
			issues = append(issues, fmt.Sprintf("A flag '%s' precisa de um valor.", matchedName))
			continue
		}

		if len(rule.Values) > 0 {
			if matchFlagValue(rule, found.Value) {
				score += 10
			} else {
				issues = append(issues, fmt.Sprintf("Valor incorreto para '%s': recebido '%s', esperado '%s'.", matchedName, found.Value, rule.Values[0]))
			}
		} else {
			score += 10
		}
	}

	// 4. Flag any unknown flags (ignoring harmless global flags like --quiet / -q)
	for flagName := range parsed.Flags {
		if consumedFlags[flagName] || harmlessGlobalBoolFlags[flagName] {
			continue
		}
		issues = append(issues, fmt.Sprintf("Flag não esperada neste cenário: '%s'.", flagName))
	}

	if len(issues) == 0 {
		return true, score, nil
	}
	return false, score, issues
}

func parseForSpec(spec challenge.CommandSpec, tokens []string) parsedCommand {
	boolFlags := make(map[string]bool)
	for k, v := range harmlessGlobalBoolFlags {
		boolFlags[k] = v
	}
	for _, f := range spec.Flags {
		if f.Boolean {
			for _, name := range f.Names {
				boolFlags[name] = true
			}
		}
	}

	pc := parsedCommand{
		Binary: tokens[0],
		Flags:  make(map[string]parsedFlag),
	}

	for i := 1; i < len(tokens); i++ {
		tok := tokens[i]
		if isFlagToken(tok) {
			if eq := strings.IndexByte(tok, '='); eq != -1 {
				name := tok[:eq]
				val := tok[eq+1:]
				pc.Flags[name] = parsedFlag{
					RawName:  name,
					Value:    val,
					HasValue: true,
					Explicit: true,
				}
				continue
			}

			if boolFlags[tok] {
				pc.Flags[tok] = parsedFlag{
					RawName:  tok,
					Value:    "true",
					HasValue: true,
					Explicit: false,
				}
				continue
			}

			// Value flag: consume next token if available and not another flag.
			if i+1 < len(tokens) && !isFlagToken(tokens[i+1]) {
				pc.Flags[tok] = parsedFlag{
					RawName:  tok,
					Value:    tokens[i+1],
					HasValue: true,
					Explicit: false,
				}
				i++
			} else {
				pc.Flags[tok] = parsedFlag{
					RawName:  tok,
					HasValue: false,
					Explicit: false,
				}
			}
			continue
		}

		pc.Positionals = append(pc.Positionals, tok)
	}

	return pc
}

func isFlagToken(tok string) bool {
	if len(tok) < 2 || tok[0] != '-' {
		return false
	}
	// Avoid treating "--" alone or negative numbers as flags.
	if tok == "--" {
		return false
	}
	if len(tok) == 2 && tok[1] >= '0' && tok[1] <= '9' {
		return false
	}
	return true
}

func matchPositional(rule challenge.PositionalRule, got string) bool {
	for _, expected := range rule.Accepted {
		if rule.CaseInsensitive {
			if normalizeSpaces(strings.ToLower(got)) == normalizeSpaces(strings.ToLower(expected)) {
				return true
			}
		} else if got == expected {
			return true
		}
	}
	return false
}

func matchFlagValue(rule challenge.FlagRule, got string) bool {
	for _, expected := range rule.Values {
		if rule.CommaSet {
			if equalCommaSet(got, expected, rule.CaseInsensitive) {
				return true
			}
			continue
		}
		if rule.CaseInsensitive {
			if strings.EqualFold(strings.TrimSpace(got), strings.TrimSpace(expected)) {
				return true
			}
		} else if got == expected {
			return true
		}
	}
	return false
}

func equalCommaSet(a, b string, caseInsensitive bool) bool {
	split := func(s string) []string {
		parts := strings.Split(s, ",")
		out := make([]string, 0, len(parts))
		for _, p := range parts {
			p = strings.TrimSpace(p)
			if p == "" {
				continue
			}
			if caseInsensitive {
				p = strings.ToLower(p)
			}
			out = append(out, p)
		}
		slices.Sort(out)
		return out
	}
	return slices.Equal(split(a), split(b))
}

func normalizeSpaces(s string) string {
	return strings.Join(strings.Fields(s), " ")
}
