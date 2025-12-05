package routes

import (
	"io"
	"net/http"
	"os"

	"github.com/gin-gonic/gin"
	"github.com/redis/go-redis/v9"
	"go.opentelemetry.io/contrib/instrumentation/github.com/gin-gonic/gin/otelgin"
	"gorm.io/gorm"
	"xpdisi.id/api/handler/activity"
	"xpdisi.id/api/handler/auth"
	"xpdisi.id/api/handler/cco"
	"xpdisi.id/api/handler/courier"
	"xpdisi.id/api/handler/customer"
	"xpdisi.id/api/handler/dashboard"
	"xpdisi.id/api/handler/integrator"
	mitra "xpdisi.id/api/handler/mitra"
	"xpdisi.id/api/handler/notification"
	"xpdisi.id/api/handler/order"
	"xpdisi.id/api/handler/payment"
	"xpdisi.id/api/handler/presence"
	"xpdisi.id/api/handler/product"
	"xpdisi.id/api/handler/region"
	"xpdisi.id/api/handler/route_planning"
	"xpdisi.id/api/handler/sensor"
	"xpdisi.id/api/handler/stat"
	"xpdisi.id/api/handler/storage"
	"xpdisi.id/api/handler/transaction"
	"xpdisi.id/api/handler/user"
	"xpdisi.id/api/handler/welcome"
	log "xpdisi.id/api/log"
	"xpdisi.id/api/middleware"
)

