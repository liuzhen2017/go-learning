package chapter01_basic

import "fmt"

func F1() {
	fmt.Println("run f1 fun")
}

//第一种方式，go build 不指定 main.go ，默认项目目录下的
//第二种方式 go build main.go fun2.go fun2将成为main.go的函数
//第三种，没有任何引入 go build检查语法，不会产生任何编译文件

// 交差编译
// 交叉编译需要修改GOOS,GOARCH,CGO_ENABLED三个环境变量
//GOOS: 目标平台的操作系统(darwin,freebsd,linux,windows)
//GOARCH: 目标平台是32位还是64位(386,amd64,arm)
//CGO_ENABLE: 是否启用CGO，交叉编译不支持CGO，所以要禁用它
