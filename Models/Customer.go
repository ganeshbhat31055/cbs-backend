package Models

import "time"

type Customer struct {
	MKEY     uint       `gorm:"column:MKEY;primaryKey;autoIncrement"`
	MRK      *uint      `gorm:"column:MRK"`
	MRKDT    *time.Time `gorm:"column:MRKDT"`
	DATE1    time.Time  `gorm:"column:DATE1"`
	DBRCD    uint       `gorm:"column:DBRCD"`
	HBRCD    uint       `gorm:"column:HBRCD"`
	EBRCD    *uint      `gorm:"column:EBRCD"`
	ACNO     uint       `gorm:"column:ACNO"`
	TTLE     string     `gorm:"column:TTLE"`
	SHRT     string     `gorm:"column:SHRT"`
	Name     string     `gorm:"column:NAME"`
	Father   string     `gorm:"column:FATHER"`
	ADD1     string     `gorm:"column:ADD1"`
	ADD2     string     `gorm:"column:ADD2"`
	ADD3     string     `gorm:"column:ADD3"`
	ADD4     string     `gorm:"column:ADD4"`
	PIN      string     `gorm:"column:PIN"`
	PHONE    string     `gorm:"column:PHONE"`
	MOBILE   string     `gorm:"column:MOBILE"`
	EMAIL    string     `gorm:"column:EMAIL"`
	BIRTHDT  time.Time  `gorm:"column:BIRTHDT"`
	SEX      string     `gorm:"column:SEX"`
	CASTE    *uint      `gorm:"column:CASTE"`
	PES      string     `gorm:"column:PES"`
	ASTYP    uint       `gorm:"column:ASTYP"`
	VLGNO    uint       `gorm:"column:VLGNO"`
	KYCDT    *time.Time `gorm:"column:kycdt"`
	PAN      string     `gorm:"column:PAN"`
	VOTERID  string     `gorm:"column:voterid"`
	DRIVLIC  string     `gorm:"column:drivlic"`
	PASSPORT string     `gorm:"column:passport"`
	AADHAR   string     `gorm:"column:aadhar"`
	RSNTYP   uint       `gorm:"column:RSNTYP"`
	CARDNO   string     `gorm:"column:CARDNO"`
	USER1    string     `gorm:"column:USER1"`
	USERDT   *time.Time `gorm:"column:USERDT"`
	SYSNM    string     `gorm:"column:SYSNM"`
	DEATHDT  *time.Time `gorm:"column:DEATHDT"`
	TIN      string     `gorm:"column:TIN"`
	DCCSB    string     `gorm:"column:DCCSB"`
	GSTN     string     `gorm:"column:GSTN"`
	AGE      uint       `gorm:"column:AGE"`
	SHAC     *uint      `gorm:"column:SHAC"`
	OLDACNO  *uint      `gorm:"column:OLDACNO"`
	EMPID    *uint      `gorm:"column:EMPID"`
	REFACNO  *uint      `gorm:"column:REFACNO"`
	RISK     *string    `gorm:"column:RISK"`
	OCPN     *string    `gorm:"column:ocpn"`
	CKYCNO   *string    `gorm:"column:ckycno"`
	CKYCDT   *time.Time `gorm:"column:ckycdt"`
	EKYCNO   *string    `gorm:"column:ekycno"`
	EKYCDT   *time.Time `gorm:"column:ekycdt"`
	PSNG     *string    `gorm:"column:PSNG"`
	PSNGDT   *time.Time `gorm:"column:PSNGDT"`
	MMID     *string    `gorm:"column:MMID"`
	TOKENNO  *string    `gorm:"column:TOKENNO"`
}

func (Customer) TableName() string {
	return "customer"
}
