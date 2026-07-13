package models

import "fmt"

type Server struct {
	Name   string
	IP     string
	OS     string
	Status string
}

func (s Server) Display() {
	fmt.Println("---------------")
	fmt.Println("Name   :", s.Name)
	fmt.Println("IP     :", s.IP)
	fmt.Println("OS     :", s.OS)
	fmt.Println("Status :", s.Status)
	fmt.Println("---------------")

}

func (s *Server) UpdateStatus(status string) {
	s.Status = status
}

func (s *Server) UpdateIP(ip string) {
	s.IP = ip
}
