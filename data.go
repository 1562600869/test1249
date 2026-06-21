package main

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"sync"
)

const (
	CourseTypeArt      = "艺术"
	CourseTypeTech     = "科技"
	CourseTypeSports   = "体育"
	CourseTypeLanguage = "语言"
	CourseTypeMath     = "数学"
)

var ValidCourseTypes = map[string]bool{
	CourseTypeArt:      true,
	CourseTypeTech:     true,
	CourseTypeSports:   true,
	CourseTypeLanguage: true,
	CourseTypeMath:     true,
}

type Course struct {
	ID       string `json:"id"`
	Name     string `json:"name"`
	Type     string `json:"type"`
	Fee      int    `json:"fee"`
	Capacity int    `json:"capacity"`
}

type Enrollment struct {
	CourseID   string `json:"course_id"`
	Student    string `json:"student"`
	Parent     string `json:"parent"`
	Phone      string `json:"phone"`
	EnrollDate string `json:"enroll_date"`
}

type Payment struct {
	CourseID    string `json:"course_id"`
	Phone       string `json:"phone"`
	Amount      int    `json:"amount"`
	PaymentDate string `json:"payment_date"`
}

type Database struct {
	Courses     []Course     `json:"courses"`
	Enrollments []Enrollment `json:"enrollments"`
	Payments    []Payment    `json:"payments"`
}

const dataFile = "data.json"

var (
	dbMutex sync.Mutex
)

func loadDB() (*Database, error) {
	if _, err := os.Stat(dataFile); os.IsNotExist(err) {
		return &Database{}, nil
	}
	data, err := os.ReadFile(dataFile)
	if err != nil {
		return nil, fmt.Errorf("读取数据文件失败: %w", err)
	}
	var db Database
	if err := json.Unmarshal(data, &db); err != nil {
		return nil, fmt.Errorf("解析数据文件失败: %w", err)
	}
	return &db, nil
}

func saveDB(db *Database) error {
	data, err := json.MarshalIndent(db, "", "  ")
	if err != nil {
		return fmt.Errorf("序列化数据失败: %w", err)
	}
	if err := os.WriteFile(dataFile, data, 0644); err != nil {
		return fmt.Errorf("写入数据文件失败: %w", err)
	}
	return nil
}

type TxFunc func(db *Database) error

func RunTransaction(fn TxFunc) error {
	dbMutex.Lock()
	defer dbMutex.Unlock()

	db, err := loadDB()
	if err != nil {
		return err
	}

	if err := fn(db); err != nil {
		return err
	}

	if err := saveDB(db); err != nil {
		return err
	}
	return nil
}

func (db *Database) FindCourse(courseID string) (*Course, bool) {
	for i := range db.Courses {
		if db.Courses[i].ID == courseID {
			return &db.Courses[i], true
		}
	}
	return nil, false
}

func (db *Database) AddCourse(c Course) error {
	if _, exists := db.FindCourse(c.ID); exists {
		return fmt.Errorf("课程 %s 已存在", c.ID)
	}
	if !ValidCourseTypes[c.Type] {
		return errors.New("课程类型无效，只能是：艺术/科技/体育/语言/数学")
	}
	if c.Fee <= 0 {
		return errors.New("学费必须为正整数")
	}
	if c.Capacity <= 0 {
		return errors.New("最大人数必须为正整数")
	}
	db.Courses = append(db.Courses, c)
	return nil
}

func (db *Database) CountEnrollments(courseID string) int {
	count := 0
	for _, e := range db.Enrollments {
		if e.CourseID == courseID {
			count++
		}
	}
	return count
}

func (db *Database) FindEnrollment(courseID, phone string) (*Enrollment, bool) {
	for i := range db.Enrollments {
		if db.Enrollments[i].CourseID == courseID && db.Enrollments[i].Phone == phone {
			return &db.Enrollments[i], true
		}
	}
	return nil, false
}

func (db *Database) FindEnrollmentByStudent(courseID, student string) (*Enrollment, bool) {
	for i := range db.Enrollments {
		if db.Enrollments[i].CourseID == courseID && db.Enrollments[i].Student == student {
			return &db.Enrollments[i], true
		}
	}
	return nil, false
}

func (db *Database) AddEnrollment(e Enrollment) error {
	course, exists := db.FindCourse(e.CourseID)
	if !exists {
		return fmt.Errorf("课程 %s 不存在", e.CourseID)
	}
	if db.CountEnrollments(e.CourseID) >= course.Capacity {
		return fmt.Errorf("课程 %s 已达最大人数 %d", e.CourseID, course.Capacity)
	}
	if _, exists := db.FindEnrollment(e.CourseID, e.Phone); exists {
		return fmt.Errorf("手机号 %s 已报名课程 %s", e.Phone, e.CourseID)
	}
	if _, exists := db.FindEnrollmentByStudent(e.CourseID, e.Student); exists {
		return fmt.Errorf("学员 %s 已报名课程 %s", e.Student, e.CourseID)
	}
	db.Enrollments = append(db.Enrollments, e)
	return nil
}

func (db *Database) FindPayment(courseID, phone string) (*Payment, bool) {
	for i := range db.Payments {
		if db.Payments[i].CourseID == courseID && db.Payments[i].Phone == phone {
			return &db.Payments[i], true
		}
	}
	return nil, false
}

func (db *Database) AddPayment(p Payment) error {
	if _, exists := db.FindCourse(p.CourseID); !exists {
		return fmt.Errorf("课程 %s 不存在", p.CourseID)
	}
	if _, exists := db.FindEnrollment(p.CourseID, p.Phone); !exists {
		return fmt.Errorf("手机号 %s 未报名课程 %s", p.Phone, p.CourseID)
	}
	if _, exists := db.FindPayment(p.CourseID, p.Phone); exists {
		return fmt.Errorf("手机号 %s 已缴纳课程 %s 的费用", p.Phone, p.CourseID)
	}
	if p.Amount <= 0 {
		return errors.New("缴费金额必须为正整数")
	}
	db.Payments = append(db.Payments, p)
	return nil
}

func (db *Database) GetArrears(courseID string) []Enrollment {
	var result []Enrollment
	for _, e := range db.Enrollments {
		if e.CourseID != courseID {
			continue
		}
		if _, paid := db.FindPayment(courseID, e.Phone); !paid {
			result = append(result, e)
		}
	}
	return result
}

func (db *Database) GetMonthlyIncome(month string) map[string]int {
	result := map[string]int{
		CourseTypeArt:      0,
		CourseTypeTech:     0,
		CourseTypeSports:   0,
		CourseTypeLanguage: 0,
		CourseTypeMath:     0,
	}
	courseTypeMap := make(map[string]string)
	for _, c := range db.Courses {
		courseTypeMap[c.ID] = c.Type
	}
	for _, p := range db.Payments {
		if len(p.PaymentDate) >= 7 && p.PaymentDate[:7] == month {
			if courseType, ok := courseTypeMap[p.CourseID]; ok {
				result[courseType] += p.Amount
			}
		}
	}
	return result
}
