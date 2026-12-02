package panicap

import (
	"fmt"
	"testing"
)

func TestStackMessage(t *testing.T) {
	s1 := StackMessage(0)
	fmt.Println(s1)

	s2 := StackMessage(1)
	fmt.Println(s2)

	s3 := StackMessage(100)
	fmt.Println(s3)
	if s3 != "" {
		t.Error("test fail")
	}
}