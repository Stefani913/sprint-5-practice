package actioninfo

import (
	"fmt"
	"log"
)

type DataParser interface {
	Parse(datastring string) (err error)
	ActionInfo() (string, error)
}

func Info(dataset []string, dp DataParser) {
	if len(dataset) != 0 {
		for _, v := range dataset {
			err := dp.Parse(v)
			if err != nil {
				log.Print(err)
			}
		}

		s, err := dp.ActionInfo()
		if err != nil {
			log.Print(err)
		} else {
			fmt.Println(s)
		}
	}
}
