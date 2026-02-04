package models

import (
	"time"
)

type User struct {
	ID           string    `gorm:"primaryKey;type:text" json:"id"`
	Name         string    `json:"name"`
	Email        *string   `gorm:"uniqueIndex" json:"email"`
	PasswordHash string    `json:"-"`
	RoleName     string    `json:"roleName"`
	Permissions  string    `json:"permissions"` // SQLite doesn't support text[]
	ApproverID   *string   `json:"approverId"`
	Approver     *User     `gorm:"foreignKey:ApproverID" json:"approver,omitempty"`
	Subordinates []User    `gorm:"foreignKey:ApproverID" json:"subordinates,omitempty"`
	Claims       []Claim   `gorm:"foreignKey:ApplicantID" json:"claims,omitempty"`
	CreatedAt    time.Time `json:"createdAt"`
	UpdatedAt    time.Time `json:"updatedAt"`
}

type VendorStatus string

const (
	VendorStatusActive        VendorStatus = "active"
	VendorStatusPendingAdd    VendorStatus = "pending_add"
	VendorStatusPendingUpdate VendorStatus = "pending_update"
	VendorStatusPendingDelete VendorStatus = "pending_delete"
	VendorStatusDeleted       VendorStatus = "deleted"
)

type Vendor struct {
	ID                string       `gorm:"primaryKey;type:text" json:"id"`
	Name              string       `gorm:"index" json:"name"`
	TaxID             *string      `json:"taxId"`
	ContactPerson     *string      `json:"contactPerson"`
	Email             *string      `json:"email"`
	Phone             *string      `json:"phone"`
	Website           *string      `json:"website"`
	ServiceContent    *string      `json:"serviceContent"`
	BankCode          *string      `json:"bankCode"`
	BankAccount       *string      `json:"bankAccount"`
	IsFloatingAccount bool         `gorm:"default:false" json:"isFloatingAccount"`
	Status            VendorStatus `gorm:"index;default:active" json:"status"`
	IsBlacklisted     bool         `gorm:"default:false" json:"isBlacklisted"`
	CreatedAt         time.Time    `json:"createdAt"`
	UpdatedAt         time.Time    `json:"updatedAt"`
	Claims            []Claim      `json:"claims,omitempty"`
}

type ClaimStatus string

const (
	ClaimStatusDraft                ClaimStatus = "draft"
	ClaimStatusPendingManager       ClaimStatus = "pending_manager"        // 待主管審核
	ClaimStatusPendingFinance       ClaimStatus = "pending_finance"        // 待財務審核
	ClaimStatusPendingPayment       ClaimStatus = "pending_payment"        // 待付款
	ClaimStatusPendingReceipt       ClaimStatus = "pending_receipt"        // 待補收據
	ClaimStatusPendingFinanceReview ClaimStatus = "pending_finance_review" // 待財務複核
	ClaimStatusCompleted            ClaimStatus = "completed"              // 已完成
	ClaimStatusRejected             ClaimStatus = "rejected"               // 已退回
	ClaimStatusCancelled            ClaimStatus = "cancelled"              // 已取消
	// Legacy aliases
	ClaimStatusPendingApproval ClaimStatus = "pending_manager"
	ClaimStatusApproved        ClaimStatus = "pending_finance"
	ClaimStatusPaid            ClaimStatus = "pending_payment"
	ClaimStatusPendingEvidence ClaimStatus = "pending_receipt"
)

type ClaimType string

const (
	ClaimTypeEmployee ClaimType = "employee"
	ClaimTypeVendor   ClaimType = "vendor"
	ClaimTypeService  ClaimType = "service"
	ClaimTypePayment  ClaimType = "payment"
)

type Claim struct {
	ID              string          `gorm:"primaryKey;type:text" json:"id"`
	Type            ClaimType       `gorm:"index" json:"type"`
	Payee           string          `gorm:"index" json:"payee"`
	VendorID        *string         `gorm:"index" json:"vendorId"`
	Vendor          *Vendor         `json:"vendor,omitempty"`
	ApplicantID     string          `gorm:"index" json:"applicantId"`
	Applicant       User            `json:"applicant"`
	Date            time.Time       `json:"date"`
	Status          ClaimStatus     `gorm:"index" json:"status"`
	Description     string          `json:"description"`
	Amount          float64         `json:"amount"`
	PaymentDetails  *PaymentDetails `json:"paymentDetails,omitempty"`
	LineItems       []ClaimItem     `json:"lineItems,omitempty"`
	ServiceDetails  *ServiceDetails `json:"serviceDetails,omitempty"`
	DatePaid        *time.Time      `json:"datePaid"`
	EvidenceFiles   string          `json:"evidenceFiles"` // Changed for SQLite
	NoReceiptReason *string         `json:"noReceiptReason"`
	History         []ClaimHistory  `json:"history,omitempty"`
	PaymentID       *string         `gorm:"index" json:"paymentId"`
	Payment         *Payment        `json:"payment,omitempty"`
	CreatedAt       time.Time       `json:"createdAt"`
	UpdatedAt       time.Time       `json:"updatedAt"`
}

