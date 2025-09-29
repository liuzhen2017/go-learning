### 1. go builder
#### 1.1 go builder是编译打包成可执行文件
#### 1.2 go builder 在当前目录下，如果有main.go 打包到当前目录下
#### 1.3 go builder fun2.go 可以指定哪个main，如果没有引用到其他main下面的，将不会关联其他的main,如果引入了其他的main，则会将另外一个作为fun方法来使用。

### 2. 交叉编译
#### 2.1 交叉编译主要是修改三个 变量 GOOS 目标平台，window,linux,darwin,freebsd,目标平台是32或者64位的GOARCH，CGO_ENABLE 关闭，因为交叉编译不支持C语言的支持

### 3.go mod
#### 3.1 go.mod 文件
#### 3.2 go.mod 命令
#### 3.3 插件

### 4. 基础数据类型
#### bool,string,byte,int,uint,int8,int16,int32,uint32,int64,uint64
#### rune,uintprt 无符号整形，用于存放一个指针，该指针用于指针计算
#### 结构类型，指针类型，数组，切片，map,interface{},通道类型,函数类型，时间类型

