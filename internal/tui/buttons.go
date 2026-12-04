package tui

type buttonSpec struct{ label, text string }

func operationButtons() []buttonSpec {
	return []buttonSpec{{"*", "*"}, {"/", "/"}, {"%", "%"}, {"^", "^"}, {"sqrt", "sqrt("}}
}

func scientificButtons() []buttonSpec {
	return []buttonSpec{{"sin", "sin("}, {"cos", "cos("}, {"RAD/DEG", ""}, {"floor", "floor("}, {"ceil", "ceil("}}
}

func allButtons() []buttonSpec {
	buttons := []buttonSpec{
		{"7", "7"}, {"8", "8"}, {"9", "9"}, {"C", ""},
		{"4", "4"}, {"5", "5"}, {"6", "6"}, {"DEL", ""},
		{"1", "1"}, {"2", "2"}, {"3", "3"}, {"+", "+"},
		{"0", "0"}, {".", "."}, {"(", "("}, {"-", "-"},
		{")", ")"}, {"pi", "pi"}, {"=", ""}, {"EXIT", ""},
	}
	buttons = append(buttons, []buttonSpec{{"MS", ""}, {"MR", ""}, {"M+", ""}, {"M-", ""}, {"MC", ""}}...)
	buttons = append(buttons, operationButtons()...)
	return append(buttons, scientificButtons()...)
}
