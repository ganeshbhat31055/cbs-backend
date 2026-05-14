package Controller

import (
	"database/sql"
	"fmt"
	"log"

	"github.com/gin-gonic/gin"
)

type LoanController struct {
}

type CreateLoanAccountRequest struct {
	LoanApplicationId string `json:"loan_application_id" binding:"required"`
	ApprovedUser      string `json:"user" binding:"required"`
}

type PaymentSchedule struct {
	PaymentDate string  `json:"payment_date"`
	Amount      float64 `json:"amount"`
	Cbsac       string  `json:"cbsac"`
}

func (LoanController) CreateLoanAccount(ctx *gin.Context, db *sql.DB) {

	//get the request body
	var request CreateLoanAccountRequest
	if err := ctx.BindJSON(&request); err != nil {
		ctx.JSON(200, gin.H{"message": err.Error(), "status": "failure"})
		return
	}

	type LoanApplication struct {
		Name       string `json:"name"`
		CustomerId string `json:"customer_id"`
		Phone      string `json:"phone"`
		Email      string `json:"email"`
		LoanSoftId string `json:"loan_soft_id"`
		StatusId   string `json:"status_id"`
		UserId     string `json:"user_id"`
		BranchId   string `json:"branch_id"`
	}

	var loanApplication LoanApplication

	err := db.QueryRow("SELECT name,customer_id,phone,email,loan_soft_id,status_id,user_id,branch_id FROM loans WHERE id = ? AND status_id = 1", request.LoanApplicationId).Scan(&loanApplication.Name, &loanApplication.CustomerId, &loanApplication.Phone, &loanApplication.Email, &loanApplication.LoanSoftId, &loanApplication.StatusId, &loanApplication.UserId, &loanApplication.BranchId)

	fmt.Printf("%v\n", loanApplication)

	//check if the user has the permission to approve the loan application
	if err != nil {
		log.Printf("Error checking loan application existence: %v", err)
		ctx.JSON(200, gin.H{"message": err.Error(), "status": "failure"})
		return
	}

	//check if the details are valid, customer exists, branch exists, loan type exists, etc.
	// check if the customer exists in the database
	var exists bool
	err := db.QueryRow("SELECT EXISTS(SELECT 1 FROM customer WHERE ACNO = ? AND MRK IS NULL AND DEATHDT IS NULL)", loanApplication.CustomerId).Scan(&exists)
	if err != nil {
		ctx.JSON(200, gin.H{"message": err.Error(), "status": "failure"})
		return
	}

	if !exists {
		ctx.JSON(200, gin.H{"message": "Customer does not exist", "status": "failure"})
		return
	}

	// check if the branch exists in the database
	err = db.QueryRow("SELECT EXISTS(SELECT 1 FROM allcodes WHERE CD = ? AND sw = 'BT')", loanApplication.BranchId).Scan(&exists)
	if err != nil {
		//get line number of the error
		fmt.Printf("Error: %v\n", err)
		ctx.JSON(200, gin.H{"message": err.Error(), "status": "failure"})
		return
	}

	if !exists {
		ctx.JSON(200, gin.H{"message": "Branch does not exist", "status": "failure"})
		return
	}

	// check if the loan type exists in the database
	type AllCodeName struct {
		Name string `json:"name"`
	}

	var allCodeName AllCodeName

	//get the name of the loan type from the database
	err = db.QueryRow("SELECT NAME FROM allcodes WHERE CD = ? AND sw = 'BC'", loanApplication.LoanTypeId).Scan(&allCodeName.Name)

	if err != nil {
		ctx.JSON(200, gin.H{"message": err.Error(), "status": "failure"})
		return
	}

	if !exists {
		ctx.JSON(200, gin.H{"message": "Loan type does not exist", "status": "failure"})
		return
	}

	//check if user exists in the database table krksnj
	err = db.QueryRow("SELECT EXISTS(SELECT 1 FROM krksnj WHERE USERID = ? AND MRK IS NULL)", request.User).Scan(&exists)

	if err != nil {
		ctx.JSON(200, gin.H{"message": err.Error(), "status": "failure"})
		return
	}

	if !exists {
		ctx.JSON(200, gin.H{"message": "User does not exist", "status": "failure"})
		return
	}

	//

	cbsNumber := BranchController{}.CreateCbsNumber(request.LoanType, request.BranchCode, "4")

	tx, _ := db.BeginTx(ctx, &sql.TxOptions{Isolation: sql.LevelSerializable})
	_, err = tx.ExecContext(ctx, "INSERT INTO `loanmast` ( `MRK`, `MRKDT`, `HBRCD`, `DBRCD`, `TYP`, `KHATE`, `ACNO`, `CBSAC`, `ACSTAT`, `INTRATE`, `OPMODE`, `BONDSRNO1`, `SANCDATE1`, `EXECDT`, `SANCAMT`, `DISBAMT`, `PERIOD`, `DUEDATE`, `EXTDATE`, `INSTDT`, `INTMODE`, `NOFINSTAL`, `INSTALAMT`, `LASTIAMT`, `PURPOSE`, `DRCT`, `UNSEC`, `EMI`, `NYN`, `CLOSESW`, `CLOSEDT`, `USER1`, `USERDT`, `SYSNM`, `BPOST`, `SUBNO`, `SCH`, `OLDACNO`) VALUES "+
		"( NULL, NULL, ?, ?, ?, ?, ?, ?, 1, ?, 1, ?, ?, ?, ?, ?, ?, ?, ?, ?, 'M', 56, 1172.00, 1140.00, 0, 0, 'N', 'N', 'N', 'C', '2022-11-10 00:00:00', 1, '2017-11-15 22:43:21', 'LENOVO # Admin', NULL, 1, 1, 183)", request.CustomerId, request.BranchCode, request.LoanType, request.Amount, request.IntMode, request.UnSecured, request.User)

	if err != nil {
		if rollbackErr := tx.Rollback(); rollbackErr != nil {
			log.Fatalf("update drivers: unable to rollback: %v", rollbackErr)
		}
		ctx.JSON(200, gin.H{"message": err.Error(), "status": "failure"})
		return
	}
	_, err = tx.ExecContext(ctx, "UPDATE customer SET LOAN = 1 WHERE ACNO = ?", request.CustomerId)

	if err != nil {
		tx.Rollback()
		ctx.JSON(200, gin.H{"message": err.Error(), "status": "failure"})
		return
	}

	err = tx.Commit()
	if err != nil {
		tx.Rollback()
		ctx.JSON(200, gin.H{"message": err.Error(), "status": "failure"})
		return
	}

	ctx.JSON(200, gin.H{"message": "Loan account created successfully", "status": "success"})
	return

	//check if the customer

	//create a loan account for the customer
	//generate CBS account number.

	fmt.Printf("%s\n", cbsNumber)
	//_, err := db.Exec("INSERT INTO loan_accounts (customer_id) VALUES (?)", customerId)

	//generate a payment schedule for the loan account with reduce balance method and monthly payment frequency
	//var paymentSchedule []PaymentSchedule

}
