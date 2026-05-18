package main

import (
	"net/http"
	"strconv"

	"github.com/Brahim1021/rest-api-wiki/database"
	"github.com/Brahim1021/rest-api-wiki/logic"
	"github.com/gin-gonic/gin"
)

func main() {
	r := gin.Default()

	r.POST("/drinks", CreateDrink)
	r.GET("/drinks", GetDrinks)
	r.GET("/drinks/in-stock", GetDrinksInStock)
	r.GET("/drinks/:id", GetByID)
	r.PATCH("/drinks/:id", UpdateDrink)
	r.DELETE("/drinks/:id", DeleteDrink)

	r.Run(":8000")
}

func DeleteDrink(ctx *gin.Context) {
	drinks, err := database.LoadRecords()
	if err != nil{
		ctx.JSON(http.StatusNotFound, gin.H{
			"error": err.Error(),
		})
		return
	}

	idStr := ctx.Param("id")
	id, errId := strconv.Atoi(idStr)
	if errId != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{
			"error": "Неверный формат ID",
		})
		return
	}

	drink, errDel := logic.Delete(drinks, id)

	if errDel != nil{
		ctx.JSON(http.StatusBadRequest, gin.H{
			"error": errDel.Error(),
		})
		return
	}

	ctx.JSON(http.StatusOK, *drink)
	
}

func CreateDrink(ctx *gin.Context) {
	var req logic.Drink

	ctx.ShouldBindJSON(&req)

	drink, err := logic.Add(req.Name, req.Price, req.InStock)

	if err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{
			"error": err.Error(),
		})
		return
	}

	ctx.JSON(http.StatusCreated, *drink)

}

func GetDrinks(ctx *gin.Context) {
	drinks, err := database.LoadRecords()
	if err != nil {
		ctx.JSON(http.StatusNotFound, gin.H{
			"error": err.Error(),
		})
		return
	}

	ctx.JSON(http.StatusOK, gin.H{
		"message": drinks,
	})

}

func GetDrinksInStock(ctx *gin.Context) {
	drinks, err := database.LoadRecords()
	if err != nil {
		ctx.JSON(http.StatusNotFound, gin.H{
			"error": err.Error(),
		})
		return
	}

	driksInStock, errStock := logic.GetAll(drinks)

	if errStock != nil {
		ctx.JSON(http.StatusNotFound, gin.H{
			"error": errStock.Error(),
		})
		return
	}

	ctx.JSON(http.StatusOK, driksInStock)

}

func GetByID(ctx *gin.Context) {
	drinks, err := database.LoadRecords()
	if err != nil {
		ctx.JSON(http.StatusNotFound, gin.H{
			"error": err.Error(),
		})
		return
	}

	idStr := ctx.Param("id")
	id, errId := strconv.Atoi(idStr)
	if errId != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{
			"error": "Неверный формат ID",
		})
		return
	}

	drinkID, errID := logic.GetId(drinks, id)

	if errID != nil {
		ctx.JSON(http.StatusNotFound, gin.H{
			"error": errID.Error(),
		})
		return
	}

	ctx.JSON(http.StatusOK, *drinkID)
}

func UpdateDrink(ctx *gin.Context) {
	drinks, err := database.LoadRecords()
	if err != nil {
		ctx.JSON(http.StatusNotFound, gin.H{
			"error": err.Error(),
		})
		return
	}

	idStr := ctx.Param("id")
	id, errId := strconv.Atoi(idStr)
	if errId != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{
			"error": "Неверный формат ID",
		})
		return
	}

	var updateDrink logic.UpdateDrink
	if err := ctx.ShouldBindJSON(&updateDrink); err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{
			"error": err.Error(),
		})
		return 
	}

	drink, errUpd := logic.Update(drinks,updateDrink, id)

	if errUpd != nil{
		ctx.JSON(http.StatusNotFound, gin.H{
			"error": errUpd.Error(),
		})
		return
	}

	ctx.JSON(http.StatusOK,*drink)



}
