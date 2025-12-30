package app

import "time"

type Role struct {
	Id          uint   `gorm:"primaryKey" json:"id"`
	Name        string `gorm:"not null;unique" json:"name"`
	Description string `gorm:"not null" json:"description"`

	Users []User `gorm:"foreignKey:RoleId;references:Id" json:"users"`
}

type User struct {
	Id                   uint      `gorm:"primaryKey" json:"id"`
	Name                 string    `gorm:"not null;type:varchar(64)" json:"name"`
	Surname              string    `gorm:"not null;type:varchar(128)" json:"surname"`
	Email                string    `gorm:"not null;unique;type:varchar(255);index" json:"email"`
	Password             string    `gorm:"not null;type:varchar(128)" json:"password"`
	Phone                string    `gorm:"not null;unique;type:varchar(15)" json:"phone"`
	Address              string    `gorm:"not null;type:varchar(255)" json:"address"`
	Age                  uint      `gorm:"not null" json:"age"`
	TypeUser             string    `gorm:"not null;column:type_user;check: type_user IN ('Persona Fisica', 'Persona Moral')" json:"typeUser"`
	IdentificationNumber string    `gorm:"not null;unique;column:identification_number;type:varchar(64);index" json:"identificationNumber"`
	RoleId               uint      `gorm:"not null;column:role_id" json:"roleId"`
	Status               string    `gorm:"not null;check: status IN ('Active', 'Inactive')" json:"status"`
	CreatedAt            time.Time `gorm:"autoCreateTime;column:created_at" json:"createdAt"`
	UpdatedAt            time.Time `gorm:"autoUpdateTime;column:update_at" json:"updatedAt"`

	Role    Role     `gorm:"foreignKey:RoleId;references:Id" json:"role"`
	Credits []Credit `gorm:"foreignKey:UserId;references:Id" json:"credits"`
	Leases  []Lease  `gorm:"foreignKey:UserId;references:Id" json:"leases"`
}

type Credit struct {
	Id                    uint       `gorm:"primaryKey" json:"id"`
	UserId                uint       `gorm:"not null" json:"userId"`
	RequestedAmount       float64    `gorm:"not null" json:"requestedAmount"`
	TermMonths            int        `gorm:"not null" json:"termMonths"`
	MonthlyIncome         float64    `gorm:"not null" json:"monthlyIncome"`
	Status                string     `gorm:"not null;check: status IN ('Pending', 'Approved', 'Rejected')" json:"status"`
	CreatedAt             time.Time  `gorm:"autoCreateTime" json:"createdAt"`
	RequestDate           time.Time  `gorm:"autoCreateTime" json:"requestDate"`
	ApprovalRejectionDate *time.Time `gorm:"default:null" json:"approvalRejectionDate"`
	UpdatedAt             time.Time  `gorm:"autoUpdateTime" json:"updatedAt"`
	ReasonRejection       string     `gorm:"default:'sin comentarios'" json:"reasonRejection"`

	User User `gorm:"foreignKey:UserId;references:Id" json:"user"`
}

type Lease struct {
	Id               uint      `gorm:"primaryKey" json:"id"`
	AccountNumber    string    `gorm:"not null;unique;type:varchar(24);index" json:"accountNumber"`
	CreditId         uint      `gorm:"not null" json:"creditId"`
	UserId           uint      `gorm:"not null" json:"userId"`
	AmountApproved   float64   `gorm:"not null;column:amount_approved" json:"amountApproved"`
	RemainingBalance float64   `gorm:"not null;column:remaining_balance" json:"remainingBalance"`
	AnnualInterest   float64   `gorm:"not null" json:"annualInterest"`
	NumberOfPayments int       `gorm:"not null" json:"numberOfPayments"`
	DateStarted      time.Time `gorm:"not null" json:"dateStarted"`
	DateFinished     time.Time `gorm:"not null" json:"dateFinished"`
	UrlDocument      string    `gorm:"not null" json:"urlDocument"`
	CreatedAt        time.Time `gorm:"autoCreateTime" json:"createdAt"`
	UpdatedAt        time.Time `gorm:"autoUpdateTime" json:"updatedAt"`

	Credit            Credit    `gorm:"foreignKey:CreditId;references:Id" json:"credit"`
	User              User      `gorm:"foreignKey:UserId;references:Id" json:"user"`
	Payments          []Payment `gorm:"foreignKey:LeaseId;references:Id" json:"payments"`
	PaymentsByAccount []Payment `gorm:"foreignKey:LeaseAccountNumber;references:AccountNumber" json:"paymentsByAccount"`
}

type Payment struct {
	Id                 uint      `gorm:"primaryKey" json:"id"`
	LeaseId            uint      `gorm:"not null;column:lease_id;index" json:"leaseId"`
	LeaseAccountNumber string    `gorm:"not null;type:varchar(24);index;column:lease_account_number" json:"leaseAccountNumber"`
	NumberOfPayment    int       `gorm:"not null" json:"numberOfPayment"`
	PrincipalAmount    float64   `gorm:"not null" json:"principalAmount"`
	InterestAmount     float64   `gorm:"not null" json:"interestAmount"`
	SurchargeAmount    float64   `gorm:"not null" json:"surchargeAmount"`
	TotalAmount        float64   `gorm:"not null" json:"totalAmount"`
	DueDate            time.Time `gorm:"not null" json:"dueDate"`
	PaymentDate        time.Time `gorm:"default:null" json:"paymentDate"`
	Status             string    `gorm:"not null;check: status IN ('Pending', 'Paid', 'Due')" json:"status"`

	LeaseByID      Lease `gorm:"foreignKey:LeaseId;references:Id" json:"leaseByID"`
	LeaseByAccount Lease `gorm:"foreignKey:LeaseAccountNumber;references:AccountNumber" json:"leaseByAccount"`
}

var Models = []any{
	&Role{},
	&User{},
	&Credit{},
	&Lease{},
	&Payment{},
}
