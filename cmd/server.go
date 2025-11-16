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

	// Middleware
	app.Use(recover.New())
	app.Use(cors.New())

	// DATABASE CONNECTION
	db, err := database.ConnectPostgres()
	if err != nil {
		log.Fatal("❌ Failed to connect to database: ", err)
	}

	// USER
	userRepo := repository.NewUserRepository(db)
	userUsecase := usecase.NewUserUsecase(userRepo)
	userHandler := delivery.NewUserHandler(userUsecase)

	// QUESTION
	questionRepo := repository.NewQuestionRepository(db)
	questionUsecase := usecase.NewQuestionUsecase(questionRepo)
	questionHandler := delivery.NewQuestionHandler(questionUsecase)

	// ANSWER
	answerRepo := repository.NewAnswerRepository(db)
	answerUsecase := usecase.NewAnswerUsecase(answerRepo)
	answerHandler := delivery.NewAnswerHandler(answerUsecase)

	// RESULT + PRACTICAL STEPS
	resultRepo := repository.NewResultRepository(db)
	psRepo := repository.NewPracticalStepsRepository(db)

	// Relation logic
	var resultUsecase usecase.ResultUsecase
	resultUsecase = usecase.NewResultUsecase(resultRepo, nil)
	psUsecase := usecase.NewPracticalStepsUsecase(psRepo, resultUsecase)
	resultUsecase.SetPracticalStepsUsecase(psUsecase)

	// Handler
	resultHandler := delivery.NewResultHandler(resultUsecase, userUsecase, psUsecase)
	psHandler := delivery.NewPracticalStepsHandler(psUsecase)

	// PROGRAM
	programRepo := repository.NewProgramRepository(db)
	programUsecase := usecase.NewProgramUsecase(programRepo)
	programHandler := delivery.NewProgramHandler(programUsecase)

	// ROUTES
	app.Get("/swagger/*", swagger.HandlerDefault)
	app.Post("/users", userHandler.CreateUser)
	app.Get("/users/:id", userHandler.GetUser)
	app.Get("/questions", questionHandler.GetAll)
	app.Post("/answers", answerHandler.Save)
	app.Post("/result", resultHandler.CalculateResult)
	app.Get("/practical_steps", psHandler.GetByCores)
	app.Get("/result/:user_id/practical_steps", psHandler.GetByUserResult)
	app.Get("/programs", programHandler.GetPrograms)
	app.Post("/programs", programHandler.CreateProgram)

	// SERVER PORT
	port := os.Getenv("PORT")
	if port == "" {
		port = "3000" // default untuk docker
	}

	log.Println("🚀 Server running on port :" + port)
	log.Fatal(app.Listen("0.0.0.0:" + port))
}
