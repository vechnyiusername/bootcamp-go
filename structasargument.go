package bootcamp

import (
	"bootcamp/firststruct"

	"github.com/alem-platform/ap"
)

func PrintUserInfo(u firststruct.User) {
	Print := func(s string) {
		for _, c := range s {
			ap.PutRune(c)
		}
	}
	PrintLn := func(s string) {
		Print(s + "\n")
	}

	PrintLn("Name: " + u.Name)
	if u.PasswordReliability() != "undefined" {
		PrintLn("HasPassword: yes")
		return
	}
	PrintLn("HasPassword: no")
}

// func main() {
// 	userAlem := firststruct.NewUser("Alem", "hello.alem")
// 	PrintUserInfo(userAlem)
// 	// Output:
// 	// Name: Alem
// 	// HasPassword: yes

// 	userDias := firststruct.NewUser("Dias", "")
// 	PrintUserInfo(userDias)
// 	// Output:
// 	// Name: Dias
// 	// HasPassword: no
// }

// /app
// # test/tests/struct_as_argument
// bootcamp/structasargument.go:6:2: "./firststruct" is relative, but relative import paths are not supported in module mode
// FAIL	test/tests/struct_as_argument [setup failed]
// FAIL

// ERROR          	IDENTIFIER           	LOCATION
// illegal-access 	u.PasswordReliability	structasargument.go:21:5
//

// /app
// # test/tests/struct_as_argument
// bootcamp/structasargument.go:6:2: found packages firststruct (method.go) and bootcamp (user.go) in /app/bootcamp/firststruct
// FAIL	test/tests/struct_as_argument [setup failed]
// FAIL
