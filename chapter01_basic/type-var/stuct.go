package _case

import "fmt"

type user struct {
	userId int
	name   string
	age    int
	//值类型--不初始化不会报错， 指针类型 addr *Address 如果不初始化，直接使用的话，就会报错
	addr Address
}
type Address struct {
	street   string
	number   string
	city     string
	province string
}

func StructCash() {
	u := user{
		userId: 1,
		name:   "张三",
		age:    23,
	}
	fu(u)
	//除了引用类型，其他都是值传递 (map，切片，channel,interface,func,指针类型)
	fmt.Println(u)
	//定义指针
	fu3(&u)
	fmt.Println(u)

	//可以直接申明 引用类型
	u2 := &user{
		userId: 2,
		name:   "张小凡",
		age:    19,
	}
	fu3(u2)
	fmt.Println(u2)

	//new 可以 创建所有的类型，但是不会初始化,指针类型
	u3 := new(user)
	fmt.Println(u3)
	u3.age = 22
	u3.name = "李小璐"
	fmt.Println(u3)

}
func fu(u user) {
	u.userId = 20
	u.name = "王五"
}

// 要求是指针
func fu3(u *user) {
	u.userId = 50
	u.name = "李晓丽"
}
