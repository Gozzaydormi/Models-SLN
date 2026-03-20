package entity

import "time"

/*
[]]})|=:=======================================================:=|({[[]
[{(()|==========================={0}============================|())}]
[]]})|=:=======================================================:=|({[[]
[{(()|==========================={0}============================|())}]
*/

type User struct { // User representa um usuário do sistema
	ID           string    `gorm:"type:uuid;default:gen_random_uuid();primaryKey" json:"id"`
	Name         string    `gorm:"not null" json:"name"`
	Email        string    `gorm:"uniqueIndex;not null" json:"email"`
	PasswordHash string    `gorm:"not null" json:"-"`
	Role         string    `gorm:"type:varchar(20);not null" json:"role"` // admin, almoxarifado, tecnico
	CreatedAt    time.Time `json:"created_at"`
	UpdatedAt    time.Time `json:"updated_at"`
}

/*
[]]})|=:=======================================================:=|({[[]
[{(()|==========================={0}============================|())}]
[]]})|=:=======================================================:=|({[[]
[{(()|==========================={0}============================|())}]
*/
type Item struct { // Item representa um equipamento (modem/ONU)
	ID           string    `gorm:"type:uuid;default:gen_random_uuid();primaryKey" json:"id"`
	Type         string    `gorm:"not null" json:"type"`
	Model        string    `gorm:"not null" json:"model"`
	SerialNumber string    `gorm:"uniqueIndex;not null" json:"serial_number"`
	Status       string    `gorm:"type:varchar(20);default:'em_estoque'" json:"status"` // em_estoque, transferido, instalado, defeituoso
	CreatedAt    time.Time `json:"created_at"`
	UpdatedAt    time.Time `json:"updated_at"`
}

/*
[]]})|=:=======================================================:=|({[[]
[{(()|==========================={0}============================|())}]
[]]})|=:=======================================================:=|({[[]
[{(()|==========================={0}============================|())}]
*/
type Technician struct { // Technician representa um técnico
	ID          string    `gorm:"type:uuid;default:gen_random_uuid();primaryKey" json:"id"`
	Name        string    `gorm:"not null" json:"name"`
	CPF         string    `gorm:"uniqueIndex;not null" json:"cpf"`
	Phone       string    `json:"phone"`
	ServiceArea string    `json:"service_area"`
	CreatedAt   time.Time `json:"created_at"`
	UpdatedAt   time.Time `json:"updated_at"`
}

/*
[]]})|=:=======================================================:=|({[[]
[{(()|==========================={0}============================|())}]
[]]})|=:=======================================================:=|({[[]
[{(()|==========================={0}============================|())}]
*/
type Transfer struct { // Transfer representa uma transferência de item para técnico
	ID           string     `gorm:"type:uuid;default:gen_random_uuid();primaryKey" json:"id"`
	ItemID       string     `gorm:"type:uuid;not null" json:"item_id"`
	Item         Item       `gorm:"foreignKey:ItemID" json:"item"`
	TechnicianID string     `gorm:"type:uuid;not null" json:"technician_id"`
	Technician   Technician `gorm:"foreignKey:TechnicianID" json:"technician"`
	Status       string     `gorm:"type:varchar(20);default:'pendente'" json:"status"` // pendente, aceita, recusada
	Date         time.Time  `gorm:"not null;default:now()" json:"date"`
	CreatedAt    time.Time  `json:"created_at"`
	UpdatedAt    time.Time  `json:"updated_at"`
}

/*
[]]})|=:=======================================================:=|({[[]
[{(()|==========================={0}============================|())}]
[]]})|=:=======================================================:=|({[[]
[{(()|==========================={0}============================|())}]
*/
type ServiceOrder struct { // ServiceOrder representa uma ordem de serviço de instalação
	ID           string     `gorm:"type:uuid;default:gen_random_uuid();primaryKey" json:"id"`
	OrderNumber  string     `gorm:"uniqueIndex;not null" json:"order_number"`
	ClientName   string     `gorm:"not null" json:"client_name"`
	Address      string     `gorm:"not null" json:"address"`
	TechnicianID string     `gorm:"type:uuid;not null" json:"technician_id"`
	Technician   Technician `gorm:"foreignKey:TechnicianID" json:"technician"`
	ItemID       string     `gorm:"type:uuid;not null" json:"item_id"`
	Item         Item       `gorm:"foreignKey:ItemID" json:"item"`
	Status       string     `gorm:"type:varchar(20);default:'aberta'" json:"status"` // aberta, completa, cancelada
	Date         time.Time  `gorm:"not null;default:now()" json:"date"`
	CreatedAt    time.Time  `json:"created_at"`
	UpdatedAt    time.Time  `json:"updated_at"`
}

/*
[]]})|=:=======================================================:=|({[[]
[{(()|==========================={0}============================|())}]
[]]})|=:=======================================================:=|({[[]
[{(()|==========================={0}============================|())}]
*/
type Refusal struct { // Refusal representa uma recusa de item
	ID           string     `gorm:"type:uuid;default:gen_random_uuid();primaryKey" json:"id"`
	TechnicianID string     `gorm:"type:uuid;not null" json:"technician_id"`
	Technician   Technician `gorm:"foreignKey:TechnicianID" json:"technician"`
	ItemID       string     `gorm:"type:uuid;not null" json:"item_id"`
	Item         Item       `gorm:"foreignKey:ItemID" json:"item"`
	Reason       string     `gorm:"type:text;not null" json:"reason"`
	Status       string     `gorm:"type:varchar(20);default:'recusado'" json:"status"`
	Date         time.Time  `gorm:"not null;default:now()" json:"date"`
	CreatedAt    time.Time  `json:"created_at"`
	UpdatedAt    time.Time  `json:"updated_at"`
}

/*
[]]})|=:=======================================================:=|({[[]
[{(()|==========================={0}============================|())}]
[]]})|=:=======================================================:=|({[[]
[{(()|==========================={0}============================|())}]
*/
type Defect struct { // Defect representa um defeito registrado em um item
	ID          string     `gorm:"type:uuid;default:gen_random_uuid();primaryKey" json:"id"`
	ItemID      string     `gorm:"type:uuid;not null" json:"item_id"`
	Item        Item       `gorm:"foreignKey:ItemID" json:"item"`
	Description string     `gorm:"type:text;not null" json:"description"`
	ReporterID  string     `gorm:"type:uuid" json:"reporter_id,omitempty"`
	ResolvedBy  string     `gorm:"type:uuid" json:"resolved_by,omitempty"`
	ResolvedAt  *time.Time `json:"resolved_at,omitempty"`
	Status      string     `gorm:"type:varchar(20);default:'open'" json:"status"`
	Date        time.Time  `gorm:"not null;default:now()" json:"date"`
	CreatedAt   time.Time  `json:"created_at"`
	UpdatedAt   time.Time  `json:"updated_at"`
}
