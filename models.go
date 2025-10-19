package main

import (
	"fmt"
	"time"
)

type user struct {
	name         string
	surname      string
	birthDate    time.Time
	role         Role
	registeredAt time.Time
}

type psyTest struct {
	name           string
	description    string
	questionsCount int
}

type assignedTest struct {
	assignedByDoctor  user
	assignedToPatient user
	test              psyTest
	assignedAt        time.Time
}

func (u user) display() string {
	return fmt.Sprintf(
		"User: %s %s, Role: %v, Registered: %s",
		u.name, u.surname,
		u.role,
		u.registeredAt.Format("2006-01-02"),
	)
}

func (t psyTest) display() string {
	return fmt.Sprintf(
		"Test: %s, Description: %s",
		t.name, t.description,
	)
}

func (at assignedTest) display() string {
	return fmt.Sprintf(
		"Assigned Test: %s to Patient: %s %s by Doctor: %s %s on %s",
		at.test.name,
		at.assignedToPatient.name, at.assignedToPatient.surname,
		at.assignedByDoctor.name, at.assignedByDoctor.surname,
		at.assignedAt.Format("2006-01-02"),
	)
}
