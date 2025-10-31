package common

import "fmt"

var PORT = ":9002"
//var PORT = ":9000"

type Student struct {
	ID	int
	FirstNAME, LastName	string
}

type College struct {
	allStudents	map[int]Student
}

func (c *College) Add(payload Student, reply *Student) error {
	id := payload.ID
	if _, ok := c.allStudents[id]; ok {
		return fmt.Errorf("Error adding student with ID %d already exists", id)
	}
	c.allStudents[id] = payload
	*reply = payload
	return nil
}

func (c *College) Get(payload int, reply *Student) error {
	s, ok := c.allStudents[payload]
	if !ok {
		return fmt.Errorf("Error getting student with ID %d does not exist", payload)
	}
	*reply = s
	return nil
}

func NewCollege() *College {
	return &College{
		allStudents: make(map[int]Student),
	}
}