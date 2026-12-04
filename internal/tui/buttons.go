package tui

type buttonSpec struct{ label, text string }

func allButtons() []buttonSpec {
	return []buttonSpec{
		{"MC", ""}, {"MR", ""}, {"MS", ""}, {"M+", ""}, {"M-", ""}, {"RAD/DEG", ""},
		{"sin", "sin("}, {"cos", "cos("}, {"sqrt", "sqrt("}, {"^", "^"}, {"floor", "floor("}, {"ceil", "ceil("},
		{"7", "7"}, {"8", "8"}, {"9", "9"}, {"/", "/"}, {"%", "%"}, {"DEL", ""},
		{"4", "4"}, {"5", "5"}, {"6", "6"}, {"*", "*"}, {"(", "("}, {")", ")"},
		{"1", "1"}, {"2", "2"}, {"3", "3"}, {"-", "-"}, {"pi", "pi"}, {"C", ""},
		{"0", "0"}, {".", "."}, {"=", ""}, {"+", "+"}, {"EXIT", ""},
	}
}
