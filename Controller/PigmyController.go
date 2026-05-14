package Controller

import (
	"cbs-backend/Models"
	"database/sql"
	"errors"
	"fmt"
	"math"
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

type PigmyController struct{}

type CreatePigmyData struct {
	CustomerID      uint    `json:"customer_id"      binding:"required"`
	Days            uint    `json:"days"             binding:"required,min=30"`
	DepositAmount   float64 `json:"deposit_amount"   binding:"required,gt=0"`
	InterestDeposit float64 `json:"interest_deposit"`
	SBKhate         uint    `json:"sb_khate"         binding:"required,min=1"`
	SBType          uint    `json:"sb_type"          binding:"required,min=1"`
	Branch          uint    `json:"branch"           binding:"required,min=1"`
	DepositCode     uint    `json:"deposit_code"     binding:"required,min=1"`
	SYSNM           string  `json:"sysnm"            binding:"required"`
	UserID          uint    `json:"user_id"`
	Nominees        []struct {
		Name         string `json:"name"         binding:"required"`
		Address      string `json:"address"      binding:"required"`
		Relationship string `json:"relationship" binding:"required"`
		Phone        string `json:"phone"        binding:"required"`
	} `json:"nominees" binding:"required,min=1,dive"`
}

var agentCodeByBranch = map[uint]uint{
	1: 11, 2: 12, 3: 13, 4: 16, 5: 19,
	6: 26, 7: 27, 8: 28, 9: 30, 10: 113, 11: 114,
}

// func TitleCase(s string) string {
// 	s = strings.TrimSpace(strings.ToLower(s))
// 	if s == "" {
// 		return ""
// 	}
// 	return strings.ToUpper(s[:1]) + s[1:]
// }

func (PigmyController) CreatePigmy(c *gin.Context, db *gorm.DB, _ *gorm.DB) {
	var d CreatePigmyData
	if err := c.ShouldBindJSON(&d); err != nil {
		c.JSON(http.StatusUnprocessableEntity, gin.H{"status": "failure", "message": err.Error()})
		return
	}

	agentCode, ok := agentCodeByBranch[d.Branch]
	if !ok {
		c.JSON(http.StatusBadRequest, gin.H{
			"status":  "failure",
			"message": fmt.Sprintf("agent code not configured for branch %d", d.Branch),
		})
		return
	}

	if len(d.Nominees) == 0 {
		c.JSON(http.StatusUnprocessableEntity, gin.H{
			"status":  "failure",
			"message": "at least one nominee is required",
		})
		return
	}
	relationshipCode := map[string]uint{
		"Father": 1, "Mother": 2, "Spouse": 3,
		"Children": 5,
		"Cousin":   18, "Friend": 18, "Partner": 18,
	}
	nom := d.Nominees[0]
	nom.Relationship = TitleCase(nom.Relationship)

	_, ok = relationshipCode[nom.Relationship]
	if !ok {
		c.JSON(http.StatusUnprocessableEntity, gin.H{
			"status":  "failure",
			"message": "nominee_relationship must be one of: Father, Mother, Spouse, Cousin, Friend, Children, Partner",
		})
		return
	}

	var customer Models.Customer
	if err := db.Where("MRK IS NULL AND DEATHDT IS NULL AND ACNO = ?", d.CustomerID).First(&customer).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			c.JSON(http.StatusOK, gin.H{"status": "failure", "message": "Customer does not exist"})
			return
		}
		c.JSON(http.StatusInternalServerError, gin.H{"status": "failure", "message": err.Error()})
		return
	}

	var savingAccount Models.Saving
	if err := db.Where(
		"MRK IS NULL AND CLOSESW IS NULL AND TYP = ? AND KHATE = ? AND ACNO = ?", d.SBType, d.SBKhate, d.CustomerID).First(&savingAccount).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			c.JSON(http.StatusOK, gin.H{"status": "failure", "message": "Savings Account does not exist"})
			return
		}
		c.JSON(http.StatusInternalServerError, gin.H{"status": "failure", "message": err.Error()})
		return
	}

	balance := accountBalance(db, d.SBType, d.SBKhate, d.CustomerID, 0)
	if balance < d.DepositAmount {
		c.JSON(http.StatusOK, gin.H{
			"status":           "failure",
			"message":          "Balance insufficient",
			"availableBalance": balance,
			"depositAmount":    d.DepositAmount,
		})
		return
	}
	sqlDB, err := db.DB()
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"status": "failure", "message": err.Error()})
		return
	}

	reqCtx := c.Request.Context()

	now := time.Now()
	today := time.Date(now.Year(), now.Month(), now.Day(), 0, 0, 0, 0, now.Location())
	amount := math.Round(d.DepositAmount*100) / 100
	userID := fmt.Sprintf("%d", d.UserID)

	var newKhate uint

	tx, err := sqlDB.BeginTx(reqCtx, &sql.TxOptions{
		Isolation: sql.LevelSerializable,
	})
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"status": "failure", "message": err.Error()})
		return
	}

	committed := false
	defer func() {
		if !committed {
			_ = tx.Rollback()
		}
	}()

	var maxDayKey uint
	var maxTrnID uint

	err = tx.QueryRowContext(
		reqCtx,
		fmt.Sprintf("SELECT COALESCE(MAX(DAYKEY), 0) FROM %s", "sbtrn")).Scan(&maxDayKey)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"status":  "failure",
			"message": fmt.Sprintf("max daykey: %v", err),
		})
		return
	}

	err = tx.QueryRowContext(
		reqCtx,
		fmt.Sprintf("SELECT COALESCE(MAX(TRNID), 0) FROM %s WHERE DATE1 = ?", "sbtrn"), today.Format("2006-01-02")).Scan(&maxTrnID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"status":  "failure",
			"message": fmt.Sprintf("max trnid: %v", err),
		})
		return
	}

	dayKey := maxDayKey + 1
	trnID := maxTrnID + 1

	ebrcd := uint(1)
	tkn := uint(0)
	docNo := uint(0)
	acno := savingAccount.ACNO

	_, err = tx.ExecContext(reqCtx, fmt.Sprintf(`INSERT INTO %s(DBRCD, HBRCD, EBRCD,TYP, CBSAC, KHATE, ACNO,DATE1, TRCAT,CRAMT, DRAMT,TRCD, CTX, PART1,DOCSW, DOCNO,
		DAYKEY, TRNID,USER1, USERDT, SYSNM, TKN)VALUES(?, ?, ?,?, ?, ?, ?,?, ?,?, ?,?, ?, ?,?, ?,?, ?,?, ?, ?, ?)`, "sbtrn"),
		1, d.Branch, ebrcd, savingAccount.TYP, savingAccount.CBSAC, savingAccount.KHATE, acno, today, savingAccount.TYP, 0, amount, 5, "T", fmt.Sprintf("New Pigmy Account from Khate %d", savingAccount.KHATE),
		0, docNo, dayKey, trnID, userID, now, d.SYSNM, tkn)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"status":  "failure",
			"message": fmt.Sprintf("saving debit: %v", err),
		})
		return
	}

	err = tx.QueryRowContext(reqCtx, fmt.Sprintf("SELECT COALESCE(MAX(KHATE), 0) FROM %s WHERE HBRCD = ? AND MRK IS NULL AND TYP = ?",
		"pgmst"), d.Branch, d.DepositCode).Scan(&newKhate)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"status":  "failure",
			"message": fmt.Sprintf("max pigmy khate: %v", err),
		})
		return
	}

	newKhate++

	months := float64(d.Days) / 30.0
	dueBase := today.AddDate(0, int(months), 0)
	dueDate := time.Date(dueBase.Year(), dueBase.Month(), 28, 0, 0, 0, 0, dueBase.Location())

	sbTyp := d.SBType
	sbKhate := d.SBKhate

	_, err = tx.ExecContext(reqCtx, fmt.Sprintf(`INSERT INTO %s(HBRCD, DBRCD, TYP,AGCD, KHATE, ACNO,IACNO, OPENDT, DUEDT, OPCD,COLTYP, DWMNO, CONTRIB,USER1, USERDT, SYSNM,SBTYP, SBKHATE)
		VALUES(?, ?, ?,?, ?, ?,?, ?, ?, ?,?, ?, ?,?, ?, ?,?, ?)`, "pgmst"), d.Branch, 1, d.DepositCode, agentCode, newKhate, d.CustomerID, 0, today, dueDate, 1, "M", months, amount,
		userID, now, d.SYSNM, sbTyp, sbKhate)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"status":  "failure",
			"message": fmt.Sprintf("pigmy account: %v", err),
		})
		return
	}

	_, err = tx.ExecContext(reqCtx, fmt.Sprintf(`INSERT INTO %s(	HBRCD, DBRCD, TYP,AGCD, KHATE, ACNO,DATE1, CTX,CRAMT, DRAMT,CRINT, DRINT,CRCMSN, DRCMSN,TRCD, DAYKEY, TRNID,TOKEN, TRCAT, PART1,
		USER1, USERDT, SYSNM)VALUES(?, ?, ?,?, ?, ?,?, ?,?, ?,?, ?,?, ?,?, ?, ?,?, ?, ?,?, ?, ?)`, "pgtrn"), d.Branch, 1, d.DepositCode, agentCode, newKhate, d.CustomerID, today, "T",
		amount, 0, 0, 0, 0, 0, 2, dayKey, trnID, 0, d.DepositCode, fmt.Sprintf("New Pigmy Account from Khate %d", savingAccount.KHATE), userID, now, d.SYSNM)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"status":  "failure",
			"message": fmt.Sprintf("pigmy transaction: %v", err),
		})
		return
	}

	var maxNomNo uint

	err = tx.QueryRowContext(reqCtx, fmt.Sprintf("SELECT COALESCE(MAX(NOMNO), 0) FROM %s", "nomdet")).Scan(&maxNomNo)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"status":  "failure",
			"message": fmt.Sprintf("max nominee no: %v", err),
		})
		return
	}

	parts := splitAddress(nom.Address, 20, 3)

	_, err = tx.ExecContext(reqCtx, fmt.Sprintf(`INSERT INTO %s(HBRCD, DBRCD, CBSAC,TYP, KHATE, ACNO,CERTNO, FLAG, WEF,SRNO, NOMNO, NOMNAME,ADD1, ADD2, PHONE,SYSNM)
		VALUES(?, ?, ?,?, ?, ?,?, ?, ?,?, ?, ?,?, ?, ?,?)`, "nomdet"), d.Branch, 1, "", 1, newKhate, d.CustomerID, 0, 0, now, 1, maxNomNo+1, nom.Name, addrAt(parts, 0),
		addrAt(parts, 1), nom.Phone, customer.SYSNM)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"status":  "failure",
			"message": fmt.Sprintf("nominee: %v", err),
		})
		return
	}

	err = tx.Commit()
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"status": "failure", "message": err.Error()})
		return
	}

	committed = true

	c.JSON(http.StatusOK, gin.H{"status": "success", "khate": newKhate})
}

//	func addrAt(parts []string, i int) string {
//		if i < len(parts) {
//			return parts[i]
//		}
//		return ""
//	}
func accountBalance(db *gorm.DB, typ, khate, acno, certno uint) float64 {
	var balance float64

	db.Table("sbtrn").Select("COALESCE(SUM(CRAMT), 0) - COALESCE(SUM(DRAMT), 0)").
		Where("MRK IS NULL AND MRKDT IS NULL AND KHATE = ? AND ACNO = ? AND TYP = ?", khate, acno, typ).
		Scan(&balance)

	return balance
}
