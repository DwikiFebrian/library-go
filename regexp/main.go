package main

import (
	"fmt"
	"regexp"
)

func main() {
	var exp *regexp.Regexp= regexp.MustCompile(`j([a-z])ko`)
	
	fmt.Println(exp.MatchString("jiko"))
	fmt.Println(exp.MatchString("juko"))
	fmt.Println(exp.MatchString("jAko"))

	fmt.Println(exp.FindAllString("jiko juko jjko jkko jeko jyko jppo haiy", 10))
}