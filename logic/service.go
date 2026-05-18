package logic

import (
	"fmt"

	"github.com/Brahim1021/rest-api-wiki/database"
	//"github.com/Brahim1021/rest-api-wiki/logic"
)

//import "github.com/gin-gonic/gin"

func Add(name string, price int, inStock bool) (*database.Record, error) {
	records, err := database.LoadRecords()
	if err != nil {
		return nil, fmt.Errorf("ошибка при загрузке статей: %w", err)
	}
	
	drink := &Drink{
		ID:      len(records) + 1,
		Name:    name,
		Price:   price,
		InStock: inStock,
	}

	recordDrink := database.Record{
		ID:      drink.ID,
		Name:    drink.Name,
		Price:   drink.Price,
		InStock: drink.InStock,
	}
	records = append(records, recordDrink)

	if err := database.SaveRecords(records); err != nil {
		return nil, fmt.Errorf("Ошибка при сохранении")
	}

	return &recordDrink, nil
}

func GetAll(drinks []database.Record) ([]database.Record, error) {
	var inStockDrinks []database.Record
	for i, drink := range drinks {
		if drinks[i].InStock {
			inStockDrinks = append(inStockDrinks, drink)

		}
	}
	if len(inStockDrinks) == 0 {
		return nil, fmt.Errorf("Нет напитков")
	}
	return inStockDrinks, nil
}

func GetId(drinks []database.Record, id int) (*database.Record, error) {

	for _, d := range drinks {
		if d.ID == id {
			return &d, nil
		}
	}

	return nil, fmt.Errorf("Нет напитка с таким ID")
}

func Update(drinks []database.Record, updateDrink UpdateDrink, id int) (*database.Record, error) {

	for i, d := range drinks {
		if d.ID == id {
			if updateDrink.Name != nil {
				drinks[i].Name = *updateDrink.Name
			}
			if updateDrink.Price != nil{
				drinks[i].Price = *updateDrink.Price
			}
			if updateDrink.InStock != nil{
				drinks[i].InStock = *updateDrink.InStock
			}
			if err := database.SaveRecords(drinks); err == nil{
				return &drinks[i],nil
			}
			

		}
	}
	return nil,fmt.Errorf("Нет элемента с таким ID")
}

func Delete(drinks []database.Record,id int) (*[]database.Record, error)  {
	for i, d := range drinks{
		if d.ID == id{
			drinks = append(drinks[:i], drinks[i+1:]...)
		}
		if err := database.SaveRecords(drinks); err == nil{
			return &drinks,nil
		}
	}
	return nil, fmt.Errorf("Ошибка удаления, не нашел ID")
}
