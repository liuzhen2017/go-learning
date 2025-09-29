package _case

import "fmt"

func NwCash() {
	//通过new函数 ，可以创建任意类型，并返回指针 ,分配一个地址空间
	mpPtr := new(map[string]*user)
	if *mpPtr == nil {
		fmt.Println("mpPtr == nil")
	}
	(*mpPtr)["A"] = &user{}
	fmt.Println(mpPtr)

	slicePtr := new([]user)
	if *slicePtr == nil {
		fmt.Println("slicePtr == nil")
	}
	//初始化
	*slicePtr = append(*slicePtr, user{name: "王晓旺"})
	//切片 在数组之上，每次切片都是在上一个的基础上，切到新的空间里面的，比较灵活--但是可能会存在内存泄露的风险
	fmt.Println(*slicePtr)

}

// make 仅用于切片集合通道的初始化
func MakeCash() {
	//初始化 切片，并设置长度和容量
	slice := make([]user, 0, 20)
	fmt.Println(slice)
	slice[0] = user{age: 10, addr: Address{}}
	//初始化通道
	cm := make(chan int, 10)
	//设置读的方向
	cm1 := make(chan<- int, 10)
	//设置写的放行
	cm2 := make(<-chan int)
	fmt.Println(slice, cm, cm1, cm2)
}
func SliceAndMapCash() {
	//定义切片
	var slice []int
	slice = []int{1, 2, 3}
	fmt.Println(slice)

	slice1 := make([]int, 10)
	slice1[1] = 10
	fmt.Println(slice1)

	slice2 := make([]int, 10)
	fmt.Println(len(slice2))
	slice2[0] = 100
	slice2[1] = 200
	slice2[2] = 300
	slice2[3] = 400

	//切片的截取  切片的扩容，当不超过256的时候，则翻倍，如果超过256的时候，则 扩容 25%
	slice3 := slice2[2:3]
	//cap =len-begin index
	fmt.Println(slice3, len(slice3), cap(slice3))
	slice4 := slice2[6:10]
	fmt.Println(slice4, len(slice4), cap(slice4))
	//如果从0位开始 可以不填 :=slice2[:5],如果到最后一位，则最后一位也不填 :=slice2[5:] ,如果都不填，则 :=slice2[:]
	slice5 := slice2[:]
	fmt.Println(slice5)
	slice6 := append(slice2, 1, 2, 3, 4, 5, 6, 7, 8, 9)
	slice6 = append(slice6, 1, 2, 3, 4, 5, 6, 7, 8, 9)
	slice6 = append(slice6, 1, 2, 3, 4, 5, 6, 7, 8, 9)
	fmt.Println(slice6)

	//集合 无序的
	mp := make(map[string]string, 10)
	mp["A"] = "a"
	mp["B"] = "b"
	mp["C"] = "c"
	mp["D"] = "d"
	fmt.Println(mp)

	for k, v := range mp {
		fmt.Println(k, v)
	}
	delete(mp, "A")
	fmt.Println(mp)
}
