package Models

import "time"

type Saving struct {
	MKEY    uint       `gorm:"column:MKEY;primaryKey;autoIncrement"`
	MRK     *uint      `gorm:"column:MRK"`
	MRKDT   *time.Time `gorm:"column:MRKDT"`
	HBRCD   uint       `gorm:"column:HBRCD"`
	DBRCD   uint       `gorm:"column:DBRCD"`
	TYP     uint       `gorm:"column:TYP"`
	CBSAC   string     `gorm:"column:cbsac"`
	KHATE   uint       `gorm:"column:KHATE"`
	ACNO    uint       `gorm:"column:ACNO"`
	ACSTAT  uint       `gorm:"column:ACSTAT"`
	MODEOP  uint       `gorm:"column:MODEOP"`
	INTCD   uint       `gorm:"column:INTCD"`
	OPENDT  time.Time  `gorm:"column:OPENDT"`
	IACNO   uint       `gorm:"column:IACNO"`
	CLOSESW *uint      `gorm:"column:CLOSESW"`
	CLOSEDT *time.Time `gorm:"column:CLOSEDT"`
	USER1   string     `gorm:"column:USER1"`
	USERDT  time.Time  `gorm:"column:USERDT"`
	SYSNM   string     `gorm:"column:SYSNM"`
	ICICIAC *string    `gorm:"column:iciciac"`
	IFSC    *string    `gorm:"column:ifsc"`
	BRNAME  *string    `gorm:"column:brname"`
	OLDACNO *uint      `gorm:"column:OLDACNO"`
}

func (Saving) TableName() string {
	return "sbmst"
}
