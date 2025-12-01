package actioninfo

import (
	"fmt"
	"log"
)

type DataParser interface {
	Parse(datastring string) error
	ActionInfo() (string, error)
}

func Info(dataset []string, dp DataParser) {
	for _, value := range dataset {
		if err := dp.Parse(value); err != nil {
			wrappedErr := fmt.Errorf("ошибка парсинга данных: %w", err)
			log.Println(wrappedErr)
			continue
		}

		info, err := dp.ActionInfo()
		if err != nil {
			wrappedErr := fmt.Errorf("ошибка получения информации о тренировке: %w", err)
			log.Println(wrappedErr)
			continue
		}

		log.Println(info)
	}
}
