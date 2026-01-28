package app

import (
	"fmt"
	"log"

	"github.com/ajaykakodia/oolio-backend-challenge/internal/config"
	"github.com/ajaykakodia/oolio-backend-challenge/internal/handler"
	"github.com/ajaykakodia/oolio-backend-challenge/internal/store"
	"github.com/gin-gonic/gin"
)

// App represents the application
type App struct {
	Config         *config.Config
	Router         *gin.Engine
	OrderHandler   *handler.OrderHandler
	ProductHandler *handler.ProductHandler
	ProductStore   handler.ProductStore
	OrderStore     handler.OrderStore
	CouponStore    handler.CouponStore
}

// New creates a new application instance
func New(configPath string) (*App, error) {
	// Load configuration
	cfg, err := config.Load(configPath)
	if err != nil {
		return nil, fmt.Errorf("failed to load config: %w", err)
	}

	// Initialize stores
	productStore := store.NewProductStore()
	orderStore := store.NewOrderStore()
	couponStore := store.NewCouponStore()

	// Load coupons from directory
	if cfg.Coupon.Directory != "" {
		log.Printf("Loading coupons from directory: %s", cfg.Coupon.Directory)
		if err := couponStore.LoadFromDirectory(cfg.Coupon.Directory); err != nil {
			log.Printf("Warning: Failed to load coupons: %v", err)
		}
	}

	// Initialize order handler with dependencies
	orderHandler := handler.NewOrderHandler(orderStore, couponStore, productStore)

	productHandler := handler.NewProductHandler(productStore)

	// Initialize Gin router
	router := gin.Default()

	// Setup routes
	SetupRoutes(router, productHandler, orderHandler, cfg.API.Key)

	return &App{
		Config:         cfg,
		Router:         router,
		OrderHandler:   orderHandler,
		ProductHandler: productHandler,
		ProductStore:   productStore,
		OrderStore:     orderStore,
		CouponStore:    couponStore,
	}, nil
}

// Run starts the application server
func (a *App) Run() error {
	addr := fmt.Sprintf("%s:%s", a.Config.Server.Host, a.Config.Server.Port)
	log.Printf("Starting server on %s", addr)
	return a.Router.Run(addr)
}
