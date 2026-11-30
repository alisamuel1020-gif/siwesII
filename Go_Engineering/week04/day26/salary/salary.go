package salary

func CalculateAnnualSalary(monthlySalary int) int {
	if monthlySalary <= 0 {
		return 0
	}

	return monthlySalary * 12
}

func CalculateNetSalary(grossSalary, deduction int) int {
	if grossSalary <= 0 || deduction < 0 {
		return 0
	}

	if deduction > grossSalary {
		return 0
	}

	return grossSalary - deduction
}
