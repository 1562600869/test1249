package main

import (
	"fmt"
	"os"
)

func main() {
	if len(os.Args) < 2 {
		printUsage()
		os.Exit(1)
	}

	cmd := os.Args[1]
	args := os.Args[2:]

	var err error
	switch cmd {
	case "add-course":
		err = cmdAddCourse(args)
	case "enroll":
		err = cmdEnroll(args)
	case "pay":
		err = cmdPay(args)
	case "arrears":
		err = cmdArrears(args)
	case "monthly-income":
		err = cmdMonthlyIncome(args)
	default:
		fmt.Printf("未知命令: %s\n\n", cmd)
		printUsage()
		os.Exit(1)
	}

	if err != nil {
		fmt.Fprintf(os.Stderr, "错误: %v\n", err)
		os.Exit(1)
	}
}

func printUsage() {
	fmt.Println("少年宫课程与学员管理工具")
	fmt.Println()
	fmt.Println("用法:")
	fmt.Println("  go run main.go <命令> [参数...]")
	fmt.Println()
	fmt.Println("命令:")
	fmt.Println("  add-course      添加课程")
	fmt.Println("  enroll          学员报名")
	fmt.Println("  pay             学员缴费")
	fmt.Println("  arrears         查询欠费学员")
	fmt.Println("  monthly-income  月度收入统计")
	fmt.Println()
	fmt.Println("示例:")
	fmt.Println("  go run main.go add-course C001 少儿编程 --type 科技 --fee 1200 --capacity 15")
	fmt.Println("  go run main.go enroll C001 --student 张小明 --parent 张先生 --phone 138xxxx --date 2024-03-01")
	fmt.Println("  go run main.go pay C001 --phone 138xxxx --amount 1200 --date 2024-03-05")
	fmt.Println("  go run main.go arrears --course C001")
	fmt.Println("  go run main.go monthly-income --month 2024-03")
}
