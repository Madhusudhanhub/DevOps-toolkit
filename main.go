package main

import (
	"fmt"

	"github.com/Madhusudhanhub/DevOps-toolkit/models"
	"github.com/Madhusudhanhub/DevOps-toolkit/system"
	"github.com/Madhusudhanhub/DevOps-toolkit/utils"
)

const Application = "DevOps Toolkit"

func main() {

	fmt.Println("========================")
	fmt.Println(Application)
	fmt.Println("========================")

	// Variables

	engineer := "Alice"

	age := 28

	isAdmin := true

	fmt.Println(engineer)
	fmt.Println(age)
	fmt.Println(isAdmin)

	//----------------------------------

	utils.Welcome(engineer)

	//----------------------------------

	sum := utils.Add(20, 10)

	fmt.Println("Sum:", sum)

	//----------------------------------

	product := utils.Multiply(5, 7)

	fmt.Println("Product:", product)

	//----------------------------------

	result, err := utils.Divide(100, 5)

	if err != nil {
		fmt.Println(err)
	} else {
		fmt.Println("Division:", result)
	}

	//----------------------------------

	utils.PrintServers(
		"web01",
		"web02",
		"db01",
		"cache01",
	)

	//----------------------------------
	// Arrays

	ports := [5]int{
		22,
		80,
		443,
		3306,
		8080,
	}

	fmt.Println("\nPorts")

	for i := 0; i < len(ports); i++ {
		fmt.Println(ports[i])
	}

	//----------------------------------
	// Slices

	servers := []string{
		"web01",
		"web02",
	}

	servers = append(servers, "db01")
	servers = append(servers, "redis01")

	fmt.Println("\nServer Slice")

	for _, server := range servers {
		fmt.Println(server)
	}

	//----------------------------------
	// Maps

	serverStatus := map[string]string{
		"web01": "Running",
		"web02": "Running",
		"db01":  "Stopped",
	}

	fmt.Println("\nServer Status")

	for key, value := range serverStatus {
		fmt.Println(key, value)
	}

	//----------------------------------
	// Struct

	server := models.Server{
		Name:   "Production",
		IP:     "10.0.0.15",
		OS:     "Ubuntu",
		Status: "Running",
	}

	server.Display()

	server.UpdateStatus("Maintenance")
	server.UpdateIP("10.0.0.20")

	server.Display()

	//----------------------------------
	// Higher Order Function

	utils.Execute(func() {
		fmt.Println("\nAnonymous Function Executed")
	})

	//----------------------------------
	// Closure

	counter := utils.Counter()

	fmt.Println(counter())
	fmt.Println(counter())
	fmt.Println(counter())
	fmt.Println(counter())

	//----------------------------------
	// Switch

	environment := "prod"

	switch environment {

	case "dev":
		fmt.Println("Development")

	case "test":
		fmt.Println("Testing")

	case "prod":
		fmt.Println("Production")

	default:
		fmt.Println("Unknown")
	}

	//----------------------------------

	system.PrintSystemInfo()

	system.ShowEnvironmentVariable("PATH")
}
