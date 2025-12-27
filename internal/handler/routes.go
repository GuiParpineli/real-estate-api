package handler

import (
	"real-estate-api/internal/data"
	"real-estate-api/internal/handler/middlewares"
	"real-estate-api/internal/repository"
	"real-estate-api/internal/service"

	"github.com/gin-contrib/cors"
	"github.com/gin-gonic/gin"
	swaggerFiles "github.com/swaggo/files"
	ginSwagger "github.com/swaggo/gin-swagger"
)

func SetupRouter() *gin.Engine {
	r := gin.Default()
	r.RemoveExtraSlash = false
	r.RedirectTrailingSlash = false
	data.ConnectDb()

	r.OPTIONS("/*path", func(c *gin.Context) {
		c.Header("Access-Control-Allow-Origin", "*")
		c.Header("Access-Control-Allow-Methods", "GET, POST, PUT, DELETE, OPTIONS")
		c.Header("Access-Control-Allow-Headers", "Origin, Content-Type, Authorization")
		c.Status(204)
	})

	public := r.Group("/api/v1/public")
	public.Use(cors.Default())
	protected := r.Group("/api/v1/")
	protected.Use(middlewares.JwtAuthMiddleware())
	protected.Use(cors.Default())

	public.GET("/swagger/*any", ginSwagger.WrapHandler(swaggerFiles.Handler))

	service.RegisterFirstUser()

	public.POST("/login/", service.Login)
	public.POST("/register/", service.Register)
	protected.GET("/user/me/", service.CurrentUser)
	protected.POST("/changePassword/", service.ChangeUserPassword)
	protected.GET("/verifyToken/", service.VerifyToken)

	propertyRepository := repository.NewPropertyRepository()
	propertyService := service.NewPropertyService(propertyRepository)
	public.GET("/properties/", propertyService.GetAllProperties)
	public.GET("/property/:id", propertyService.GetProperty)
	public.POST("/property/", propertyService.SaveProperty)
	public.PUT("/property/", propertyService.UpdateProperty)

	addressRepository := repository.NewAddressRepository()
	addressService := service.NewAddressService(addressRepository)
	public.GET("/addresses/", addressService.GetAllAddresses)
	public.GET("/address/:name", addressService.GetAddressByStreet)
	public.POST("/address/", addressService.SaveAddress)
	public.PUT("/address/", addressService.UpdateAddress)

	propositionRepository := repository.NewPropositionRepository()
	propositionService := service.NewProposalService(propositionRepository)
	protected.GET("/proposals/", propositionService.GetAllProposals)
	public.GET("/proposal/:id", propositionService.GetProposalById)
	public.POST("/proposal/", propositionService.SaveProposal)
	public.PUT("/proposal/", propositionService.UpdateProposal)

	agencyRepository := repository.NewAgencyRepository()
	agencyService := service.NewAgencyService(agencyRepository)
	public.GET("/agencies/", agencyService.GetAllAgencies)
	public.GET("/agency/:id", agencyService.GetAgencyById)
	public.POST("/agency/", agencyService.SaveAgency)
	public.PUT("/agency/", agencyService.UpdateAgency)
	public.DELETE("/agency/:id", agencyService.DeleteAgency)

	textDataRepository := repository.NewTextDataRepository()
	textDataService := service.NewTextDataService(textDataRepository)
	public.GET("/textdatas/", textDataService.GetAllTextData)
	public.GET("/textdata/:id", textDataService.GetTextDataById)
	public.POST("/textdata/", textDataService.SaveTextData)
	public.PUT("/textdata/", textDataService.UpdateTextData)

	personRepository := repository.NewPersonRepository()
	personService := service.NewPersonService(personRepository)
	public.GET("/persons/", personService.GetAllPersons)
	public.GET("/person/:id", personService.GetPerson)
	public.POST("/person/", personService.SavePerson)
	public.PUT("/person/", personService.UpdatePerson)

	homeImageRepository := repository.NewImageHomeRepositoryImpl()
	homeImageService := service.NewHomeImageService(homeImageRepository)
	public.GET("/homeimage/", homeImageService.GetImage)
	public.POST("/homeimage/", homeImageService.SaveImage)
	public.PUT("/homeimage/", homeImageService.UpdateImage)

	return r
}
