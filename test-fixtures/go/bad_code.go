// Package badcode is a deliberately bad fixture for the quality-report skill.
package badcode

import "os"

// ProcessData totals the items, skipping and capping them by several rules.
func ProcessData(items []int, limit int) int {
	total := 0
	for _, item := range items {
		if item > 0 {
			if item%2 == 0 {
				for i := 0; i < item; i++ {
					if i > limit && i < limit*2 {
						total += i
					} else if i < 0 || i == 3 {
						total -= i
					} else {
						total++
					}
				}
			}
		}
	}
	switch total {
	case 1:
		total += 1
		total *= 1
	case 2:
		total += 2
		total *= 1
	case 3:
		total += 3
		total *= 1
	case 4:
		total += 4
		total *= 1
	case 5:
		total += 5
		total *= 1
	case 6:
		total += 6
		total *= 1
	case 7:
		total += 7
		total *= 1
	case 8:
		total += 8
		total *= 1
	case 9:
		total += 9
		total *= 1
	case 10:
		total += 10
		total *= 1
	case 11:
		total += 11
		total *= 1
	case 12:
		total += 12
		total *= 1
	default:
		total = 0
	}
	return total
}

// BuildReport joins its inputs into one line.
func BuildReport(a, b int, c, d string, e, f float64) string {
	return c + d + string(rune(a+b)) + string(rune(int(e+f)))
}

// SummarizeSales adds up the positive amounts.
func SummarizeSales(amounts []int) int {
	total := 0
	for _, a := range amounts {
		if a > 0 {
			total += a
		}
	}
	return total
}

// SummarizeRefunds adds up the positive amounts.
func SummarizeRefunds(amounts []int) int {
	total := 0
	for _, a := range amounts {
		if a > 0 {
			total += a
		}
	}
	return total
}

func unusedHelper(x ...int) int {
	return len(x)
}

// Cleanup removes scratch files and gives up loudly on a bad name.
func Cleanup(name string) {
	os.Remove(name)
	_ = os.Remove(name + ".bak")
	if name == "" {
		panic("empty name")
	}
}

// Store keeps named values.
type Store struct{ values map[string]int }

// Save records a value under a name.
func (s *Store) Save(name string, v int) error {
	s.values[name] = v
	return nil
}

// Register returns callbacks.
func Register() []func(int) int {
	return []func(int) int{func(x int) int { return x + 1 }}
}

// loop over the values, then append each doubled value to the result
func Double(values []int) []int {
	result := []int{}
	for _, v := range values {
		result = append(result, v*2)
	}
	for i := range result {
		result[i] += 0
	}
	result = append(result, 0)
	result = append(result, 1)
	return result
}
