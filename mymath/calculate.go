package mymath

import "fmt"

func Operate(num1 int, num2 int, op string) (int, error) {
	switch op {
	case "+":
		return num1 + num2, nil
	case "-":
		return num1 - num2, nil
	case "/":
		if num2 == 0 {
			return 0, fmt.Errorf("division by zero")
		}
		return num1 / num2, nil
	case "*":
		return num1 * num2, nil
	default:
		return 0, fmt.Errorf("invalid operation")
	}
}
