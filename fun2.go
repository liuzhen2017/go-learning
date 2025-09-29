package main

import "fmt"

// 如果是两个 main方法，是相互独立的，是不影响的，不会打入 另外的一个main，以main.go为主
// 如果 main.go引入了 另外一个main下面的，就会 将第二个 作为一个方法
func main() {
	f2()
}
func f2() {
	fmt.Println("f2")
}
