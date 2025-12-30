package main

import (
	"CrediGest/internal/app/client"
	"CrediGest/internal/app/client/handlersclient"
	"CrediGest/internal/app/client/serviceclient"
	"CrediGest/internal/app/credit"
	"CrediGest/internal/app/credit/handlerscredit"
	"CrediGest/internal/app/credit/servicecredit"
	"CrediGest/internal/app/lease"
	"CrediGest/internal/app/lease/handlerslease"
	"CrediGest/internal/app/lease/servicelease"
	"CrediGest/internal/app/payment"
	"CrediGest/internal/app/payment/handlerspayment"
	"CrediGest/internal/app/payment/servicepayment"
	"CrediGest/internal/app/routers"
	"CrediGest/internal/db"
	"CrediGest/internal/pkg/middleware"
	"fmt"
	"log"

	"github.com/gofiber/fiber/v2"
	"github.com/gofiber/fiber/v2/middleware/compress"
	"github.com/gofiber/fiber/v2/middleware/cors"
	"github.com/gofiber/fiber/v2/middleware/helmet"
	"github.com/joho/godotenv"
)

func main() {
	err := godotenv.Load()
	if err != nil {
		log.Fatal("Error loading .env file")
	}

	err = db.Connect()
	if err != nil {
		log.Fatalf("Error connecting to the database: %v", err)
		return
	}

	err = db.Init()
	if err != nil {
		log.Fatalf("Error initializing the database: %v", err)
		return
	}

	fmt.Println("¡Hola, mundo desde Go!")

	app := fiber.New()
	app.Use(compress.New())
	app.Use(helmet.New())
	app.Use(cors.New(cors.Config{
		AllowOrigins:  "http://localhost:5173",
		AllowMethods:  "GET,POST,PUT,PATCH,DELETE,OPTIONS",
		AllowHeaders:  "Origin, Content-Type, Accept, Authorization",
		ExposeHeaders: "Content-Length, Access-Control-Allow-Origin, Access-Control-Allow-Headers, Access-Control-Allow-Methods",
		MaxAge:        300,
	}))

	app.Get("/", func(c *fiber.Ctx) error {
		return c.SendString("¡Hola, mundo desde Go!")
	})

	clientRepo := client.ClientRepository{DB: db.DB}
	clientService := serviceclient.NewClientService(clientRepo)
	useUserController := &handlersclient.ClientController{Service: clientService}

	leaseRepo := lease.LeaseRepository{DB: db.DB}
	leaseService := servicelease.NewLeaseService(leaseRepo)
	useLeaseController := &handlerslease.LeaseController{Service: leaseService}

	creditRepo := credit.CreditRepository{DB: db.DB}
	creditService := servicecredit.NewCreditService(creditRepo, leaseRepo)
	useCreditController := &handlerscredit.CreditController{Service: creditService}

	paymentRepo := payment.PaymentRepository{DB: db.DB}
	paymentService := servicepayment.NewPaymentService(paymentRepo)
	usePaymentController := &handlerspayment.PaymentController{Service: paymentService}

	public := app.Group("/api")
	public.Post("/client/", useUserController.CreateUser)
	public.Post("/client/login", useUserController.GetUser)

	// Grupo de rutas protegidas
	protected := app.Group("/api")
	protected.Use(middleware.JWTAuthMiddleware())

	clientGroup := protected.Group("/client")
	routers.RegisterUserRoutes(clientGroup, useUserController)

	creditGroup := protected.Group("/credit")
	routers.RegisterCreditRoutes(creditGroup, useCreditController)

	leaseGroup := protected.Group("/lease")
	routers.RegisterLeaseRoutes(leaseGroup, useLeaseController)

	paymentGroup := protected.Group("/payment")
	routers.RegisterPaymentRoutes(paymentGroup, usePaymentController)

	err = app.Listen(":3100")
	if err != nil {
		log.Fatalf("Error starting the server: %v", err)
		return
	}

	fmt.Println("Server is running on port 3000")

}
