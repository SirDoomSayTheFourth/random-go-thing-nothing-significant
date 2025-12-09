package main

import "fmt"
import "calcu/mymath"

func main() {
    var num1 int
    var num2 int
    var operation string
    fmt.Println("enter num1")
    fmt.Scan(&num1)
    fmt.Println("enter num2")
    fmt.Scan(&num2)
    fmt.Println("enter your operation")
    fmt.Scan(&operation)
	result, err := mymath.Operate(num1, num2, operation)
	if err != nil {
		fmt.Println(err)
		return
	}
    fmt.Println("the result is ", result)
}