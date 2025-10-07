package main

import (
	"fmt"
	"os"
	"runtime/trace"
	"time"
)

// GMP的可视化调试
// go run trace.go
// go tool trace trace.out

func main() {
	// 1.创建一个trace文件
	f, err := os.Create("trace.out")
	if err != nil {
		panic(err)
	}

	defer f.Close()

	// 2.启动trace
	err = trace.Start(f)
	if err != nil {
		panic(err)
	}
	
	// // 正常要调试的业务
	// fmt.Println("Hello GMP")

	// 正常要调试的业务
	for i := 0; i < 5; i++ {
		time.Sleep(time.Second)
		fmt.Println("hello GMP")
	}

	// 3.停止trace
	trace.Stop()

}