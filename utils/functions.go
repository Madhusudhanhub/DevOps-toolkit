package utils

import (
	"errors"
	"fmt"
)

const Company = "DevOps Toolkit"

func Welcome(name string) {
	fmt.Printf("Welcome %s!\n", name)
}

func Add(a, b int) int {
	return a + b
}

func Divide(a, b float64) (float64, error) {
	if b == 0 {
		return 0, errors.New("cannot divide by zero")
	}

	return a / b, nil
}

func Multiply(a, b int) (result int) {
	result = a * b
	return
}

func PrintServers(servers ...string) {
	fmt.Println("\nServers")

	for _, s := range servers {
		fmt.Println("-", s)
	}
}

func Execute(operation func()) {
	operation()
}

func Counter() func() int {
	count := 0

	return func() int {
		count++
		return count
	}
}
