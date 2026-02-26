package main

import "go.uber.org/zap"

func main() {

	// logger, err := zap.NewProduction()
	// if err != nil {
	// 	panic(err)
	// }

	// defer logger.Sync()

	// logger.Info("App Started")

	// logger.Error("Something Failed",
	// 		zap.String("user", "john"),
	// 		zap.Int("attempt", 3),
	// )

	// Development logger 

	logger2, err := zap.NewDevelopment()
	if err != nil {
		panic(err)
	}

	defer logger2.Sync()

	logger2.Info("Starting the app with logger 2")

	// sugar logger 
	sugar := logger2.Sugar()

	sugar.Info("Hello from sugar logger")

}