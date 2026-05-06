package Controller

import (
	"database/sql"
	"github.com/gin-gonic/gin"
)

type CustomerController struct {

}

type CustomerDbStatus struct {
	CustomerId string `json:"customerId"`
	Status     string `json:"status"`
	Name string `json:"name"`
	Dob string `json:"dob"`
	Email string `json:"email"`
}

func (CustomerController) CustomerStatus(ctx *gin.Context,db *sql.DB) {
	//get the customer id from the request
	customerId := ctx.Param("customer_id")

	//check if the customer exists in the database
	var exists bool

	err := db.QueryRow("SELECT EXISTS(SELECT 1 FROM customer WHERE ACNO = ? AND MRK IS NULL)", customerId).Scan(&exists)

	if err != nil {
		ctx.JSON(200, gin.H{"message": "Database query failed","status": "failure"})
		return
	}

	if exists {
		//send customer details
		customerDbStatus := CustomerDbStatus{}

		err = db.QueryRow("SELECT id,name,dob,email FROM customer WHERE id = ?", customerId).Scan(&customerDbStatus.CustomerId,&customerDbStatus.Name,&customerDbStatus.Dob,&customerDbStatus.Email)

		ctx.JSON(200, gin.H{"status": "success","data": customerDbStatus})
	}
}
