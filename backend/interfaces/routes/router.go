package interfaces

import (
	handlerConsumer "asta-karya-application/interfaces/handlers/consumers"
	handlerFamilyCard "asta-karya-application/interfaces/handlers/familycard"
	handlerLimit "asta-karya-application/interfaces/handlers/limits"
	handlerTransaction "asta-karya-application/interfaces/handlers/siswa"
	handlerUser "asta-karya-application/interfaces/handlers/users"
	handlerVisa "asta-karya-application/interfaces/handlers/visa"

	"asta-karya-application/interfaces/middlewares"
	wsHandler "asta-karya-application/interfaces/websocket"
	"asta-karya-application/usecases"
	"net/http"
)

func NewRouter(useCases *usecases.UseCases) *http.ServeMux {
	router := http.NewServeMux()

	userHandler := handlerUser.NewUserHandler(useCases.UserUseCase)
	consumerHandler := handlerConsumer.NewConsumerHandler(useCases.ConsumerUseCase)
	siswaHandler := handlerTransaction.NewSiswaHandler(useCases.SiswaUseCase)
	limitHandler := handlerLimit.NewLimitHandler(useCases.LimitUseCase)
	familyCardHandler := handlerFamilyCard.NewFamilyCardHandler(useCases.FamilyCardUseCase)
	visaHandler := handlerVisa.NewVisaHandler(useCases.VisaApplicationUseCase)

	fileServer := http.FileServer(http.Dir("./static"))
	router.Handle("/static/", http.StripPrefix("/static/", fileServer))

	// Public routes
	router.HandleFunc("/register", userHandler.CreateUser)
	router.HandleFunc("/login", userHandler.Login)

	// Protected routes (under /api/)
	router.HandleFunc("/api/insert-consumer", middlewares.TokenValidation(consumerHandler.CreateConsumer))
	router.HandleFunc("/api/get-consumer", middlewares.TokenValidation(consumerHandler.GetConsumer))
	router.HandleFunc("/api/get-consumer-limit", middlewares.TokenValidation(consumerHandler.GetConsumerLimit))

	router.HandleFunc("/api/get-siswa", middlewares.TokenValidation(siswaHandler.GetSiswa))
	router.HandleFunc("/api/insert-siswa", middlewares.TokenValidation(siswaHandler.CreateSiswa))
	router.HandleFunc("/api/update-siswa", middlewares.TokenValidation(siswaHandler.UpdateSiswa))
	router.HandleFunc("/api/delete-siswa", middlewares.TokenValidation(siswaHandler.DeleteSiswa))
	router.HandleFunc("/api/siswa-list/pdf", middlewares.TokenValidation(siswaHandler.DownloadListPdf))
	router.HandleFunc("/ws/siswa", wsHandler.SiswaWebSocket)

	router.HandleFunc("/api/insert-limits", middlewares.TokenValidation(limitHandler.CreateLimit))
	router.HandleFunc("/api/get-limit", middlewares.TokenValidation(limitHandler.GetLimit))

	router.HandleFunc("/api/print-dokumen", middlewares.TokenValidation(siswaHandler.DownloadPdf))

	// Family Card (KK)
	router.HandleFunc("/api/family-card", middlewares.TokenValidation(familyCardHandler.FamilyCardCollection))
	// handle /api/family-card/{id}
	router.HandleFunc("/api/family-card/", middlewares.TokenValidation(familyCardHandler.FamilyCardResource))

	// Visa Applications
	router.HandleFunc("/api/visa-application", middlewares.TokenValidation(visaHandler.VisaCollection))
	router.HandleFunc("/api/visa-application/", middlewares.TokenValidation(visaHandler.VisaResource))

	return router
}
