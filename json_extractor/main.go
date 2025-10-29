package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"log"
	"os"
	"regexp"
	"strconv"
	"time"

	"github.com/gocolly/colly"
	"golang.org/x/net/html/charset"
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
	var tasks []Task

	c := colly.NewCollector(
		colly.Async(true),
		colly.UserAgent("Mozilla/5.0"),
	)

	c.Limit(&colly.LimitRule{
		DomainGlob:  "*acmp.ru*",
		Parallelism: 5,
		RandomDelay: 500 * time.Millisecond,
	})

	// Перекодировка Windows-1251 -> UTF-8
	c.OnResponse(func(r *colly.Response) {
		reader := bytes.NewReader(r.Body)
		utf8Reader, err := charset.NewReaderLabel("windows-1251", reader)
		if err != nil {
			log.Println("Ошибка перекодировки:", err)
			return
		}
		body, err := io.ReadAll(utf8Reader)
		if err != nil {
			log.Println("Ошибка чтения тела:", err)
			return
		}
		r.Body = body
	})

	// Парсинг задачи
	c.OnHTML("body > table > tbody > tr:nth-child(3) > td > table > tbody > tr > td:nth-child(2) > table > tbody > tr:nth-child(2) > td:nth-child(2)", func(e *colly.HTMLElement) {
		idStr := e.Request.URL.Query().Get("id_task")
		id, _ := strconv.Atoi(idStr)

		name := e.ChildText("h1")
		info := e.ChildText("center:nth-child(2) > i")
		timeMs, memoryKb, complexity := parseInfo(info)

		// Description из нескольких элементов
		parts := []string{
			e.ChildText("h2:nth-child(4)"),
			e.ChildText("p:nth-child(5)"),
			e.ChildText("h2:nth-child(6)"),
			e.ChildText("p:nth-child(7)"),
		}
		description := ""
		for _, p := range parts {
			if p != "" {
				if description != "" {
					description += "\n"
				}
				description += p
			}
		}

		// Примеры input/output
		var examples []Example
		e.ForEach("table tbody tr.white2", func(_ int, el *colly.HTMLElement) {
			input := el.ChildText("td:nth-child(2)")
			output := el.ChildText("td:nth-child(3)")
			if input != "" || output != "" {
				examples = append(examples, Example{
					Input:  input,
					Output: output,
				})
			}
		})

		tasks = append(tasks, Task{
			ID:          id,
			Name:        name,
			Description: description,
			Complexity:  complexity,
			Memory:      memoryKb,
			Time:        timeMs,
			Examples:    examples,
		})

		fmt.Println("Собрано:", id, name)
	})

	c.OnError(func(r *colly.Response, err error) {
		log.Println("Ошибка при запросе", r.Request.URL, ":", err)
	})

	// Генерация и посещение страниц
	for i := 1; i <= 100; i++ {
		url := "https://acmp.ru/index.asp?main=task&id_task=" + strconv.Itoa(i)
		c.Visit(url)
	}

	c.Wait()

	// Сохранение результата
	file, err := os.Create("result.json") // создастся в acmp_parser_university
	if err != nil {
		log.Fatal(err)
	}
	defer file.Close()

	encoder := json.NewEncoder(file)
	encoder.SetIndent("", "  ")
	if err := encoder.Encode(tasks); err != nil {
		log.Fatal(err)
	}

	fmt.Println("Сбор завершен, результат сохранен в result.json")
}

// parseInfo разбирает строку вида "Время: 1 сек. Память: 16 Мб Сложность: 65%"
func parseInfo(info string) (timeMs, memoryKb, complexity int) {
	reTime := regexp.MustCompile(`Время:\s*([\d.]+)\s*сек\.?`)
	m := reTime.FindStringSubmatch(info)
	if len(m) == 2 {
		t, err := strconv.ParseFloat(m[1], 64)
		if err == nil {
			timeMs = int(t * 1000)
		}
	} else {
		timeMs = 1000
	}

	reMemory := regexp.MustCompile(`Память:\s*(\d+)\s*Мб`)
	m = reMemory.FindStringSubmatch(info)
	if len(m) == 2 {
		mem, _ := strconv.Atoi(m[1])
		memoryKb = mem * 1000
	}

	reComp := regexp.MustCompile(`Сложность:\s*(\d+)%`)
	m = reComp.FindStringSubmatch(info)
	if len(m) == 2 {
		comp, _ := strconv.Atoi(m[1])
		complexity = comp
	}

	return
}
