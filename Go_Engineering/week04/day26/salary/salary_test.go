package salary

import "testing"

func TestCalculateAnnualSalary(t *testing.T) {
	tests := []struct {
		name     string
		input    int
		expected int
	}{
		{"Salary 100000", 100000, 1200000},
		{"Salary 200000", 200000, 2400000},
		{"Salary 250000", 250000, 3000000},
		{"Salary 500000", 500000, 6000000},
		{"Zero Salary", 0, 0},
		{"Negative Salary", -10000, 0},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			result := CalculateAnnualSalary(test.input)

			if result != test.expected {
				t.Errorf("Expected %d, got %d", test.expected, result)
			}
		})
	}
}

func TestCalculateNetSalary(t *testing.T) {
	tests := []struct {
		name      string
		gross     int
		deduction int
		expected  int
	}{
		{"Normal Salary", 200000, 20000, 180000},
		{"No Deduction", 200000, 0, 200000},
		{"Full Deduction", 200000, 200000, 0},
		{"Negative Gross Salary", -200000, 20000, 0},
		{"Negative Deduction", 200000, -20000, 0},
		{"Deduction Greater Than Salary", 200000, 250000, 0},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			result := CalculateNetSalary(test.gross, test.deduction)

			if result != test.expected {
				t.Errorf("Expected %d, got %d", test.expected, result)
			}
		})
	}
}
