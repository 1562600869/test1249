package main

import (
	"fmt"
	"strconv"
)

func cmdAddCourse(args []string) error {
	if len(args) < 2 {
		return fmt.Errorf("用法: add-course <课程ID> <课程名> --type <类型> --fee <学费> --capacity <最大人数>")
	}
	courseID := args[0]
	courseName := args[1]

	opts := parseOptions(args[2:])

	typeStr, ok := opts["type"]
	if !ok {
		return fmt.Errorf("缺少 --type 参数")
	}
	if !ValidCourseTypes[typeStr] {
		return fmt.Errorf("课程类型无效: %s，可选值为：艺术、科技、体育、语言、数学", typeStr)
	}
	feeStr, ok := opts["fee"]
	if !ok {
		return fmt.Errorf("缺少 --fee 参数")
	}
	capacityStr, ok := opts["capacity"]
	if !ok {
		return fmt.Errorf("缺少 --capacity 参数")
	}

	fee, err := strconv.Atoi(feeStr)
	if err != nil {
		return fmt.Errorf("学费格式错误: %s 不是有效的整数，请输入正整数（单位：分）", feeStr)
	}
	if fee <= 0 {
		return fmt.Errorf("学费必须大于0，当前值: %d", fee)
	}
	capacity, err := strconv.Atoi(capacityStr)
	if err != nil {
		return fmt.Errorf("最大人数格式错误: %s 不是有效的整数，请输入正整数", capacityStr)
	}
	if capacity <= 0 {
		return fmt.Errorf("最大人数必须大于0，当前值: %d", capacity)
	}

	course := Course{
		ID:       courseID,
		Name:     courseName,
		Type:     typeStr,
		Fee:      fee,
		Capacity: capacity,
	}

	err = RunTransaction(func(db *Database) error {
		return db.AddCourse(course)
	})
	if err != nil {
		return err
	}
	fmt.Printf("课程添加成功: %s (%s)\n", courseID, courseName)
	return nil
}

func cmdEnroll(args []string) error {
	if len(args) < 1 {
		return fmt.Errorf("用法: enroll <课程ID> --student <学员名> --parent <家长名> --phone <手机号> --date <报名日期>")
	}
	courseID := args[0]
	opts := parseOptions(args[1:])

	student, ok := opts["student"]
	if !ok {
		return fmt.Errorf("缺少 --student 参数")
	}
	parent, ok := opts["parent"]
	if !ok {
		return fmt.Errorf("缺少 --parent 参数")
	}
	phone, ok := opts["phone"]
	if !ok {
		return fmt.Errorf("缺少 --phone 参数")
	}
	date, ok := opts["date"]
	if !ok {
		return fmt.Errorf("缺少 --date 参数")
	}

	enrollment := Enrollment{
		CourseID:   courseID,
		Student:    student,
		Parent:     parent,
		Phone:      phone,
		EnrollDate: date,
	}

	err := RunTransaction(func(db *Database) error {
		course, exists := db.FindCourse(courseID)
		if !exists {
			return fmt.Errorf("课程 %s 不存在", courseID)
		}
		enrolled := db.CountEnrollments(courseID)
		if enrolled >= course.Capacity {
			return fmt.Errorf("课程 %s 已达最大人数 %d（当前已报名 %d 人）", courseID, course.Capacity, enrolled)
		}
		if _, exists := db.FindEnrollment(courseID, phone); exists {
			return fmt.Errorf("手机号 %s 已报名课程 %s", phone, courseID)
		}
		if _, exists := db.FindEnrollmentByStudent(courseID, student); exists {
			return fmt.Errorf("学员 %s 已报名课程 %s", student, courseID)
		}
		db.Enrollments = append(db.Enrollments, enrollment)
		return nil
	})
	if err != nil {
		return err
	}
	fmt.Printf("报名成功: %s -> %s\n", student, courseID)
	return nil
}

