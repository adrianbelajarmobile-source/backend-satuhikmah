package cmd

import (
	"log"
	"os"

	"github.com/gofiber/fiber/v2"
	"github.com/gofiber/fiber/v2/middleware/cors"
	"github.com/gofiber/fiber/v2/middleware/recover"

	_ "satuhikmah-backend/docs" 
	"satuhikmah-backend/internal/delivery"
	"satuhikmah-backend/internal/repository"
	"satuhikmah-backend/internal/usecase"
	"satuhikmah-backend/pkg/database"

	"github.com/gofiber/swagger"
)

func StartServer() {
	app := fiber.New()

	app.Use(recover.New())
	app.Use(cors.New())

	dbURL := os.Getenv("DATABASE_URL")
	if dbURL == "" {
		log.Fatal("❌ DATABASE_URL is empty")
	}

	db := database.ConnectPostgres(dbURL)

	// ============================
	//     USER MODULE
	// ============================
	userRepo := repository.NewUserRepository(db)
	userUsecase := usecase.NewUserUsecase(userRepo)
	userHandler := delivery.NewUserHandler(userUsecase)

	// ============================
	//   QUESTION MODULE
	// ============================
	questionRepo := repository.NewQuestionRepository(db)
	questionUsecase := usecase.NewQuestionUsecase(questionRepo)
	questionHandler := delivery.NewQuestionHandler(questionUsecase)

	// ============================
	//    ANSWER MODULE
	// ============================
	answerRepo := repository.NewAnswerRepository(db)
	answerUsecase := usecase.NewAnswerUsecase(answerRepo)
	answerHandler := delivery.NewAnswerHandler(answerUsecase)

	// ============================
	//     RESULT MODULE
	// ============================
	resultRepo := repository.NewResultRepository(db)
	resultUsecase := usecase.NewResultUsecase(resultRepo, answerRepo, questionRepo)
	resultHandler := delivery.NewResultHandler(resultUsecase, userUsecase)

	// ============================
	//          ROUTES
	// ============================
	app.Get("/swagger/*", swagger.HandlerDefault) 

	// --- USER ---
	app.Post("/users", userHandler.CreateUser)
	app.Get("/users/:id", userHandler.GetUser)

	// --- QUESTIONS ---
	app.Get("/questions", questionHandler.GetAll)

	// --- ANSWERS ---
	app.Post("/answers", answerHandler.Save)

	// --- RESULT / SCORING ---
	app.Post("/result", resultHandler.CalculateResult)

	log.Println(" Server running on port :8080")
	log.Fatal(app.Listen(":8080"))
}
