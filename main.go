package main

import (
	"fmt"
	"studentapp/student"

	"github.com/fatih/color" // сыртқы пакет (түс беру үшін)
)

func main() {
	// Өз пакетті қолдану
	s := student.Student{Name: "Айдана", Faculty: "Информатика", Course: 2}

	// Сыртқы пакетті қолдану (түспен шығару)
	color.Cyan("Студент туралы ақпарат:")
	s.Info()

	fmt.Println()
	color.Green("Қосымша сәтті орындалды ✅")
}
