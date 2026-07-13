package system

import (
	"fmt"
	"os"
	"runtime"
)

const Version = "1.0.0"

func PrintSystemInfo() {

	hostname, _ := os.Hostname()

	fmt.Println("System Information")
	fmt.Println("------------------")
	fmt.Println("Hostname :", hostname)
	fmt.Println("OS       :", runtime.GOOS)
	fmt.Println("Arch     :", runtime.GOARCH)
	fmt.Println("CPU      :", runtime.NumCPU())
	fmt.Println("Version  :", Version)
}

func ShowEnvironmentVariable(name string) {

	value := os.Getenv(name)

	if value == "" {
		fmt.Println(name, "not found")
		return
	}

	fmt.Println(name, "=", value)
}
