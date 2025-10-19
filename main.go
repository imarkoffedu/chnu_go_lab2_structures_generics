package main

import (
	"fmt"
	"time"
)

var users = []user{
	{
		name:         "John",
		surname:      "Doe",
		birthDate:    time.Date(1990, time.January, 1, 0, 0, 0, 0, time.UTC),
		role:         Doctor,
		registeredAt: time.Now(),
	},
	{
		name:         "Jane",
		surname:      "Smith",
		birthDate:    time.Date(1985, time.February, 2, 0, 0, 0, 0, time.UTC),
		role:         Patient,
		registeredAt: time.Now(),
	},
	{
		name:         "Alice",
		surname:      "Johnson",
		birthDate:    time.Date(1992, time.March, 3, 0, 0, 0, 0, time.UTC),
		role:         Patient,
		registeredAt: time.Now(),
	},
}

var psyTests = []psyTest{
	{
		name:           "Depression Test",
		description:    "A test to assess the level of depression.",
		questionsCount: 20,
	},
	{
		name:           "Anxiety Test",
		description:    "A test to evaluate anxiety levels.",
		questionsCount: 15,
	},
}

var assignedTests = []assignedTest{
	{
		assignedByDoctor:  users[0],
		assignedToPatient: users[1],
		test:              psyTests[0],
		assignedAt:        time.Now(),
	},
	{
		assignedByDoctor:  users[0],
		assignedToPatient: users[2],
		test:              psyTests[1],
		assignedAt:        time.Now(),
	},
}

func main() {
	usersStream := CreateStream(users)
	psyTestsStream := CreateStream(psyTests)
	assignedTestsStream := CreateStream(assignedTests)

	testWithMostQuestions, found := psyTestsStream.Max(func(t1, t2 psyTest) bool {
		return t1.questionsCount > t2.questionsCount
	})

	updatedSurnameUsersStream := usersStream.Filter(func(u user) bool {
		return u.surname == "Doe"
	}).Map(func(u user) user {
		u.surname = "UpdatedSurname"
		return u
	})

	totalQuestions := psyTestsStream.Reduce(func(t1, t2 psyTest) psyTest {
		t1.questionsCount += t2.questionsCount
		return t1
	}, psyTest{}).questionsCount

	testsAssignedToAlice := assignedTestsStream.Filter(func(at assignedTest) bool {
		return at.assignedToPatient.name == "Alice"
	})

	fmt.Printf("Total assigned tests: %d\n", totalQuestions)

	fmt.Println("Users with updated surname:")
	for _, u := range updatedSurnameUsersStream.Items() {
		fmt.Println(u.display())
	}

	if found {
		fmt.Printf("Test with most questions: %s (%d questions)\n", testWithMostQuestions.name, testWithMostQuestions.questionsCount)
	} else {
		fmt.Println("No tests found.")
	}

	fmt.Println("Total questions across all tests:", totalQuestions)

	fmt.Println("Tests assigned to Alice:")
	for _, at := range testsAssignedToAlice.Items() {
		fmt.Println(at.display())
	}
}
