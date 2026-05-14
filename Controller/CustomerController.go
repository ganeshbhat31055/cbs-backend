package Controller

import (
	"database/sql"
	"fmt"
	"math"
	"math/rand"
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

type CustomerController struct {
}
type CreateCustomerRequest struct {
	Data struct {
		Name                string  `json:"name"                 binding:"required"`
		FatherName          string  `json:"fname"                binding:"required"`
		BirthDate           string  `json:"birth_date"           binding:"required"`
		Phone               string  `json:"phone"                binding:"required,len=10,numeric"`
		Addr1               string  `json:"addr1"                binding:"required,max=50"`
		Addr2               string  `json:"addr2"                binding:"omitempty,max=50"`
		Addr3               string  `json:"addr3"                binding:"omitempty,max=50"`
		UID                 string  `json:"uid"                  binding:"required"`
		Type                string  `json:"type"                 binding:"required,oneof=individual corporate"`
		PAN                 string  `json:"pan"                  binding:"omitempty,len=10"`
		Sex                 string  `json:"sex"                  binding:"required,oneof=M F O"`
		Pincode             string  `json:"pincode"              binding:"required,len=6,numeric"`
		Landline            *string `json:"landline"             binding:"omitempty"`
		Email               string  `json:"email"                binding:"omitempty,email"`
		NomineeName         string  `json:"nominee_name"         binding:"required"`
		NomineePhone        string  `json:"nominee_phone"        binding:"required,len=10,numeric"`
		NomineeRelationship string  `json:"nominee_relationship" binding:"required"`
		NomineeAddress      string  `json:"nominee_address"      binding:"required,max=50"`
		SYSNM               string  `json:"SYSNM"                binding:"required"`
		UserID              uint    `json:"userid"`
		Shares              uint    `json:"shares"               binding:"required,min=1"`
		BranchCode          uint    `json:"branch_code"          binding:"required"`
		ReferrerID          *uint   `json:"referrer_id"          binding:"omitempty"`
	} `json:"data" binding:"required"`
}

type CustomerDbStatus struct {
	CustomerId string `json:"customerId"`
	Status     string `json:"status"`
	Name       string `json:"name"`
	Dob        string `json:"dob"`
	Email      string `json:"email"`
}

func (CustomerController) CustomerStatus(ctx *gin.Context, db *sql.DB) {
	//get the customer id from the request
	customerId := ctx.Param("customer_id")

	//check if the customer exists in the database
	var exists bool

	err := db.QueryRow("SELECT EXISTS(SELECT 1 FROM customer WHERE ACNO = ? AND MRK IS NULL)", customerId).Scan(&exists)

	if err != nil {
		ctx.JSON(200, gin.H{"message": "Database query failed", "status": "failure"})
		return
	}

	if exists {
		//send customer details
		customerDbStatus := CustomerDbStatus{}

		err = db.QueryRow("SELECT id,name,dob,email FROM customer WHERE id = ?", customerId).Scan(&customerDbStatus.CustomerId, &customerDbStatus.Name, &customerDbStatus.Dob, &customerDbStatus.Email)

		ctx.JSON(200, gin.H{"status": "success", "data": customerDbStatus})
	}
}
func (CustomerController) CheckCustomer(context *gin.Context, db *sql.DB) {
	var request struct {
		Phone string `json:"phone"`
	}

	if err := context.ShouldBindJSON(&request); err != nil {
		context.JSON(http.StatusBadRequest, gin.H{
			"status":  "failure",
			"message": "Invalid request body",
		})
		return
	}

	phone := request.Phone

	if phone == "" {
		context.JSON(http.StatusOK, gin.H{
			"status":  "failure",
			"message": "Phone number is required",
		})
		return
	}

	var name string

	err := db.QueryRow(
		"SELECT NAME FROM customer WHERE (PHONE = ? OR MOBILE = ?) AND MRKDT IS NULL LIMIT 1",
		phone,
		phone,
	).Scan(&name)

	if err != nil {
		if err == sql.ErrNoRows {
			context.JSON(http.StatusOK, gin.H{
				"status":  "failure",
				"message": "customer does not exist",
			})
			return
		}

		context.JSON(http.StatusInternalServerError, gin.H{
			"status":  "failure",
			"message": err.Error(),
		})
		return
	}

	context.JSON(http.StatusOK, gin.H{
		"status":  "success",
		"message": "Customer already exists with name " + name,
	})
}
func (CustomerController) CreateCustomer(context *gin.Context, db *gorm.DB, localDb *gorm.DB) {
	var req CreateCustomerRequest
	if err := context.ShouldBindJSON(&req); err != nil {
		context.JSON(http.StatusUnprocessableEntity, gin.H{
			"status":  "failure",
			"message": err.Error(),
		})
		return
	}

	d := req.Data

	relationshipCode := map[string]uint{
		"Father": 1, "Mother": 2, "Spouse": 3, "Children": 5,
		"Cousin": 18, "Friend": 18, "Partner": 18,
	}

	d.NomineeRelationship = TitleCase(d.NomineeRelationship)

	if _, ok := relationshipCode[d.NomineeRelationship]; !ok {
		context.JSON(http.StatusUnprocessableEntity, gin.H{
			"status":  "failure",
			"message": "nominee_relationship must be one of: Father, Mother, Spouse, Cousin, Friend, Children, Partner",
		})
		return
	}

	birthDate, err := time.Parse("2006-01-02", d.BirthDate)
	if err != nil {
		context.JSON(http.StatusUnprocessableEntity, gin.H{
			"status":  "failure",
			"message": "birth_date must be YYYY-MM-DD",
		})
		return
	}

	sqlDB, err := db.DB()
	if err != nil {
		context.JSON(http.StatusInternalServerError, gin.H{
			"status":  "failure",
			"message": err.Error(),
		})
		return
	}

	reqCtx := context.Request.Context()

	now := time.Now()
	today := time.Date(now.Year(), now.Month(), now.Day(), 0, 0, 0, 0, now.Location())
	userID := strconv.Itoa(int(d.UserID))

	tx, err := sqlDB.BeginTx(reqCtx, &sql.TxOptions{
		Isolation: sql.LevelSerializable,
	})
	if err != nil {
		context.JSON(http.StatusInternalServerError, gin.H{
			"status":  "failure",
			"message": err.Error(),
		})
		return
	}

	committed := false
	defer func() {
		if !committed {
			_ = tx.Rollback()
		}
	}()

	uidColumn := "AADHAR"
	if d.Type == "corporate" {
		uidColumn = "GSTN"
	}

	var existingName sql.NullString
	err = tx.QueryRowContext(reqCtx, fmt.Sprintf(
		"SELECT MAX(NAME) FROM %s WHERE MRKDT IS NULL AND DEATHDT IS NULL AND %s = ?",
		"customer",
		uidColumn,
	),
		d.UID,
	).Scan(&existingName)
	if err != nil {
		context.JSON(http.StatusInternalServerError, gin.H{
			"status":  "failure",
			"message": fmt.Sprintf("duplicate customer check: %v", err),
		})
		return
	}

	if existingName.Valid && existingName.String != "" {
		context.JSON(http.StatusOK, gin.H{
			"status":  "failure",
			"message": "Customer already exists with name " + existingName.String,
		})
		return
	}

	var maxACNO uint
	err = tx.QueryRowContext(reqCtx, fmt.Sprintf("SELECT COALESCE(MAX(ACNO), 0) FROM %s", "customer")).Scan(&maxACNO)
	if err != nil {
		context.JSON(http.StatusInternalServerError, gin.H{
			"status":  "failure",
			"message": fmt.Sprintf("max customer acno: %v", err),
		})
		return
	}

	newACNO := maxACNO + 1

	title := "SHRI"
	if d.Sex == "F" {
		title = "SMT"
	}

	astyp := uint(1)
	if d.Type == "corporate" {
		astyp = 4
	}

	age := uint(time.Since(birthDate).Hours() / 8766)

	landline := ""
	if d.Landline != nil {
		landline = *d.Landline
	}

	var refACNO interface{} = nil
	if d.ReferrerID != nil {
		refACNO = *d.ReferrerID
	}

	aadhar := ""
	gstn := ""
	if d.Type == "corporate" {
		gstn = d.UID
	} else {
		aadhar = d.UID
	}

	_, err = tx.ExecContext(reqCtx, fmt.Sprintf(`INSERT INTO %s(DATE1, DBRCD, HBRCD, ACNO, TTLE, NAME, FATHER,ADD1, ADD2, ADD3, PIN, PHONE, MOBILE, EMAIL,
			BIRTHDT, SEX, PES, ASTYP, VLGNO, PAN, RSNTYP,USER1, USERDT, SYSNM, AGE, REFACNO, AADHAR, GSTN) VALUES(?, ?, ?, ?, ?, ?, ?,?, ?, ?, ?, ?, ?, ?,
			?, ?, ?, ?, ?, ?, ?,?, ?, ?, ?, ?, ?, ?	)`, "customer"), now, 1, d.BranchCode, newACNO, title, d.Name, d.FatherName, d.Addr1, d.Addr2, d.Addr3, d.Pincode,
		landline, d.Phone, d.Email, birthDate, d.Sex, "P", astyp, 0, d.PAN, 0, userID, now, d.SYSNM, age, refACNO, aadhar, gstn)
	if err != nil {
		context.JSON(http.StatusInternalServerError, gin.H{
			"status":  "failure",
			"message": fmt.Sprintf("create customer: %v", err),
		})
		return
	}

	var maxKHATE uint
	err = tx.QueryRowContext(reqCtx, fmt.Sprintf("SELECT COALESCE(MAX(KHATE), 0) FROM %s WHERE HBRCD = ? AND TYP = 20", "sbmst"), d.BranchCode).Scan(&maxKHATE)
	if err != nil {
		context.JSON(http.StatusInternalServerError, gin.H{
			"status":  "failure",
			"message": fmt.Sprintf("max saving khate: %v", err),
		})
		return
	}

	nextKHATE := maxKHATE + 1

	cbsac := "1" + fmt.Sprintf("%03d", d.BranchCode) + "020" + fmt.Sprintf("%06d", nextKHATE) + strconv.Itoa(rand.Intn(9)+1)

	for {
		var cbsacCount uint
		err = tx.QueryRowContext(reqCtx, fmt.Sprintf("SELECT COUNT(1) FROM %s WHERE CBSAC = ?", "sbmst"), cbsac).Scan(&cbsacCount)
		if err != nil {
			context.JSON(http.StatusInternalServerError, gin.H{
				"status":  "failure",
				"message": fmt.Sprintf("cbsac check: %v", err),
			})
			return
		}

		if cbsacCount == 0 {
			break
		}

		cbsac = "1" + fmt.Sprintf("%03d", d.BranchCode) + "020" + fmt.Sprintf("%06d", nextKHATE) + strconv.Itoa(rand.Intn(9)+1)
	}

	_, err = tx.ExecContext(reqCtx, fmt.Sprintf(`INSERT INTO %s(HBRCD, DBRCD, TYP, CBSAC, KHATE, ACNO,ACSTAT, MODEOP, INTCD, OPENDT, IACNO,USER1, USERDT, SYSNM
		) VALUES(?, ?, ?, ?, ?, ?,?, ?, ?, ?, ?,?, ?, ?)`, "sbmst"), d.BranchCode, 1, 20, cbsac, nextKHATE, newACNO, 1, 1, 1, today, 0, userID, now, d.SYSNM)
	if err != nil {
		context.JSON(http.StatusInternalServerError, gin.H{
			"status":  "failure",
			"message": fmt.Sprintf("create saving account: %v", err),
		})
		return
	}

	shareAmount := math.Round((float64(100*d.Shares)+12.00)*100) / 100
	shareValue := math.Round(float64(100*d.Shares)*100) / 100

	insertSBTransaction := func(hbrcd uint, dbrcd uint, typ uint, khate uint, acno uint, trcat uint, cramt float64, dramt float64,
		trcd uint, ctx string, part1 string, docsw uint, docno uint) error {
		var maxDayKey uint
		var maxTrnID uint

		err := tx.QueryRowContext(reqCtx, fmt.Sprintf("SELECT COALESCE(MAX(DAYKEY), 0) FROM %s", "sbtrn")).Scan(&maxDayKey)
		if err != nil {
			return fmt.Errorf("max daykey: %w", err)
		}

		err = tx.QueryRowContext(reqCtx, fmt.Sprintf("SELECT COALESCE(MAX(TRNID), 0) FROM %s WHERE DATE1 = ?", "sbtrn"), today.Format("2006-01-02")).Scan(&maxTrnID)
		if err != nil {
			return fmt.Errorf("max trnid: %w", err)
		}

		dayKey := maxDayKey + 1
		trnID := maxTrnID + 1

		_, err = tx.ExecContext(reqCtx, fmt.Sprintf(`INSERT INTO %s(DBRCD, HBRCD, EBRCD, TYP, CBSAC, KHATE, ACNO,DATE1, TRCAT, CRAMT, DRAMT, TRCD, CTX, PART1,
				DOCSW, DOCNO, DAYKEY, TRNID, USER1, USERDT, SYSNM, TKN) VALUES(?, ?, ?, ?, ?, ?, ?,	?, ?, ?, ?, ?, ?, ?,?, ?, ?, ?, ?, ?, ?, ?)`, "sbtrn"),
			dbrcd, hbrcd, 1, typ, cbsac, khate, acno, today, trcat, cramt, dramt, trcd, ctx, part1, docsw, docno, dayKey, trnID, userID, now, d.SYSNM, 0)
		if err != nil {
			return err
		}

		return nil
	}

	err = insertSBTransaction(d.BranchCode, 1, 134, 0, newACNO, 0, shareAmount, 0, 2, "C", "Share credit for customer", 0, 0)
	if err != nil {
		context.JSON(http.StatusInternalServerError, gin.H{
			"status":  "failure",
			"message": fmt.Sprintf("share credit: %v", err),
		})
		return
	}

	err = insertSBTransaction(d.BranchCode, 1, 134, 0, newACNO, 0, 0, shareAmount, 4, "T", "Share debit for customer", 0, 0)
	if err != nil {
		context.JSON(http.StatusInternalServerError, gin.H{
			"status":  "failure",
			"message": fmt.Sprintf("share debit: %v", err),
		})
		return
	}

	if d.BranchCode != 1 {
		ledgerCodeForBranch := map[uint]uint{
			2: 34, 3: 38, 4: 56, 5: 96, 6: 243,
			7: 251, 8: 255, 9: 304, 10: 334, 11: 343,
		}

		branchLedgerCode, ok := ledgerCodeForBranch[d.BranchCode]
		if !ok {
			context.JSON(http.StatusBadRequest, gin.H{
				"status":  "failure",
				"message": fmt.Sprintf("no ledger code configured for branch %d", d.BranchCode),
			})
			return
		}

		err = insertSBTransaction(d.BranchCode, 1, 40, 0, newACNO, 0, shareAmount, 0, 4, "T", "Share credit for customer", 0, 0)
		if err != nil {
			context.JSON(http.StatusInternalServerError, gin.H{
				"status":  "failure",
				"message": fmt.Sprintf("HO credit: %v", err),
			})
			return
		}

		err = insertSBTransaction(1, 1, branchLedgerCode, 0, newACNO, 0, 0, shareAmount, 4, "T", "Share debit for customer", 0, 0)
		if err != nil {
			context.JSON(http.StatusInternalServerError, gin.H{
				"status":  "failure",
				"message": fmt.Sprintf("HO debit: %v", err),
			})
			return
		}
	}

	var maxShareKhate uint
	var maxDocNo uint

	err = tx.QueryRowContext(reqCtx, fmt.Sprintf("SELECT COALESCE(MAX(KHATE), 0) FROM %s", "sbtrn")).Scan(&maxShareKhate)
	if err != nil {
		context.JSON(http.StatusInternalServerError, gin.H{
			"status":  "failure",
			"message": fmt.Sprintf("max share khate: %v", err),
		})
		return
	}

	err = tx.QueryRowContext(reqCtx, fmt.Sprintf("SELECT COALESCE(MAX(DOCNO), 0) FROM %s WHERE HBRCD = 1", "sbtrn")).Scan(&maxDocNo)
	if err != nil {
		context.JSON(http.StatusInternalServerError, gin.H{
			"status":  "failure",
			"message": fmt.Sprintf("max docno: %v", err),
		})
		return
	}

	shareMemberKhate := maxShareKhate + 1
	docNo := maxDocNo + 1

	err = insertSBTransaction(1, 1, 1, shareMemberKhate, newACNO, 1, shareValue, 0, 4, "T", "Share member creation", 0, docNo)
	if err != nil {
		context.JSON(http.StatusInternalServerError, gin.H{
			"status":  "failure",
			"message": fmt.Sprintf("share member creation: %v", err),
		})
		return
	}

	err = insertSBTransaction(1, 1, 1, shareMemberKhate, newACNO, 0, shareValue, 0, 4, "T", "Share capital credit for customer", 0, 0)
	if err != nil {
		context.JSON(http.StatusInternalServerError, gin.H{
			"status":  "failure",
			"message": fmt.Sprintf("share capital credit: %v", err),
		})
		return
	}

	err = insertSBTransaction(1, 1, 113, shareMemberKhate, newACNO, 0, 10.00, 0, 4, "T", "Share fee credit for customer", 0, 0)
	if err != nil {
		context.JSON(http.StatusInternalServerError, gin.H{
			"status":  "failure",
			"message": fmt.Sprintf("share fee credit: %v", err),
		})
		return
	}

	err = insertSBTransaction(1, 1, 33, shareMemberKhate, newACNO, 0, 1.00, 0, 4, "T", "SGST credit for customer", 0, 0)
	if err != nil {
		context.JSON(http.StatusInternalServerError, gin.H{
			"status":  "failure",
			"message": fmt.Sprintf("SGST credit: %v", err),
		})
		return
	}

	err = insertSBTransaction(1, 1, 32, shareMemberKhate, newACNO, 0, 1.00, 0, 4, "T", "CGST credit for customer", 0, 0)
	if err != nil {
		context.JSON(http.StatusInternalServerError, gin.H{
			"status":  "failure",
			"message": fmt.Sprintf("CGST credit: %v", err),
		})
		return
	}

	var maxNomNo uint
	err = tx.QueryRowContext(reqCtx, fmt.Sprintf("SELECT COALESCE(MAX(NOMNO), 0) FROM %s", "nomdet")).Scan(&maxNomNo)
	if err != nil {
		context.JSON(http.StatusInternalServerError, gin.H{
			"status":  "failure",
			"message": fmt.Sprintf("max nominee no: %v", err),
		})
		return
	}

	nomineeAddressParts := splitAddress(d.NomineeAddress, 20, 3)

	_, err = tx.ExecContext(reqCtx, fmt.Sprintf(`INSERT INTO %s(HBRCD, DBRCD, CBSAC, TYP, KHATE, ACNO,CERTNO, FLAG, WEF, SRNO, NOMNO, NOMNAME,ADD1, ADD2, PHONE, SYSNM
		) VALUES(?, ?, ?, ?, ?, ?,?, ?, ?, ?, ?, ?,?, ?, ?, ?)`, "nomdet"), d.BranchCode, 1, cbsac, 20, nextKHATE, newACNO, 0, 0, now, 1, maxNomNo+1, d.NomineeName,
		addrAt(nomineeAddressParts, 0), addrAt(nomineeAddressParts, 1), d.NomineePhone, d.SYSNM)
	if err != nil {
		context.JSON(http.StatusInternalServerError, gin.H{
			"status":  "failure",
			"message": fmt.Sprintf("nominee: %v", err),
		})
		return
	}

	err = tx.Commit()
	if err != nil {
		context.JSON(http.StatusInternalServerError, gin.H{
			"status":  "failure",
			"message": fmt.Sprintf("transaction commit failed: %v", err),
		})
		return
	}

	committed = true

	context.JSON(http.StatusOK, gin.H{
		"status":         "success",
		"acno":           newACNO,
		"executed_at":    now.Format(time.DateTime),
		"account":        newACNO,
		"saving_account": nextKHATE,
		"member_account": shareMemberKhate,
	})
}
func TitleCase(s string) string {
	s = strings.TrimSpace(strings.ToLower(s))
	if s == "" {
		return ""
	}
	return strings.ToUpper(s[:1]) + s[1:]
}
func splitAddress(address string, maxLength int, maxLines int) []string {
	words := strings.Fields(address)
	lines := make([]string, 0, maxLines)

	current := ""

	for _, word := range words {
		next := word
		if current != "" {
			next = current + " " + word
		}

		if len(next) <= maxLength {
			current = next
			continue
		}

		if current != "" {
			lines = append(lines, current)
		}

		current = word

		if len(lines) == maxLines-1 {
			break
		}
	}

	if current != "" {
		lines = append(lines, current)
	}

	if len(lines) > maxLines {
		return lines[:maxLines]
	}

	return lines
}
func addrAt(parts []string, i int) string {
	if i < len(parts) {
		return parts[i]
	}
	return ""
}
