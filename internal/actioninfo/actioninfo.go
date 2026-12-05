package actioninfo

import (
	"fmt"
	"log"
)

// DataParser описывает интерфейс для парсинга данных об активности и формирования информации о ней.
type DataParser interface {
	Parse(datastring string) (err error)
	ActionInfo() (string, error)
}

// Info обрабатывает набор строк с данными об активностях и выводит отчёт по каждой из них.
func Info(dataset []string, dp DataParser) {
	for _, data := range dataset {
		if err := dp.Parse(data); err != nil {
			log.Println(err)
			continue
		}

		info, err := dp.ActionInfo()
		if err != nil {
			log.Println(err)
			continue
		}

		fmt.Println(info)
	}
}
