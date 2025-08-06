package main

import (
	"encoding/json"
	"errors"
	"fmt"
	"log"
	"os"
)

type Student struct {
	ID    int     `json:"id"`
	Name  string  `json:"name"`
	Age   int     `json:"age"`
	Score float64 `json:"score"`
}

var students = make(map[int]*Student) // id -> *Student
const fileName = "students.json"

// 构造函数（工厂）
func NewStudent(id int, name string, age int, score float64) *Student {
	return &Student{ID: id, Name: name, Age: age, Score: score}
}

// 值接收者：只读字符串
func (s Student) String() string {
	return fmt.Sprintf("学号:%d 姓名:%s 年龄:%d 分数:%.2f", s.ID, s.Name, s.Age, s.Score)
}

// 指针接收者：修改年龄
func (s *Student) SetAge(age int) {
	s.Age = age
}

func addStudent() {
	var id, age int
	var name string
	var score float64
	fmt.Print("请输入学号: ")
	fmt.Scan(&id)
	if _, ok := students[id]; ok {
		fmt.Println("学号已存在")
		return
	}
	fmt.Print("请输入姓名: ")
	fmt.Scan(&name)
	fmt.Print("请输入年龄: ")
	fmt.Scan(&age)
	fmt.Print("请输入分数: ")
	fmt.Scan(&score)
	students[id] = NewStudent(id, name, age, score)
	fmt.Println("已添加:", students[id])
}

func queryStudent() {
	var id int
	fmt.Print("请输入要查询的学号: ")
	fmt.Scan(&id)
	if s, ok := students[id]; ok {
		fmt.Println("查询结果:", s)
	} else {
		fmt.Println("未找到该学号")
	}
}

func updateStudent() {
	var id, age int
	fmt.Print("请输入要修改的学号: ")
	fmt.Scan(&id)
	if s, ok := students[id]; ok {
		fmt.Print("请输入新年龄: ")
		fmt.Scan(&age)
		s.SetAge(age) // 指针方法修改
		fmt.Println("已更新:", s)
	} else {
		fmt.Println("未找到该学号")
	}
}

func deleteStudent() {
	var id int
	fmt.Print("请输入要删除的学号: ")
	fmt.Scan(&id)
	if _, ok := students[id]; ok {
		delete(students, id)
		fmt.Println("已删除")
	} else {
		fmt.Println("未找到该学号")
	}
}

func listStudents() {
	if len(students) == 0 {
		fmt.Println("暂无学生")
		return
	}
	fmt.Println("全部学生:")
	for _, v := range students {
		fmt.Println(v)
	}
}

func averageScore() float64 {
	if len(students) == 0 {
		return 0
	}
	var sum float64
	for _, s := range students {
		sum += s.Score
	}
	return sum / float64(len(students))
}

func saveJSON() {
	f, err := os.Create(fileName)
	if err != nil {
		log.Println("保存失败:", err)
		return
	}
	defer f.Close()
	enc := json.NewEncoder(f)
	enc.SetIndent("", "  ")
	if err := enc.Encode(students); err != nil {
		log.Println("编码失败:", err)
	} else {
		fmt.Println("已保存到", fileName)
	}
}

func loadJSON() {
	f, err := os.Open(fileName)
	if err != nil {
		if !errors.Is(err, os.ErrNotExist) {
			log.Println("加载失败:", err)
		}
		return
	}
	defer f.Close()
	dec := json.NewDecoder(f)
	if err := dec.Decode(&students); err != nil {
		log.Println("解码失败:", err)
	} else {
		fmt.Println("已从", fileName, "加载数据")
	}
}

func main() {
	loadJSON()
	fmt.Println("=== 学生管理系统 ===")
	for {
		fmt.Println("\n1. 添加  2. 查询  3. 修改  4. 删除  5. 列表  6. 平均分  7. 退出")
		var choice int
		fmt.Print("请选择: ")
		fmt.Scan(&choice)
		switch choice {
		case 1:
			addStudent()
		case 2:
			queryStudent()
		case 3:
			updateStudent()
		case 4:
			deleteStudent()
		case 5:
			listStudents()
		case 6:
			fmt.Printf("平均分: %.2f\n", averageScore())
		case 7:
			saveJSON() // 下面会写
			fmt.Println("数据已保存，再见！")
			return
		default:
			fmt.Println("无效选项")
		}
	}
}
