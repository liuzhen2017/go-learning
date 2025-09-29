package _case

import (
	"fmt"
	"strconv"
	"time"
	"unsafe"
)

func ConvertCash() {
	//同类型转换
	var num1 = 100
	num2 := int64(num1)
	fmt.Println(num1, num2)
	//不同类型转换
	var num3 = 100
	fmt.Println(strconv.Itoa(num3))
	var str1 = "100"
	fmt.Println(strconv.Atoi(str1))

	//var num4 = "100"
	//fmt.Println(strconv.FormatInt(num4))
	var str3 = "今天是个好天气"
	bytes1 := []byte(str3)
	fmt.Println(string(bytes1))

	//字符串和rune转换
	var rune1 = []rune(str3)
	fmt.Println(string(rune1))

	//接口类型转换
	//断言
	var inf interface{} = 100
	var infStruce interface{} = user{name: "张三", userId: B, age: 20}
	i, ok := inf.(int)
	fmt.Println(i, ok)
	u, ok := infStruce.(user)
	fmt.Println(u, ok)
	t, ok := infStruce.(string)
	fmt.Println(t, ok)
	//

	//时间类型的转换
	var s = time.Now()
	fmt.Println(s)
	timeStr := s.Format("2006-01-02 15:04:05")
	fmt.Println(timeStr)
	//t2,unt
	//
	u1 := user{}
	fmt.Println(u1)
	//所有的 指针类型都是 unsafe 类型，是一个通用的指针类型，不能用于计算
	uPtr := unsafe.Pointer(&u1)
	fmt.Println(uPtr)
	//获取无符号index的 偏移量
	namePtr := unsafe.Pointer(uintptr(uPtr) + unsafe.Offsetof(u1.name))
	fmt.Println(namePtr)
	*(*string)(namePtr) = "nick"
	fmt.Println(u1.name)
}
