package main

import "testing"

func TestDivide(t *testing.T) {
	_, err := divide(10.0, 1.0)
	if err != nil {
		t.Error("Got an error when we should not have")
	}

}

/*
go test
PASS
ok      github.com/madhu/mytests        0.001s




go test -v
=== RUN   TestDivide
--- PASS: TestDivide (0.00s)
PASS
ok      github.com/madhu/mytests        0.001s



go test -cover
PASS
coverage: 50.0% of statements
ok      github.com/madhu/mytests/example        0.002s

*/
