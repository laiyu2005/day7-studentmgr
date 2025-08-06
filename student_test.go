package main

import "testing"

func TestSetAge(t *testing.T) {
	s := NewStudent(1, "A", 18, 90)
	s.SetAge(20)
	if s.Age != 20 {
		t.Fatalf("期望20, 得到%d", s.Age)
	}
}

func TestAverageScore(t *testing.T) {
	students = map[int]*Student{
		1: NewStudent(1, "A", 18, 100),
		2: NewStudent(2, "B", 19, 80),
	}
	avg := averageScore()
	if avg != 90 {
		t.Fatalf("期望90, 得到%.2f", avg)
	}
}
