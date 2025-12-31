package main

import (
	"log/slog"
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/techies/pizza-tracker/internal/models"
)

type OrderFormData struct {
	PizzaType  []string
	PizzaSizes []string
}

type OrderRequest struct {
	Name         string   `form:"name" binding:"required,min=2,max:100"`
	Phone        string   `form:"phone" binding:"required,min=10,max=20"`
	Address      string   `form:"address" binding:"required,min=10,max:200"`
	Sizes        []string `form:"size" binding:"required,min=1,dive,valid_pizza_size"`
	PizzaTypes   []string `form:"pizza" binding:"required,min=1,dive,valid_pizza_type"`
	Instructions []string `form:"instructions" binding:"max=200"`
}

// ServeNewOrderPlace renders the pizza order placement form with available pizza types and sizes.
func (h *Handler) ServeNewOrderPlace(c *gin.Context) {
	data := gin.H{
		"PizzaType":  models.PizzaTypes,
		"PizzaSizes": models.PizzaSizes,
	}

	c.HTML(http.StatusOK, "order.tmpl", data)
}

// HandleNewOrderPost handles the order placement form submission
func (h *Handler) HandleNewOrderPost(c *gin.Context) {
	var form OrderRequest
	if err := c.ShouldBind(&form); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	orderItems := make([]models.OrderItem, len(form.Sizes))
	for i := range orderItems {
		orderItems[i] = models.OrderItem{
			Size:         form.Sizes[i],
			Pizza:        form.PizzaTypes[i],
			Instructions: form.Instructions[i],
		}
	}

	order := models.Order{
		CustomerName: form.Name,
		Phone:        form.Phone,
		Address:      form.Address,
		Status:       models.OrderStatues[0],
		Items:        orderItems,
		CreatedAt:    time.Now(),
	}
	if err := h.orders.CreateOrder(&order); err != nil {
		slog.Error("failed to create order: %v", err)
		c.String(http.StatusInternalServerError, "something went wrong")
		return
	}

	slog.Info("order created", "orderID", order.ID, "customer", order.CustomerName)
	c.Redirect(http.StatusSeeOther, "/customer/"+order.ID)
}

// serveCustomer serves the customer order page
func (h *Handler) serveCustomer(c *gin.Context) {
	orderID := c.Param("id")
	if orderID == "" {
		c.String(http.StatusBadRequest, "invalid order id")
		return
	}
	order, err := h.orders.GetOrder(orderID)
	if err != nil {
		c.String(http.StatusNotFound, "Order not found")
		return
	}
	c.HTML(http.StatusOK, "customer.tmpl", gin.H{"Order": order})
}
