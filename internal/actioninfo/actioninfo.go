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
	for _, training := range dataset {
		err := dp.Parse(training)

		if err != nil {
			continue
		}

		info, err := dp.ActionInfo()

		if err != nil {
			log.Println(err)
		}

		fmt.Println(info)

	}
}
