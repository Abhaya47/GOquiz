package ierrors;

import "fmt"

var ErrEmailTaken = fmt.Errorf("email already taken")