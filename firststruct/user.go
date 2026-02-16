package firststruct

// import (
// 	"fmt"
// )

type User struct {
	Name     string
	password string
}

func NewUser(name, password string) User {
	myUser := User{
		Name:     name,
		password: password,
	}

	return myUser
}

// func main() {
// 	u := User{
// 		Name:     "John Doe",
// 		password: "securePassword123",
// 	}
// 	fmt.Println("User:", u) // User: {John Doe securePassword123}

// 	nUser := NewUser("Alem", "Salem")
// 	fmt.Println("User:", nUser) // User: {Alem Salem}
// }
