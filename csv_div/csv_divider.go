package main

import (
	"encoding/csv"
	"encoding/json"
	"fmt"
	"os"

	"github.com/google/uuid"
)

type Example struct {
	Input  string `json:"input"`
	Output string `json:"output"`
}

type Task struct {
	ID          int       `json:"id"`
	Name        string    `json:"name"`
	Description string    `json:"description"`
	Complexity  int       `json:"complexity"`
	Memory      int       `json:"memory"`
	Time        int       `json:"time"`
	Examples    []Example `json:"examples"`
}

func main() {
	// Читаем JSON
	file, err := os.ReadFile("result.json")
	if err != nil {
		fmt.Println("Error reading JSON:", err)
		return
	}

	var tasks []Task
	if err := json.Unmarshal(file, &tasks); err != nil {
		fmt.Println("Error parsing JSON:", err)
		return
	}

	// Создаем tasks.csv
	tasksFile, err := os.Create("tasks.csv")
	if err != nil {
		fmt.Println("Error creating tasks.csv:", err)
		return
	}
	defer tasksFile.Close()

	tasksWriter := csv.NewWriter(tasksFile)
	defer tasksWriter.Flush()

	tasksWriter.Write([]string{"uuid", "id", "name", "description", "memory", "time"})

	// Создаем examples.csv
	examplesFile, err := os.Create("examples.csv")
	if err != nil {
		fmt.Println("Error creating examples.csv:", err)
		return
	}
	defer examplesFile.Close()

	examplesWriter := csv.NewWriter(examplesFile)
	defer examplesWriter.Flush()

	examplesWriter.Write([]string{"uuid", "id", "input", "output"})

	for _, task := range tasks {
		taskUUID := uuid.New().String()
		tasksWriter.Write([]string{
			taskUUID,
			fmt.Sprintf("%d", task.ID),
			task.Name,
			task.Description,
			fmt.Sprintf("%d", task.Memory),
			fmt.Sprintf("%d", task.Time),
		})

		for _, ex := range task.Examples {
			exUUID := uuid.New().String()
			examplesWriter.Write([]string{
				exUUID,
				fmt.Sprintf("%d", task.ID),
				ex.Input,
				ex.Output,
			})
		}
	}

	fmt.Println("CSV файлы созданы успешно!")
}
