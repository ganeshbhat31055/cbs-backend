package Controller

import (
	"database/sql"
	"fmt"
	"github.com/gin-gonic/gin"
)

type DaybookController struct {

}

func (DaybookController) ShowDaybook(ctx *gin.Context,db *sql.DB) {
	//get the date from the request
	date := ctx.Query("date")

	//validate the date format (YYYY-MM-DD)
	if date == "" {
		ctx.JSON(200, gin.H{"message": "Date is required","status": "failure"})
		return
	}


	//validate the date format (YYYY-MM-DD)
	if len(date) != 10 || date[4] != '-' || date[7] != '-' {
		ctx.JSON(200, gin.H{"message": "Invalid date format. Use YYYY-MM-DD","status": "failure"})
		return
	}

	//daybook table is in the formay csh2526,csh2425 is the format in financial year 2025-2026 and 2024-2025 respectively. So we need to extract the month and year from the date and create the table name accordingly
	//if the date is 2024-08-15 then the table name will be csh2425
	//if the date is 2025-01-10 then the table name will be csh2425 as well because the financial year starts from April and ends in March. So we need to check if the month is less than 4 then the financial year will be of the previous year otherwise it will be of the current year.

	selectTable := ""

	year := date[0:4]
	month := date[5:7]

	if month < "04" {
		selectTable = "csh" + year[2:4] + year[2:4+2]
	} else {
		selectTable = "csh" + year[2:4] + string(year[2]+1) + string(year[3]+1)
	}

	fmt.Printf("Selected table: %s\n", selectTable)

	//get the daybook entries for the date
	rows, err := db.Query("SELECT id,acno,amount,cd FROM daybook WHERE date = ?", date)

	if err != nil {
		ctx.JSON(200, gin.H{"message": "Database query failed","status": "failure"})
		return
	}

	defer rows.Close()

	type DaybookEntry struct {
		Id uint `json:"id"`
		Acno uint `json:"acno"`
		Amount float64 `json:"amount"`
		Type string `json:"type"`
	}

	var daybookEntries []DaybookEntry

	for rows.Next() {
		var entry DaybookEntry
		err := rows.Scan(&entry.Id, &entry.Acno, &entry.Amount, &entry.Type)
		if err != nil {
			ctx.JSON(200, gin.H{"message": "Database query failed","status": "failure"})
			return
		}
		daybookEntries = append(daybookEntries, entry)
	}

	ctx.JSON(200, gin.H{"status": "success","data": daybookEntries})
}


