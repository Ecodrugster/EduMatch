package main

import (
    "context"
    "log"
    "edumatch/config"
    "edumatch/internal/infra"
    "edumatch/internal/migrations"
    "edumatch/internal/repository"
    "edumatch/internal/service"
    "edumatch/internal/delivery"
    "edumatch/internal/delivery/ws"
    "github.com/gin-gonic/gin"
swaggerFiles "github.com/swaggo/files"
    swagger "github.com/swaggo/gin-swagger"
    _ "edumatch/docs"
)

func main() {
   
    config.Load()
    cfg := config.AppConfig

    
    pgPool := infra.InitPostgres(cfg)
    defer pgPool.Close()
    if err := migrations.ApplyLatest(context.Background(), pgPool); err != nil {
        log.Printf("⚠️ Auto-migration warning: %v", err)
    }
    redisClient := infra.InitRedis(cfg)
    defer func() {
        if redisClient != nil {
            _ = redisClient.Close()
        }
    }()

   
    repos := repository.NewRepositories(pgPool)

    
    userService := service.NewUserService(repos.User, cfg, redisClient)
    projectService := service.NewProjectService(repos.Project, cfg, redisClient)
    applicationService := service.NewApplicationService(repos.Application, cfg, redisClient)
    messageService := service.NewMessageService(repos.Message, cfg, redisClient)
    memberService := service.NewMemberService(repos.Member, cfg, redisClient)
    taskService := service.NewTaskService(repos.Task)
    notificationService := service.NewNotificationService(repos.Notification)
    projectDocumentService := service.NewProjectDocumentService(repos.ProjectDocument, repos.Member, repos.Project)
    smartMatchingService := service.NewSmartMatchingServiceWithConfig(repos.SmartMatching, cfg.Matching)
    telegramClient := infra.NewHTTPTelegramClient(cfg.Telegram.BotToken)
    telegramService := service.NewTelegramService(
        repos.Telegram,
        repos.SmartMatching,
        smartMatchingService,
        repos.Notification,
        telegramClient,
        cfg.Telegram,
        cfg.AppPublicURL,
    )
    smartMatchingService.SetInviteNotifier(telegramService)

    bgCtx, bgCancel := context.WithCancel(context.Background())
    defer bgCancel()
    telegramService.StartBackgroundWorkers(bgCtx)

    hub := ws.NewHub(messageService)
    go hub.Run()

    router := gin.Default()

    // Enable CORS for Vercel and frontend clients
    router.Use(func(c *gin.Context) {
        c.Writer.Header().Set("Access-Control-Allow-Origin", "*")
        c.Writer.Header().Set("Access-Control-Allow-Credentials", "true")
        c.Writer.Header().Set("Access-Control-Allow-Headers", "Content-Type, Content-Length, Accept-Encoding, X-CSRF-Token, Authorization, accept, origin, Cache-Control, X-Requested-With")
        c.Writer.Header().Set("Access-Control-Allow-Methods", "POST, OPTIONS, GET, PUT, PATCH, DELETE")

        if c.Request.Method == "OPTIONS" {
            c.AbortWithStatus(204)
            return
        }
        c.Next()
    })

    router.Static("/uploads", "./uploads")
    router.GET("/swagger/*any", swagger.WrapHandler(swaggerFiles.Handler))
    
    // Smart Team Builder & Telegram Bot handlers
    smartHandler := delivery.NewSmartMatchingHandler(smartMatchingService)
    telegramHandler := delivery.NewTelegramHandler(telegramService, cfg.Telegram)
    optAuth := delivery.OptionalAuthMiddleware(cfg)

    registerSmartRoutes := func(rg *gin.RouterGroup) {
        rg.Use(optAuth)
        rg.GET("/skills", smartHandler.ListSkills)
        rg.POST("/projects", smartHandler.CreateProject)
        rg.GET("/projects/:id/roles", smartHandler.GetProjectRoles)
        rg.GET("/roles/:id/candidates", smartHandler.GetRoleCandidates)
        rg.GET("/projects/:id/team-variants", smartHandler.GetTeamVariants)
        rg.POST("/roles/:id/invites", smartHandler.CreateInvite)
        rg.GET("/roles/:id/invites", smartHandler.ListInvitesByRole)
        rg.POST("/invites/:id/accept", smartHandler.AcceptInvite)
        rg.POST("/invites/:id/reject", smartHandler.RejectInvite)
        rg.GET("/invites/my", smartHandler.ListMyInvites)
        rg.GET("/projects/:id/team", smartHandler.GetTeamMembers)
        rg.POST("/projects/:id/complete", smartHandler.CompleteProject)
        rg.POST("/projects/:id/peer-reviews", smartHandler.CreatePeerReview)
        rg.GET("/projects/:id/peer-reviews", smartHandler.ListPeerReviews)
        rg.GET("/users/:id/profile", smartHandler.GetUserProfile)
        rg.POST("/users/me/skills", smartHandler.UpsertMySkill)
        rg.DELETE("/users/me/skills/:skillId", smartHandler.DeleteMySkill)
        rg.PATCH("/users/me/availability", smartHandler.UpdateMyAvailabilityAndPortfolio)
        rg.GET("/curator/dashboard", smartHandler.GetCuratorDashboard)

        // Telegram Bot endpoints
        rg.GET("/telegram/status", telegramHandler.GetStatus)
        rg.POST("/telegram/link", telegramHandler.GenerateLink)
        rg.DELETE("/telegram/unlink", telegramHandler.Unlink)
        rg.PATCH("/telegram/preferences", telegramHandler.UpdatePreferences)
        rg.GET("/telegram/logs", telegramHandler.ListLogs)
        rg.POST("/telegram/logs/:id/retry", telegramHandler.RetryLog)
        rg.POST("/telegram/reminders/run", telegramHandler.RunReminders)
        rg.POST("/telegram/webhook", telegramHandler.Webhook)
        rg.POST("/telegram/simulate", telegramHandler.SimulateUpdate)
    }

    // Register on /api (exact match for Lab 2 API spec)
    registerSmartRoutes(router.Group("/api"))
    // Also register on root group (for Vite proxy rewrite)
    registerSmartRoutes(router.Group(""))

    authRouter := router.Group("/auth")
    authRouter.POST("/signup", func(c *gin.Context) { delivery.SignUpHandler(c, userService) })
    authRouter.POST("/login", func(c *gin.Context) { delivery.LoginHandler(c, userService) })
    authRouter.POST("/refresh", func(c *gin.Context) { delivery.RefreshHandler(c, userService) })
   
    protected := router.Group("/protected")
    protected.Use(delivery.AuthMiddleware(cfg))
    protected.GET("/ping", delivery.PingHandler)
    
    // Profile and Users
    protected.GET("/profile", func(c *gin.Context) { delivery.GetProfileHandler(c, userService) })
    protected.PATCH("/profile", func(c *gin.Context) { delivery.UpdateProfileHandler(c, userService) })
    protected.POST("/profile/avatar", func(c *gin.Context) { delivery.UploadAvatarHandler(c, userService) })
    protected.GET("/users", func(c *gin.Context) { delivery.GetUsersHandler(c, userService) })
    protected.GET("/users/:id", func(c *gin.Context) { delivery.GetUserHandler(c, userService) })

    // Projects
    protected.GET("/projects", func(c *gin.Context) { delivery.GetProjectsHandler(c, projectService, userService) })
    protected.GET("/projects/my", func(c *gin.Context) { delivery.GetMyProjectsHandler(c, projectService) })
    protected.POST("/projects", func(c *gin.Context) { delivery.CreateProjectHandler(c, projectService) })
    protected.GET("/projects/:id", func(c *gin.Context) { delivery.GetProjectHandler(c, projectService) })
    protected.PATCH("/projects/:id", func(c *gin.Context) { delivery.UpdateProjectHandler(c, projectService) })
    protected.DELETE("/projects/:id", func(c *gin.Context) { delivery.DeleteProjectHandler(c, projectService) })
    protected.GET("/projects/:id/recommended-students", func(c *gin.Context) { delivery.GetRecommendedStudentsHandler(c, projectService, userService, memberService) })
    protected.POST("/projects/:id/invite", func(c *gin.Context) { delivery.InviteStudentHandler(c, projectService, notificationService, applicationService) })
    protected.POST("/projects/:id/leave", func(c *gin.Context) { delivery.LeaveProjectHandler(c, memberService) })
    
    // Applications
    protected.POST("/applications", func(c *gin.Context) { delivery.CreateApplicationHandler(c, applicationService, projectService, notificationService) })
    protected.GET("/applications/:id", func(c *gin.Context) { delivery.GetApplicationHandler(c, applicationService) })
    protected.PATCH("/applications/:id/status", func(c *gin.Context) { delivery.UpdateApplicationStatusHandler(c, applicationService, memberService, notificationService, projectService) })
    protected.GET("/applications", func(c *gin.Context) { delivery.ListApplicationsHandler(c, applicationService) })
    
    // Chat & WS
    protected.GET("/ws/:project_id", func(c *gin.Context) { delivery.ServeWS(hub, c) })
    protected.GET("/messages", func(c *gin.Context) { delivery.ListMessagesHandler(c, messageService) })
    
    // Members
    protected.POST("/members", func(c *gin.Context) { delivery.AddMemberHandler(c, memberService) })
    protected.GET("/members", func(c *gin.Context) { delivery.ListMembersHandler(c, memberService) })
    
    // Tasks
    taskHandler := delivery.NewTaskHandler(taskService, memberService)
    protected.POST("/projects/:id/tasks", taskHandler.CreateTask)
    protected.GET("/projects/:id/tasks", taskHandler.GetTasks)
    protected.PATCH("/tasks/:taskId/status", taskHandler.UpdateTaskStatus)
    protected.DELETE("/tasks/:taskId", taskHandler.DeleteTask)
    
    // Notifications
    notificationHandler := delivery.NewNotificationHandler(notificationService)
    protected.GET("/notifications", notificationHandler.GetNotifications)
    protected.PATCH("/notifications/:id/read", notificationHandler.MarkAsRead)
    protected.POST("/notifications/read-all", notificationHandler.MarkAllAsRead)

    // Documents
    documentHandler := delivery.NewProjectDocumentHandler(projectDocumentService)
    protected.POST("/projects/:id/documents", documentHandler.UploadDocument)
    protected.GET("/projects/:id/documents", documentHandler.ListDocuments)
    protected.DELETE("/projects/:id/documents/:docId", documentHandler.DeleteDocument)
  
    log.Printf("Server starting on %s", cfg.ServerAddress())
    if err := router.Run(cfg.ServerAddress()); err != nil {
        log.Fatalf("Failed to run server: %v", err)
    }
}
