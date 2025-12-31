package main

import "github.com/gin-gonic/gin"

// setupRoutes sets up all the routes for the application
func setupRoutes(router *gin.Engine, h *Handler) {
	router.GET("/", h.ServeNewOrderPlace)
	router.POST("/new-order", h.HandleNewOrderPost)
	router.GET("/customer/:id", h.serveCustomer)

	router.Static("/static", "/templates/static")
}
