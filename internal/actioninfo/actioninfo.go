package actioninfo

import (
	"fmt"
	"log"
)

type DataParser interface {
	// TODO: добавить методы
	Parse(string) error
	ActionInfo() (string, error)
}

func Info(dataset []string, dp DataParser) {
	// TODO: реализовать функцию
	// перебрал значения dataset, распарсил каждое число и обработал ошибки парсинга
	for _, line := range dataset {
		if err := dp.Parse(line); err != nil {
			log.Printf("parse error: %v", err)
			continue
		}
		info, err := dp.ActionInfo()
		if err != nil {
			log.Printf("action info error: %v", err)
			continue
		}
		fmt.Println(info)
	}
}
