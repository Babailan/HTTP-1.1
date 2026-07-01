package main

import "strings"

type Writer interface {
	Write(string) string
}

type Base struct{}

func (b Base) Write(s string) string {
	return s
}

type Wrapper struct {
	Object Writer
}

func (w Wrapper) Write(s string) string {
	return w.Object.Write(strings.ToUpper(s))
}

func main() {

}
