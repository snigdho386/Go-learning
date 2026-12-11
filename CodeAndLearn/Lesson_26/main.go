package main

import "fmt"

// 1. Defining a struct
// 2. Initializing a struct
// 3. read and writing struct fields
// 4. Anonymous struct

func main() {
	type student struct {
		firstName string
		lastName  string
		age       int
		subjects  []string
	}

	var student1 student

	// Initializing a struct
	student1 = student{
		"code",
		"learn",
		10,
		[]string{"maths", "science"}}

	fmt.Printf("%+v \n", student1)

	student2 := student{
		firstName: "foo",
		lastName:  "bar",
		age:       15,
	}

	fmt.Printf("Firstname of student2 : %s \n", student2.firstName)

	student2.subjects = append(student2.subjects, "arts")

	fmt.Printf("%+v \n", student2)

	// Annonymous struct

	guardian := struct {
		firstName string
		lastName  string
	}{
		firstName: "Alex",
		lastName:  "Theo",
	}

	fmt.Printf("%+v \n", guardian)

}