// SetupRouter prepare for gin engine
func SetupRouter(redis *redis.Client, db *gorm.DB) *gin.Engine {

	// Initialize usecases
	mitraUsecase := mitra.NewMitra(redis, db)
	orderUsecase := order.NewOrder(redis, db)
	paymentUsecase := payment.NewPayment(redis, db)
	activityUsecase := activity.NewActivity(db)
	authUsecase := auth.NewAuth(db)
	ccoUsecase := cco.NewCco(db)
	customerUsecase := customer.NewCustomer(db)
	dashboardUsecase := dashboard.NewDashboard(db)
	integratorUsecase := integrator.NewIntegrator(db)
	productUsecase := product.NewProduct(db)
	regionUsecase := region.NewRegion(db)
	sensorUsecase := sensor.NewSensor(redis, db)
	statUsecase := stat.NewStat(db)
	transactionUsecase := transaction.NewTransaction(db)
	userUsecase := user.NewUser(db)
	routePlanningUsecase := route_planning.NewRoutePlanning(db)

	gin.SetMode(gin.ReleaseMode)
	gin.DefaultWriter = io.Discard
	router := gin.Default()

	// OTLP Implement
	if os.Getenv("SERVICE_NAME") != "" && os.Getenv("OTEL_EXPORTER_OTLP_ENDPOINT") != "" {
		log.Info("Initializing OTLP middleware...")
		log.Info(os.Getenv("SERVICE_NAME"))
		log.Info(os.Getenv("OTEL_EXPORTER_OTLP_ENDPOINT"))
		router.Use(otelgin.Middleware("otel-otlp-go-service"))
	} else {
		log.Logger.Println("OTLP is disabled. Please provide the required env var values.")
	}
	router.Use(middleware.CORS())

	router.Use(log.HTTPLogging(log.Logger))

	router.NoRoute(func(c *gin.Context) {
		c.JSON(http.StatusNotFound, gin.H{
			"status":  http.StatusNotFound,
			"message": "Page not found"})
	})

	// Test send webhook notification
	router.GET("/test/webhook", func(c *gin.Context) {
		url := c.Request.URL.Query()["url"][0]
		id := c.Request.URL.Query()["id"][0]
		status := c.Request.URL.Query()["status"][0]
		msg := c.Request.URL.Query()["msg"][0]
		go notification.TestSendWebhookNotification(url, id, status, msg)
		c.JSON(200, gin.H{"message": "Success"})
	})

	// Logged-in users
	authMiddleware := middleware.Auth(&middleware.AuthOptions{}, db)
	authMiddlewareCustomer := middleware.AuthCustomer()
	authMiddlewareIntegrator := middleware.AuthIntegrator()

	// Admin middleware
	adminMiddleware := middleware.Auth(&middleware.AuthOptions{
		Roles: []string{"admin", "finance", "cs"},
	}, db)
	adminRouter := router.Group("/", adminMiddleware.MiddlewareFunc())

	// Admin & cco middleware
	adminccoMiddleware := middleware.Auth(&middleware.AuthOptions{
		Roles: []string{"admin", "cco"},
	}, db)
	adminccoRouter := router.Group("/", adminccoMiddleware.MiddlewareFunc())

	// Operasional middleware
	operasionalMiddleware := middleware.Auth(&middleware.AuthOptions{
		Roles: []string{"operasional"},
	}, db)
	operasionalRouter := router.Group("/", operasionalMiddleware.MiddlewareFunc())

	labMitraMiddleware := middleware.Auth(&middleware.AuthOptions{
		Roles: []string{"lab-mitra"},
	}, db)
	labMitraRouter := router.Group("/", labMitraMiddleware.MiddlewareFunc())

	// Customer middleware
	customerMiddleware := middleware.AuthCustomer()
	customerRouter := router.Group("/", customerMiddleware.MiddlewareFunc())

	// Integrator middleware
	integratorMiddleware := middleware.AuthIntegrator()
	integratorRouter := router.Group("/", integratorMiddleware.MiddlewareFunc())

	// Get landing page
	router.GET("/", welcome.Welcome)
	router.GET("/test/latency/:latency", welcome.Latency)
	router.GET("/test/error/:statusCode", welcome.Error)

	router.GET("/test/notif/wa/:number", notification.SendHelloWhatsapp)

	// Auth users
	router.POST("/user/login", authMiddleware.LoginHandler)

	// Auth Integrator
	router.POST("/auth/integration/sign-in", authMiddlewareIntegrator.LoginHandler)
	router.POST("/auth/integration/token", integratorUsecase.GetTokenIntegrator)
	router.GET("/integration/visit", integratorUsecase.FindVisit)
	router.POST("/integration/send", integratorUsecase.SendIntegrator)

	// Register & auth customers
	router.POST("/customer/register", customerUsecase.RegisterCustomer)
	router.POST("/customer/login", authMiddlewareCustomer.LoginHandler)
	router.POST("/reset/request", customer.RequestOTP)
	router.POST("/reset/confirm", customer.ConfirmOTP)

	// Get mitra's data
	router.GET("/mitra/detail/:mitraSlug", mitraUsecase.DetailMitra)
	router.GET("/form/:mitraSlug/apmlink", mitraUsecase.DetailMitraAPM)

	// pacth APM mitra
	router.PATCH("/form/:mitraSlug/apmlink/update", mitraUsecase.UpdateMitraAPM)

	// Flow order
	router.POST("/mitra-schedule", mitraUsecase.AddMitraSchedule)
	router.GET("/mitra-schedule/:mitraId", mitraUsecase.ListMitraSchedule)
	router.GET("/mitra-product/:mitraId", mitraUsecase.ListProductByMitra)
	router.GET("/mitra-cco/:mitraId", mitraUsecase.ListCcoByMitra)
	router.GET("/mitra-kurir/:mitraId", mitraUsecase.ListCourierByMitra)
	router.POST("/order/scan/:mitraId", orderUsecase.AddOrderScan)
	router.GET("/order/:token", orderUsecase.ViewConfirmation)
	router.POST("/service/midtrans/notification", paymentUsecase.MidtransCallback)

	////////express////////
	router.POST("/order/scanexpress/:mitraId", orderUsecase.AddOrderScanExpress)
	///////express//////
	router.POST("/order/scanesandbox/:mitraId", orderUsecase.AddOrderScanSandbox)

	router.POST("/order/billacceptor", orderUsecase.BillAcceptorPayment)

	router.GET("/invoice/:token", orderUsecase.OrderInvoice)

	// get bicid
	router.GET("/invoice/device/:bic", orderUsecase.OrderInvoiceBIC)

	router.GET("/customer/rm/:search", customerUsecase.FindCustomer)
	// Akses: /customer/rm/value

	// Tracking order
	router.GET("/tracking/:resi", orderUsecase.Tracking)
	router.GET("/courier/location/:userId", courier.GetLocation)

	// Get data image
	router.GET("/get/:year/:month/:date/:objectKey", storage.GetLocalStorage)
	router.GET("/storage/:year/:month/:date/:objectKey", storage.GetLocalStorage)

	// Get list region
	router.GET("/provinces", regionUsecase.ListProvince)
	router.GET("/regencies", regionUsecase.ListRegency)
	router.GET("/districts", regionUsecase.ListDistrict)
	router.GET("/villages", regionUsecase.ListVillage)

	// Get list custom region
	router.GET("/provinces/:mitraId", mitraUsecase.ListProvinceByMitra)
	router.GET("/regencies/mitra", mitraUsecase.ListRegencyByMitra)
	router.GET("/districts/mitra", mitraUsecase.ListDistrictByMitra)
	router.GET("/villages/mitra", mitraUsecase.ListVillageByMitra)
	router.GET("/mitra/poli", mitra.ListPoliByMitraSlug)

	// Get mitra's list
	router.GET("/customer/mitra", customerUsecase.ListMitra)

	// Check route for distance
	router.POST("/check/route/single", orderUsecase.CheckRouteSingle)

	// Check used tier
	router.POST("/check/used-tier", orderUsecase.CheckUsedTier)

	// Check fare
	router.POST("/check/fare", orderUsecase.CheckFare)
	router.PATCH("/mitra/fareactive", mitra.MitraFareActive)
	router.PATCH("/mitra/faredeactive", mitra.MitraFareDeactive)
	router.PATCH("/mitra/faretrue", mitra.MitraFareAlwaysTrue)

	// Sensor endpoints for IoT devices
	router.POST("/sensor/data", sensorUsecase.SubmitSensorData)
	router.GET("/sensor/latest/:device_id", sensorUsecase.GetLatestSensorData)
	router.GET("/sensor/data", sensorUsecase.GetAllSensorData)
	router.Use(authMiddleware.MiddlewareFunc())
	{
		// Management profile
		router.GET("/profile", authUsecase.Profile)
		router.POST("/profile/cpw", userUsecase.ChangeUserPassword)
		router.POST("/profile", userUsecase.UpdateProfile)

		// Dashboard handler
		router.GET("/dashboard/admin", dashboardUsecase.GetDashboardAdmin)
		router.GET("/dashboard/mitra", dashboardUsecase.GetDashboardMitra)
		router.GET("/dashboard/kurir", dashboardUsecase.GetDashboardKurir)
		router.GET("/dashboard/cco", dashboardUsecase.GetDashboardCustomerCare)
		router.GET("/dashboard/ops", dashboardUsecase.GetDashboardops)
		router.GET("/dashboard/kurir-activity", dashboardUsecase.KurirActivity)
		router.GET("/dashboard/mitra-activity", dashboardUsecase.MitraActivity)
		router.GET("/dashboard/mobile/daily", dashboardUsecase.GetDashboardDaily)
		router.GET("/dashboard/mobile/monthly", dashboardUsecase.GetDashboardMonthly)
		router.GET("/dashboard/mobile/daily/process", dashboardUsecase.GetDashboardDailyProcess)
		router.GET("/dashboard/mobile/monthly/pending", dashboardUsecase.GetDashboardMonthlyPending)
		router.GET("/dashboard/weekly", dashboardUsecase.DashboardWeekly)

		// Get transactions report
		router.GET("/transactions", transactionUsecase.TransactionList)
		router.GET("/transactions/counts", transactionUsecase.TransactionCounts)
		router.GET("/transactions/map", transactionUsecase.MapTransactionList)
		router.GET("/rekap-kurir", transactionUsecase.ListRekapKurir)
		router.GET("/rekap-cco", transactionUsecase.ListRekapCco)
		router.GET("/rekap-harian", transactionUsecase.ListRekapDaily)
		router.GET("/rekap-bulanan", transactionUsecase.ListRekapBulanan)
		router.GET("/rekap-dailykurir", transactionUsecase.ListRekapKurirDaily)
		router.GET("/rekap-detail-kurir/:userId", transactionUsecase.ListRekapKurirDailyDetail)
		router.GET("/rekap-trans-kurir/:userId", transactionUsecase.DailyTransactionKurir)

		// Management orders
		router.GET("/orders", orderUsecase.ListOrder)
		router.GET("/orders/active", orderUsecase.ListActiveOrders)
		router.GET("/order/view/:orderId", orderUsecase.ViewOrder)
		router.PATCH("/order/paid", orderUsecase.PaidOrder)
		router.PATCH("/order/handover", orderUsecase.HandoverOrder)
		router.PATCH("/order/accept", orderUsecase.AcceptedOrder)
		router.PATCH("/order/pending", orderUsecase.PendingOrder)
		router.PATCH("/order/assign", orderUsecase.AssignCourier)
		router.PUT("/order/courier", orderUsecase.ChangeCourier)
		router.PATCH("/order/delivery", orderUsecase.DeliveryOrder)
		router.PATCH("/order/undo", orderUsecase.UndoDelivery)
		router.PATCH("/order/sending", orderUsecase.SendingOrder)
		router.DELETE("/order/:orderId", orderUsecase.DeleteOrder)
		router.PATCH("/order/:orderId/finish", orderUsecase.FinishDelivery)
		router.DELETE("/mitra-schedule/:id", mitra.DeleteSchedule)
		router.PATCH("/mitra-schedule/:id", mitraUsecase.AddMitraSchedule)
		router.PATCH("/order/feedback", orderUsecase.FeedbackOrder)
		router.PATCH("/order/:orderId", orderUsecase.EditOrder)
		router.POST("/order/feedbacks", orderUsecase.OrderFeedback)
		router.GET("/order/feedbackss/:orderId", orderUsecase.GetOrderFeedback)
		router.GET("/mitra-tier/:mitraId", mitra.ListTieringByMitra)
		router.GET("/mitra-tier/id/:id", mitra.GetTier)
		router.PATCH("/mitra-tier/id/:id", mitra.EditTier)
		router.GET("/mitra/view/:mitraId", mitraUsecase.ViewMitra)
		router.PATCH("/order/cancel", orderUsecase.CancelOrder)
		router.PATCH("/order/completeops", orderUsecase.CompeleOrderOPS)
		router.PATCH("/order/cancelops", orderUsecase.CancelOrderOPS)

		// Get list user
		router.GET("/users", userUsecase.ListUser)
		router.GET("/courier", userUsecase.ListCourier)
		router.GET("/courier-mitra", userUsecase.ListCourierMitra)

		// Saving data image
		router.POST("/upload/minio", storage.SaveLocalStorage)
		router.POST("/upload/miniobyte", storage.SaveByteToLocalStorage)

		// Get list mitra
		router.GET("/mitra", mitraUsecase.ListMitra)
		router.POST("/mitra-target", mitraUsecase.AddMitraTarget)
		router.GET("/mitra-target/:mitraId", mitraUsecase.ListMitraTarget)

		// Create customer
		router.POST("/customer/create", customer.CreateCustomer)

		// Get detail customer
		router.GET("/customer/:customerId", customerUsecase.ViewCustomer)
		router.GET("/customer/recent/:customerId", order.LastOrder)
		router.PATCH("/customer/:customerId", customerUsecase.EditCustomer)
		router.PATCH("/customer/google/:customerId", customerUsecase.UpdateCustomerGoogleBenchmark)
		router.PATCH("/customer/:customerId/lab-status", customer.UpdateCustomerLabStatus)

		// Reset pass customer
		router.POST("/customer/rpw", customerUsecase.CustomerResetPassword)

		// CCO presence
		router.POST("/cco/presence", presence.CCOPresence)
		router.GET("/cco/checking", presence.CheckCCOPresence)
		router.GET("/cco/list", presence.ListCCOPresence)
		router.DELETE("/cco/delete/:id", presence.DeletePresence)

		// CCO target
		router.POST("/cco-target", ccoUsecase.AddCcoTarget)
		router.GET("/cco-target/:userId", ccoUsecase.ListCcoTarget)
		router.GET("/cco-target", ccoUsecase.ListAllCcoTarget)
		router.GET("/cco-targets", ccoUsecase.ListAllCcoTargetWithPagination)
		router.GET("/cco-users", ccoUsecase.ListCcoUsers)

		// CCO payroll range (new system)
		router.POST("/cco-payroll-range", ccoUsecase.AddCcoPayrollRange)
		router.GET("/cco-payroll-ranges", ccoUsecase.ListCcoPayrollRange)
		router.GET("/cco-payroll-range/:id", ccoUsecase.ViewCcoPayrollRange)
		router.GET("/cco-payroll-range/:id/preview", ccoUsecase.PreviewCcoPayrollRange)
		router.POST("/cco-payroll-range/:id/calculate", ccoUsecase.CalculateCcoPayrollRange)
		router.DELETE("/cco-payroll-range/:id", ccoUsecase.DeleteCcoPayrollRange)

		// Mitra payroll config
		router.POST("/mitra-payroll-config", ccoUsecase.AddMitraPayrollConfig)
		router.GET("/mitra-payroll-configs", ccoUsecase.ListMitraPayrollConfig)
		router.GET("/mitra-payroll-config/:id", ccoUsecase.ViewMitraPayrollConfig)

		// Leave management
		router.POST("/leave-request", ccoUsecase.SubmitLeaveRequest)
		router.GET("/leave-requests", ccoUsecase.ListLeaveRequests)
		router.GET("/leave-request/:id", ccoUsecase.ViewLeaveRequest)
		router.POST("/leave-request/:id/approve", ccoUsecase.ApproveLeaveRequest)
		router.DELETE("/leave-request/:id", ccoUsecase.DeleteLeaveRequest)
		router.GET("/leave-balance/:userId", ccoUsecase.GetLeaveBalance)
		router.POST("/leave-balance", ccoUsecase.UpdateLeaveBalance)
		router.GET("/leave-summary", ccoUsecase.GetLeaveSummary)

		// Overtime management
		router.POST("/overtime-request", ccoUsecase.SubmitOvertimeRequest)
		router.GET("/overtime-requests", ccoUsecase.ListOvertimeRequests)
		router.GET("/overtime-request/:id", ccoUsecase.ViewOvertimeRequest)
		router.POST("/overtime-request/:id/approve", ccoUsecase.ApproveOvertimeRequest)
		router.DELETE("/overtime-request/:id", ccoUsecase.DeleteOvertimeRequest)
		router.GET("/overtime-summary/:userId", ccoUsecase.GetOvertimeSummary)

		// Courier presence
		router.POST("/courier/presence", presence.CourierPresence)
		router.GET("/courier/checking", presence.CheckCourierPresence)
		router.GET("/courier/list", presence.ListCourierPresence)
		router.DELETE("/courier/delete/:id", presence.DeletePresenceKurir)

		// add mitra webhook
		router.POST("/webhook", mitra.AddMitraWebhook)

		//all role can edit
		router.PATCH("/mitra/closing", mitra.SetForceClose)
		router.GET("/mitra-farmasi/:mitraId", mitra.ListFarmasiByMitra)
		router.POST("/user", userUsecase.AddUser)
		router.GET("/user/:userId", userUsecase.ViewUser)

		router.GET("/mitra-farmasi-poli/:mitraId", mitra.ListMitraFarmasiPoliByMitra)
		router.GET("/farmasi-poli/:farmasiId", mitra.ListMitraFarmasiPoliByFarmasi)
		router.PATCH("/user/status", userUsecase.StatusActive)
		router.POST("/user/rpw", userUsecase.ResetUserPassword)
		router.PATCH("/user/mitra", userUsecase.SelectCourierMitra)
		router.GET("/user/mitra", userUsecase.ListMitraByCourier)
		router.DELETE("/user/mitra/:userId/:mitraId", userUsecase.DeleteMitraByCourier)

		// get list costumer
		router.GET("/customers2", customerUsecase.ListCustomer)
		router.POST("/order/lab/:mitraId", orderUsecase.AddOrderScanLab)

		// Endpoint update dan get lokasi kurir
		router.POST("/courier/update-location", courier.UpdateLocation)

		router.GET("/courier/locations", courier.GetAllLocations)

		// Route Planning endpoints
		// Kurir endpoints
		router.GET("/courier/orders", routePlanningUsecase.GetCourierOrders)
		router.POST("/courier/route-plan", routePlanningUsecase.SaveRoutePlan)
		router.PUT("/courier/route-progress", routePlanningUsecase.UpdateRouteProgress)

		// Admin endpoints
		router.GET("/admin/route-plans", routePlanningUsecase.GetAdminRoutePlans)
		router.GET("/admin/route-plans/:id", routePlanningUsecase.GetAdminRoutePlanDetail)

	}

	// Management customers
	customerRouter.GET("/customer/profile", authUsecase.CustomerProfile)
	customerRouter.POST("/customer/personal", customerUsecase.CustomerPersonal)
	customerRouter.GET("/customer/history", order.HistoryOrder)
	customerRouter.GET("/customer/recent", order.RecentOrder)
	customerRouter.POST("/customer/address", customer.AddCustomerAddress)
	customerRouter.GET("/customer/addresses", customerUsecase.ListCustomerAddress)
	customerRouter.GET("/customer/addresses/:id", customerUsecase.ViewCustomerAddress)
	customerRouter.DELETE("/customer/address/:id", customer.DeleteCustomerAddress)
	customerRouter.PATCH("/customer/default/:id", customer.DefaultCustomerAddress)
	customerRouter.GET("/customer/order/:orderId", order.DetailOrder)

	// Tracking order by login
	customerRouter.GET("/order/tracking", customer.OrderTracking)

	// Management activity
	adminRouter.GET("/activities", activityUsecase.ListActivity)

	// Management region
	adminRouter.GET("/province/:provinceId", regionUsecase.ViewProvince)
	adminRouter.GET("/regency/:regencyId", regionUsecase.ViewRegency)

	// Management statistic
	adminRouter.GET("/stats", statUsecase.GetStats)

	// Management mitra
	adminRouter.POST("/mitra", mitraUsecase.AddMitra)
	adminRouter.PATCH("/mitra/region/:mitraId", mitraUsecase.SelectMitraRegion)
	adminRouter.PATCH("/mitra/active", mitra.MitraActive)
	adminRouter.PATCH("/mitra/tiering/active", mitra.MitraTieringActive)
	adminRouter.POST("/mitra-tier", mitra.AddMitraTiering)
	adminRouter.DELETE("/mitra-tier/:id", mitra.DeleteTier)
	adminRouter.POST("/mitra-farmasi", mitra.AddMitraFarmasi)
	adminRouter.GET("mitrafarmasi/view/:id", mitra.ViewMitraFarmasi)
	adminRouter.DELETE("/mitra/region/:mitraId/:villageId", mitraUsecase.DeleteVillageByMitra)
	adminRouter.POST("/mitrafarmasipoli/add", mitra.AddMitraFarmasiPoli)

	// Management product
	adminRouter.POST("/product", productUsecase.AddProduct)
	adminRouter.GET("/product", productUsecase.ListProduct)
	adminRouter.GET("/product/view/:productId", productUsecase.ViewProduct)
	adminRouter.POST("/mitra-product", mitraUsecase.AddMitraProduct)

	// Management integrator
	adminRouter.POST("/integrator", integratorUsecase.AddIntegrator)
	adminRouter.GET("/integrator", integratorUsecase.ListIntegrator)
	adminRouter.POST("/integrator/rpw", integratorUsecase.ResetPassword)

	// Management users
	adminRouter.PATCH("/user/coordinator", userUsecase.SetCoordinator)
	// adminRouter.PATCH("/user/status", userUsecase.StatusActive)
	adminRouter.PATCH("/user/type", userUsecase.SetPkwt)
	adminRouter.PATCH("/user/forceCpw", userUsecase.UserForceCpw)

	// Management integrator
	integratorRouter.GET("/integration/provinces", regionUsecase.ListProvince)
	integratorRouter.GET("/integration/regencies", regionUsecase.ListRegency)
	integratorRouter.GET("/integration/districts", regionUsecase.ListDistrict)
	integratorRouter.GET("/integration/villages", regionUsecase.ListVillage)
	integratorRouter.GET("/integration/mitra", mitraUsecase.ListMitraIntegrator)
	integratorRouter.GET("/integration/products", mitraUsecase.ListProductBySlugMitra)
	integratorRouter.POST("/integration/order", orderUsecase.AddOrderIntegrator)
	integratorRouter.GET("/integration/orders", orderUsecase.ListOrderIntegrator)
	integratorRouter.GET("/integration/order/:orderId", orderUsecase.ViewOrderIntegrator)
	integratorRouter.GET("/integration/poli", mitra.ListPoliByMitraSlug)
	integratorRouter.PATCH("/integration/order/cancel", orderUsecase.CancelOrder)
	integratorRouter.PATCH("/integration/order/handover", orderUsecase.HandoverOrderIntegrator)
	integratorRouter.GET("/integrator/view/:integratorId", integratorUsecase.ViewIntegrator)
	integratorRouter.POST("/integratordashboard", integratorUsecase.AddIntegratorDashboard)

	// Get list customer
	adminccoRouter.GET("/customers", customerUsecase.ListCustomer)

	// Operasional endpoints
	operasionalRouter.GET("/operasional/customers", customerUsecase.ListCustomer)

	// Lab mitra endpoints
	labMitraRouter.GET("/lab-mitra/customers", customerUsecase.ListCustomer)

	return router
}
