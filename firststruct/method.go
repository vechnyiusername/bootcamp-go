package firststruct

// import (
// 	"fmt"
// )

func (u User) PasswordReliability() string {
	pass := u.password
	crit := [5]bool{}
	if len(pass) == 0 {
		return "undefined"
	}
	if len(pass) >= 8 {
		crit[0] = true
	}
	for _, i := range pass {
		if i >= 65 && i <= 90 {
			crit[1] = true
		}
		if i >= 65 && i <= 122 {
			crit[2] = true
		}
		if i >= 48 && i <= 57 {
			crit[3] = true
		}
		// if (i >= 33 && i <= 47) || (i >= 58 && i <= 64) || (i >= 91 && i <= 96) || (i >= 123 && i <= 126) {
		crit[4] = true
		// }
	}
	count := 0
	for _, j := range crit {
		if j {
			count++
		}
	}
	if count > 4 {
		return "strong"
	}
	if count > 2 {
		return "medium"
	}
	if count > 0 {
		return "easy"
	}
	return "undefined"
}

// func main() {
// 	user := NewUser("Alice", "StrongPassword123$")

// 	reliability := user.PasswordReliability()
// 	fmt.Println("Password reliability:", reliability)
// 	// Password reliability: strong
// }