type ClaimItem struct {
	ID            string    `gorm:"primaryKey;type:text" json:"id"`
	ClaimID       string    `gorm:"index" json:"claimId"`
	Date          time.Time `json:"date"`
	Category      *string   `json:"category"`
	Description   string    `json:"description"`
	Amount        float64   `json:"amount"`
	InvoiceNumber *string   `json:"invoiceNumber"`
	FileURL       *string   `json:"fileUrl"`
	NoReceipt     bool      `gorm:"default:false" json:"noReceipt"`
	Notes         *string   `json:"notes"`
	CreatedAt     time.Time `json:"createdAt"`
	UpdatedAt     time.Time `json:"updatedAt"`
}

type ClaimHistory struct {
	ID        string    `gorm:"primaryKey;type:text" json:"id"`
	ClaimID   string    `gorm:"index" json:"claimId"`
	Timestamp time.Time `json:"timestamp"`
	ActorID   string    `json:"actorId"`
	ActorName string    `json:"actorName"`
	Action    string    `json:"action"` // 'submitted', 'approved', 'paid', etc.
	Note      *string   `json:"note"`
	CreatedAt time.Time `json:"createdAt"`
	UpdatedAt time.Time `json:"updatedAt"`
}

type VendorRequestType string

const (
	VendorRequestTypeAdd    VendorRequestType = "add"
	VendorRequestTypeUpdate VendorRequestType = "update"
	VendorRequestTypeDelete VendorRequestType = "delete"
)

type RequestStatus string

const (
	RequestStatusPending  RequestStatus = "pending"
	RequestStatusApproved RequestStatus = "approved"
	RequestStatusRejected RequestStatus = "rejected"
)

type VendorRequest struct {
	ID            string            `gorm:"primaryKey;type:text" json:"id"`
	Type          VendorRequestType `json:"type"`
	VendorID      *string           `json:"vendorId"`
	Data          []byte            `gorm:"type:text" json:"data"` // Changed for SQLite
	Status        RequestStatus     `gorm:"index;default:pending" json:"status"`
	Timestamp     time.Time         `gorm:"index" json:"timestamp"`
	ApplicantName *string           `json:"applicantName"`
	OriginalData  []byte            `gorm:"type:text" json:"originalData"`
}

type Payment struct {
	ID          string    `gorm:"primaryKey;type:text" json:"id"`
	Payee       string    `json:"payee"`
	PaymentDate time.Time `json:"paymentDate"`
	Amount      float64   `json:"amount"`
	Claims      []Claim   `json:"claims,omitempty"`
	CreatedAt   time.Time `json:"createdAt"`
	UpdatedAt   time.Time `json:"updatedAt"`
}

type InvoiceStatus string

const (
	InvoiceStatusObtained InvoiceStatus = "obtained"
	InvoiceStatusNotYet   InvoiceStatus = "not_yet"
	InvoiceStatusUnable   InvoiceStatus = "unable"
)

type PaymentDetails struct {
	ID                 string        `gorm:"primaryKey;type:text" json:"id"`
	ClaimID            string        `gorm:"uniqueIndex" json:"claimId"`
	TransactionContent string        `json:"transactionContent"`
	PayerNotes         *string       `json:"payerNotes"`
	InvoiceStatus      InvoiceStatus `gorm:"index" json:"invoiceStatus"`
	InvoiceNumber      *string       `json:"invoiceNumber"`
	InvoiceDate        *time.Time    `json:"invoiceDate"`
	InvoiceFile        *string       `json:"invoiceFile"`
	InvoiceURL         *string       `json:"invoiceURL"`
	BankCode           *string       `json:"bankCode"`
	BankAccount        *string       `json:"bankAccount"`
	ExpenseCategory    *string       `json:"expenseCategory"`
	CreatedAt          time.Time     `json:"createdAt"`
	UpdatedAt          time.Time     `json:"updatedAt"`
}

type ServiceDetails struct {
	ID                 string     `gorm:"primaryKey;type:text" json:"id"`
	ClaimID            string     `gorm:"uniqueIndex" json:"claimId"`
	IDNumber           *string    `json:"idNumber"`
	Email              *string    `json:"email"`
	RegisteredAddress  *string    `json:"registeredAddress"`
	ServicePeriodStart *time.Time `json:"servicePeriodStart"`
	ServicePeriodEnd   *time.Time `json:"servicePeriodEnd"`
	BankName           *string    `json:"bankName"`
	BankCode           *string    `json:"bankCode"`
	BankAccount        *string    `json:"bankAccount"`
	IDFrontImage       *string    `json:"idFrontImage"`
	IDBackImage        *string    `json:"idBackImage"`
	BankBookImage      *string    `json:"bankBookImage"`
	IDFrontURL         *string    `json:"idFrontURL"`
	IDBackURL          *string    `json:"idBackURL"`
	BankBookURL        *string    `json:"bankBookURL"`
	CreatedAt          time.Time  `json:"createdAt"`
	UpdatedAt          time.Time  `json:"updatedAt"`
}
