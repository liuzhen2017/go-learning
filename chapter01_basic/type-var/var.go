package _case

import "fmt"

func VerDeclareCase() {
	//go 使用推断类型，如果赋值了，则 类型可以不用 var a int =100  直接用这个 var a =100
	var a, z, c = 1, 2, 3 //多个申明

	fmt.Println(a)
	//如果不一致，则可以声明
	var f float32 = 100.123
	//通过:= 推断 申明，只能是局部变量
	b := true
	fmt.Println(b)
	var ar = []int{1, 2, 3}
	arr1 := ar[1:3]
	arr1[0] = 11
	arr1[1] = 20
	fmt.Println(ar)
	fmt.Println(arr1, z, c, f)
	//指针类型 不参与运算
	//var intPtr *int
	var i1 = 100
	f1(&i1)

	//值类型 默认都有值，引用类型是没值的

	//接口类型--可以接受任何 数据类型
	var intFr interface{}
	intFr = []int{1, 2, 3}
	fmt.Println(intFr)

}

// 数据类型 只能改本函数，如果需要返回 这个值，需要增加指针类型
func f1(i *int) {
	*i = *i + 1

}
