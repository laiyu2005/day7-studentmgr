| 概念        | 关键字/示例                                       | 白话解释       |
| --------- | -------------------------------------------- | ---------- |
| 结构体       | `type Student struct{ ID int; Name string }` | 自定义复合类型    |
| 字段标签      | `json:"id"`                                  | 给字段加元信息    |
| 值接收者方法    | `func (s Student) String() string`           | 方法里不能改原对象  |
| 指针接收者方法   | `func (s *Student) SetAge(a int)`            | 方法里能改原对象   |
| 构造函数      | `func NewStudent(...) *Student`              | 工厂函数，统一初始化 |
| JSON 序列化  | `json.Marshal(v)`                            | 结构体 → JSON |
| JSON 反序列化 | `json.Unmarshal(data, &v)`                   | JSON → 结构体 |