func cmdPay(args []string) error {
	if len(args) < 1 {
		return fmt.Errorf("用法: pay <课程ID> --phone <手机号> --amount <金额> --date <缴费日期>")
	}
	courseID := args[0]
	opts := parseOptions(args[1:])

	phone, ok := opts["phone"]
	if !ok {
		return fmt.Errorf("缺少 --phone 参数")
	}
	amountStr, ok := opts["amount"]
	if !ok {
		return fmt.Errorf("缺少 --amount 参数")
	}
	date, ok := opts["date"]
	if !ok {
		return fmt.Errorf("缺少 --date 参数")
	}

	amount, err := strconv.Atoi(amountStr)
	if err != nil {
		return fmt.Errorf("金额格式错误: %q 不是有效的整数，请输入正整数（单位：分），例如：1200", amountStr)
	}
	if amount <= 0 {
		return fmt.Errorf("缴费金额必须大于0，当前值: %d 分，请输入正整数", amount)
	}

	payment := Payment{
		CourseID:    courseID,
		Phone:       phone,
		Amount:      amount,
		PaymentDate: date,
	}

	err = RunTransaction(func(db *Database) error {
		if _, exists := db.FindCourse(courseID); !exists {
			return fmt.Errorf("课程 %s 不存在", courseID)
		}
		if _, exists := db.FindEnrollment(courseID, phone); !exists {
			return fmt.Errorf("手机号 %s 未报名课程 %s", phone, courseID)
		}
		if _, exists := db.FindPayment(courseID, phone); exists {
			return fmt.Errorf("手机号 %s 已缴纳课程 %s 的费用，无需重复缴费", phone, courseID)
		}
		db.Payments = append(db.Payments, payment)
		return nil
	})
	if err != nil {
		return err
	}
	fmt.Printf("缴费成功: %s -> %s, 金额 %d 分\n", phone, courseID, amount)
	return nil
}

func cmdArrears(args []string) error {
	opts := parseOptions(args)
	courseID, ok := opts["course"]
	if !ok {
		return fmt.Errorf("用法: arrears --course <课程ID>")
	}

	var arrears []Enrollment
	err := RunTransaction(func(db *Database) error {
		if _, exists := db.FindCourse(courseID); !exists {
			return fmt.Errorf("课程 %s 不存在", courseID)
		}
		arrears = db.GetArrears(courseID)
		return nil
	})
	if err != nil {
		return err
	}

	if len(arrears) == 0 {
		fmt.Printf("课程 %s 暂无欠费学员\n", courseID)
		return nil
	}

	fmt.Printf("课程 %s 欠费学员列表 (%d 人):\n", courseID, len(arrears))
	for i, e := range arrears {
		fmt.Printf("  %d. %s (家长: %s, 电话: %s, 报名日期: %s)\n",
			i+1, e.Student, e.Parent, e.Phone, e.EnrollDate)
	}
	return nil
}

func cmdMonthlyIncome(args []string) error {
	opts := parseOptions(args)
	month, ok := opts["month"]
	if !ok {
		return fmt.Errorf("用法: monthly-income --month <YYYY-MM>")
	}

	var income map[string]int
	err := RunTransaction(func(db *Database) error {
		income = db.GetMonthlyIncome(month)
		return nil
	})
	if err != nil {
		return err
	}

	fmt.Printf("%s 月各课程类型缴费收入:\n", month)
	total := 0
	types := []string{CourseTypeArt, CourseTypeTech, CourseTypeSports, CourseTypeLanguage, CourseTypeMath}
	for _, t := range types {
		fmt.Printf("  %s: %d 分\n", t, income[t])
		total += income[t]
	}
	fmt.Printf("  合计: %d 分\n", total)
	return nil
}

func parseOptions(args []string) map[string]string {
	opts := make(map[string]string)
	for i := 0; i < len(args); i++ {
		arg := args[i]
		if len(arg) > 2 && arg[:2] == "--" {
			key := arg[2:]
			if i+1 < len(args) {
				opts[key] = args[i+1]
				i++
			}
		}
	}
	return opts
}
