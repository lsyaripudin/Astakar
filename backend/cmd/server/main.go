package main

import (
    "asta-karya-application/infrastructure/config"
    "asta-karya-application/usecases"
    "fmt"
    "net/http"

	middlewares "asta-karya-application/interfaces/middlewares"
    routes "asta-karya-application/interfaces/routes"

    websocket "asta-karya-application/interfaces/websocket"

    infrastructureConsumer "asta-karya-application/infrastructure/repositories/consumers"
    infrastructureFamilyCard "asta-karya-application/infrastructure/repositories/familycard"
    infrastructureLimit "asta-karya-application/infrastructure/repositories/limits"
    infrastructureVisa "asta-karya-application/infrastructure/repositories/visa"
    siswaTransaction "asta-karya-application/infrastructure/repositories/siswa"
    infrastructureUser "asta-karya-application/infrastructure/repositories/users"

    consumerUseCase "asta-karya-application/usecases/consumers"
    familyCardUseCase "asta-karya-application/usecases/familycard"
    limitUseCase "asta-karya-application/usecases/limits"
    visaUseCase "asta-karya-application/usecases/visa"
    siswaUseCase "asta-karya-application/usecases/siswa"
    userUseCase "asta-karya-application/usecases/users"
)

func main() {
	db := config.NewDB()

	userRepo := infrastructureUser.NewMysqlUserRepo(db)
    consumersRepo := infrastructureConsumer.NewMysqlConsumerRepo(db)
    transactionsRepo := siswaTransaction.NewMysqlSiswaRepository(db)
    limitsRepo := infrastructureLimit.NewMysqlLimitRepo(db)
    familyCardRepo := infrastructureFamilyCard.NewSQLFamilyCardRepo(db)
    visaRepo := infrastructureVisa.NewSQLVisaRepo(db)

	userUseCase := userUseCase.NewUserUsecase(userRepo)
	consumerUseCase := consumerUseCase.NewConsumerUsecase(consumersRepo)
    limitUseCase := limitUseCase.NewTransactionUsecase(limitsRepo)
    siswaUseCase := siswaUseCase.NewSiswaUsecase(transactionsRepo)
    familyUC := familyCardUseCase.NewFamilyCardUsecase(familyCardRepo)
    visaUC := visaUseCase.NewVisaUsecase(visaRepo)

    useCases := &usecases.UseCases{
        UserUseCase:       userUseCase,
        ConsumerUseCase:   consumerUseCase,
        SiswaUseCase:      siswaUseCase,
        LimitUseCase:      limitUseCase,
        FamilyCardUseCase: familyUC,
        VisaApplicationUseCase: visaUC,
    }

	router := routes.NewRouter(useCases)
	handlerWithCORS := middlewares.CORSMiddleware(router)

	go websocket.StartBroadcastWorker()

	port := config.GetEnv("APP_PORT", "8080")
	fmt.Println("Starting server on port:", port)

	http.ListenAndServe(":"+port, handlerWithCORS)
}
