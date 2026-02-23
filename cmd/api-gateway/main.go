package apigateway

import (
	"fmt"
	"goticket/internal/pkg/logger"
)

func main() {
	logger, err := logger.InitLogger()
	if err != nil {
		panic("something went wrong with logger")
	}
	fmt.Println(logger)

}
